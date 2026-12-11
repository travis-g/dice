package math

import (
	"context"
	"fmt"
	"math/rand"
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

// function to use math/rand as the RNG source
func setSourceMathRand() {
	seed, _ := dice.CryptoInt64()
	dice.Source = rand.New(rand.NewSource(seed))
}

func makeTestContext() (ctx context.Context) {
	ctx = context.WithValue(dice.NewContextFromContext(context.Background()), dice.CtxKeyParameters, map[string]string{
		"foo": "1",
		"BaR": "dFOO",
		"baZ": "0",
	})
	return
}

func init() {
	setSourceMathRand()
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
		b.Run(bmark.expression, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				de, _ = EvaluateExpression(ctx, bmark.expression)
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
		b.Run(bmark.expression, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				de, _ = EvaluateExpression(ctx, bmark.expression)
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
		b.Run(bmark.expression, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				de, _ = EvaluateExpression(ctx, bmark.expression)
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
		b.Run(bmark.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				de, _ = EvaluateExpression(ctx, bmark.expression)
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
		t.Logf("evaluating %s", tc.expression)
		ctx := makeTestContext()
		de, err := EvaluateExpression(ctx, tc.expression)
		t.Logf("evaluating %s; got %v, wanted %v", tc.expression, de.Result, tc.result)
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
		{"4d0-3d0+30", 30},
		{"2d0-1", -1},
		{"abs(0-3)", 3},
		{"floor(max(d0,d0)/2+3)", 3},
	}
	var de *ExpressionResult
	for _, tc := range testCases {
		t.Logf("evaluating %s", tc.expression)
		ctx := makeTestContext()
		de, err := EvaluateExpression(ctx, tc.expression)
		if err != nil {
			t.Fatalf("error evaluating \"%s\": %s", tc.expression, err)
		}
		if de.Result != tc.result {
			t.Errorf("evaluated %s; got result %v, wanted %v", tc.expression, de.Result, tc.result)
		}
	}
	i = de
}

func TestEvaluateExpressionRollCount(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		want       uint64
	}{
		{"single die", "d6", 1},
		{"multiple dice", "4d6", 4},
		{"two expressions", "1d6+1d6", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := makeTestContext()
			if _, err := EvaluateExpression(ctx, tt.expression); err != nil {
				t.Fatalf("error evaluating \"%s\": %s", tt.expression, err)
			}
			count, err := dice.CtxTotalRolls(ctx)
			if err != nil {
				t.Fatalf("CtxTotalRolls() error = %v", err)
			}
			if got := *count; got != tt.want {
				t.Errorf("CtxTotalRolls() = %v, want %v", got, tt.want)
			}
		})
	}
}
