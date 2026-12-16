package math

import (
	"context"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/travis-g/dice"
)

// package-level variable to prevent optimizations
var (
	i interface{}
)

// Check implements
var (
	_ = fmt.Stringer(&ExpressionResult{})
	_ = fmt.GoStringer(&ExpressionResult{})
)

func newTestRand() *rand.Rand {
	return rand.New(rand.NewPCG(1, 2))
}

func TestEvaluateExpressionWithRand(t *testing.T) {
	evaluate := func(seed1, seed2 uint64) *ExpressionResult {
		rng := rand.New(rand.NewPCG(seed1, seed2))
		result, err := EvaluateExpression(context.Background(), "6d6r<3+2d6", rng)
		if err != nil {
			t.Fatalf("EvaluateExpression() error = %v", err)
		}
		return result
	}

	first := evaluate(1, 2)
	second := evaluate(1, 2)
	if first.String() != second.String() {
		t.Errorf("equal seeds produced %q and %q", first.String(), second.String())
	}

	other := evaluate(3, 4)
	if first.String() == other.String() {
		t.Errorf("different seeds produced the same result %q", first.String())
	}

	if _, err := EvaluateExpression(context.Background(), "d6", nil); err != dice.ErrNilRNG {
		t.Errorf("EvaluateExpression() with nil RNG error = %v, want %v", err, dice.ErrNilRNG)
	}
}

func makeTestContext() (ctx context.Context) {
	ctx = context.WithValue(dice.NewContextFromContext(context.Background()), dice.CtxKeyParameters, map[string]interface{}{
		"foo": "1",
		"BaR": "dFOO",
		"baZ": "0",
	})
	return
}

func BenchmarkEvaluate(b *testing.B) {
	b.ReportAllocs()
	benchmarks := []struct {
		expression string
	}{
		{""},
		{"d6"},
		{"d20"},
		{"1d20"},
		{"3d20"},
		{"1d20+1d20+1d20"},
		{"3d20+1"},
		{"3d20+2d4"},
		{"100d6"},
		{"foo"},
		{"foo+1"},
		{"bar"},
	}
	var de *ExpressionResult
	for _, bmark := range benchmarks {
		ctx := makeTestContext()
		rng := newTestRand()
		b.Run(bmark.expression, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				de, _ = EvaluateExpression(ctx, bmark.expression, rng)
			}
		})
	}
	i = de
}

func BenchmarkEvaluateCount(b *testing.B) {
	b.ReportAllocs()
	benchmarks := []struct {
		expression string
	}{
		{"0d20"},
		{"1d20"},
		{"2d20"},
		{"3d20"},
		{"4d20"},
		{"5d20"},
		{"10d20"},
		{"15d20"},
		{"20d20"},
		{"25d20"},
		{"50d20"},
		{"100d20"},
		{"foo"},
		{"3foo"},
		{"3barBAr"},
		{"3bar"},
	}
	var de *ExpressionResult
	for _, bmark := range benchmarks {
		ctx := makeTestContext()
		rng := newTestRand()
		b.Run(bmark.expression, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				de, _ = EvaluateExpression(ctx, bmark.expression, rng)
			}
		})
	}
	i = de
}

func BenchmarkEvaluateSize(b *testing.B) {
	b.ReportAllocs()
	benchmarks := []struct {
		expression string
	}{
		{"1d0"},
		{"1d1"},
		{"1d2"},
		{"1d3"},
		{"1d4"},
		{"1d5"},
		{"1d10"},
		{"1d15"},
		{"1d20"},
		{"1d25"},
		{"1d50"},
		{"1d100"},
	}
	var de *ExpressionResult
	for _, bmark := range benchmarks {
		ctx := makeTestContext()
		rng := newTestRand()
		b.Run(bmark.expression, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				de, _ = EvaluateExpression(ctx, bmark.expression, rng)
			}
		})
	}
	i = de
}

func BenchmarkEvaluateDiceFunctions(b *testing.B) {
	b.ReportAllocs()
	benchmarks := []struct {
		name       string
		expression string
	}{
		{"min", "min(0,1)"},
		{"max", "max(0,1)"},
		{"floor", "floor(0.5)"},
		{"ceil", "ceil(0.5)"},
		{"round", "round(0.5)"},
	}
	var de *ExpressionResult
	for _, bmark := range benchmarks {
		ctx := makeTestContext()
		rng := newTestRand()
		b.Run(bmark.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				de, _ = EvaluateExpression(ctx, bmark.expression, rng)
			}
		})
	}
	i = de
}

func TestEvaluateDiceFunctions(t *testing.T) {
	testCases := []struct {
		expression string
		result     float64
	}{
		{"min(0, 1)", 0},
		{"min(1, 0)", 0},
		{"min(foo, baz)", 0},
		{"max(0, 1)", 1},
		{"max(1, 0)", 1},
		{"max(foo, 0)", 1},
		{"floor(0.5)", 0},
		{"floor(0.6)", 0},
		{"floor(foo)", 1},
		{"ceil(0.5)", 1},
		{"ceil(0.4)", 1},
		{"ceil(foo)", 1},
		{"round(0.5)", 1},
		{"round(0.6)", 1},
		{"round(0.4)", 0},
		{"round(foo)", 1},
	}
	var de *ExpressionResult
	for _, tc := range testCases {
		ctx := makeTestContext()
		de, err := EvaluateExpression(ctx, tc.expression, newTestRand())
		t.Logf("evaluating %s; got %v", tc.expression, de)
		if err != nil {
			t.Fatalf("error evaluating \"%s\": %s", tc.expression, err)
		}
		if de.Result != tc.result {
			t.Errorf("evaluated %s; got result %v, wanted %v", tc.expression, de.Result, tc.result)
		}
	}
	i = de
}

func TestEvaluate(t *testing.T) {
	testCases := []struct {
		expression string
		result     float64
	}{
		{"1", 1},
		{"d1", 1},
		{"d0", 0},
		{"foo", 1},
		{"foo+1", 2},
		{"bar", 1},
		{"dfoo", 1},
		{"3bar", 3},
		{"3barBAr", 2},
		{"3bar+dfoo", 4},
		{"bazbar", 0},
	}
	var de *ExpressionResult
	for _, tc := range testCases {
		ctx := makeTestContext()
		de, err := EvaluateExpression(ctx, tc.expression, newTestRand())
		t.Logf("evaluating %s; got %v", tc.expression, de)
		if err != nil {
			t.Fatalf("error evaluating \"%s\": %s", tc.expression, err)
		}
		if de.Result != tc.result {
			t.Errorf("evaluated %s; got result %v, wanted %v", tc.expression, de.Result, tc.result)
		}
	}
	i = de
}
