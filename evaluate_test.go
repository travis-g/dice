package dice

import (
	"context"
	"fmt"
	"math/rand"
	"testing"

	"github.com/travis-g/dice/ast"
)

// Ensure EvaluationTrace implements the formatter interfaces.
var (
	_ fmt.Stringer   = (*EvaluationTrace)(nil)
	_ fmt.GoStringer = (*EvaluationTrace)(nil)
)

// write-only global variable to prevent compiler optimizations
var global any

// function to use math/rand as the RNG source
func setSourceMathRand() {
	seed, _ := CryptoInt64()
	Source = rand.New(rand.NewSource(seed))
}

func makeTestContext() (ctx context.Context) {
	ctx = NewContextFromContext(context.Background())
	return
}

func init() {
	setSourceMathRand()
}

func BenchmarkEvaluateExpression(b *testing.B) {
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
	}
	var de *EvaluationTrace
	for _, bmark := range benchmarks {
		ctx := makeTestContext()
		b.Run(bmark.expression, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				de, _ = EvaluateExpression(ctx, bmark.expression)
			}
		})
	}
	global = de
}

// BenchmarkEvaluateExpressionCount sweeps the dice count. It is a scaling
// sweep, not a regression signal, so it is skipped in short mode.
func BenchmarkEvaluateExpressionCount(b *testing.B) {
	if testing.Short() {
		b.Skip("scaling sweep skipped in short mode")
	}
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
	}
	var de *EvaluationTrace
	for _, bmark := range benchmarks {
		ctx := makeTestContext()
		b.Run(bmark.expression, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				de, _ = EvaluateExpression(ctx, bmark.expression)
			}
		})
	}
	global = de
}

// BenchmarkEvaluateExpressionSize sweeps the die size. It is a scaling sweep,
// not a regression signal, so it is skipped in short mode.
func BenchmarkEvaluateExpressionSize(b *testing.B) {
	if testing.Short() {
		b.Skip("scaling sweep skipped in short mode")
	}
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
	var de *EvaluationTrace
	for _, bmark := range benchmarks {
		ctx := makeTestContext()
		b.Run(bmark.expression, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				de, _ = EvaluateExpression(ctx, bmark.expression)
			}
		})
	}
	global = de
}

// BenchmarkEvaluateExpressionDiceFunctions sweeps the math functions. It is a
// scaling sweep, not a regression signal, so it is skipped in short mode.
func BenchmarkEvaluateExpressionDiceFunctions(b *testing.B) {
	if testing.Short() {
		b.Skip("scaling sweep skipped in short mode")
	}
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
	var de *EvaluationTrace
	for _, bmark := range benchmarks {
		ctx := makeTestContext()
		b.Run(bmark.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				de, _ = EvaluateExpression(ctx, bmark.expression)
			}
		})
	}
	global = de
}

// BenchmarkEvaluateExpressionModifiers measures the full expression path,
// including parsing and query substitution, for notations with modifiers that
// appear in typical play.
func BenchmarkEvaluateExpressionModifiers(b *testing.B) {
	b.ReportAllocs()
	seedSource(b)
	ctx := makeTestContext()
	var de *EvaluationTrace
	for _, notation := range benchNotations {
		b.Run(notation, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				de, _ = EvaluateExpression(ctx, notation)
			}
		})
	}
	global = de
}

func TestEvaluateExpressionDiceFunctions(t *testing.T) {
	testCases := []struct {
		expression string
		result     float64
	}{
		{"min(0, 1)", 0},
		{"min(1, 0)", 0},
		{"max(0, 1)", 1},
		{"max(1, 0)", 1},
		{"floor(0.5)", 0},
		{"floor(0.6)", 0},
		{"ceil(0.5)", 1},
		{"ceil(0.4)", 1},
		{"round(0.5)", 1},
		{"round(0.6)", 1},
		{"round(0.4)", 0},
	}
	var de *EvaluationTrace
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
	global = de
}

func TestEvaluateExpression(t *testing.T) {
	testCases := []struct {
		expression string
		result     float64
	}{
		{"1", 1},
		{"d1", 1},
		{"d0", 0},
		{"4d0-3d0+30", 30},
		{"2d0-1", -1},
		{"abs(0-3)", 3},
		{"floor(max(d0,d0)/2+3)", 3},
	}
	var de *EvaluationTrace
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
	global = de
}

func TestEvaluateExpressionDiceNotation(t *testing.T) {
	testCases := []struct {
		expression string
		result     float64
	}{
		{"1d1", 1},
		{"1d1-1", 0},
		{"1d0-1", -1},
		{"2d1dl-1", 0},
		{"2d0", 0},
		{"2d0-1d0", 0},
		{"2d1d1", 1},
		{"2d1k1", 1},
		{"2d1d", 1},
		{"2d1d2", 0},
	}
	var de *EvaluationTrace
	for _, tc := range testCases {
		t.Run(tc.expression, func(t *testing.T) {
			de, err := EvaluateExpression(makeTestContext(), tc.expression)
			if err != nil {
				t.Fatalf("error evaluating %q: %s", tc.expression, err)
			}
			if de.Result != tc.result {
				t.Errorf("evaluated %s; got result %v, wanted %v", tc.expression, de.Result, tc.result)
			}
		})
	}
	global = de
}

func TestEvaluateExpressionRolled(t *testing.T) {
	ctx := context.WithValue(makeTestContext(), ast.CtxKeyParameters, map[string]string{
		"math": "2+3",
		"roll": "1d1",
	})
	tests := []struct {
		name       string
		expression string
		want       string
	}{
		{"pure math", "1+2*3", "1+2*3"},
		{"single die", "1d1", "[1]"},
		{"multiple dice", "2d1", "[1, 1]"},
		{"dice and math", "2d1+3", "[1, 1]+3"},
		{"subexpression", "(1d1+2)*3", "([1]+2)*3"},
		{"function", "max(1d1, 2)", "max([1], 2)"},
		{"query value", "?{math}*2", "(2+3)*2"},
		{"query dice", "?{roll}+1", "[1]+1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			de, err := EvaluateExpression(ctx, tt.expression)
			if err != nil {
				t.Fatalf("error evaluating %q: %s", tt.expression, err)
			}
			if de.Rolled != tt.want {
				t.Errorf("EvaluateExpression(%q).Rolled = %q, want %q", tt.expression, de.Rolled, tt.want)
			}
		})
	}
}

func TestEvaluateExpressionTrace(t *testing.T) {
	de, err := EvaluateExpression(makeTestContext(), "1d1+2")
	if err != nil {
		t.Fatalf("error evaluating: %s", err)
	}
	if de == nil || de.AST == nil {
		t.Fatal("EvaluateExpression() trace is nil")
	}
	if got := de.Rolled; got != "[1]+2" {
		t.Errorf("Rolled = %q, want %q", got, "[1]+2")
	}
	if got := de.Result; got != 3 {
		t.Errorf("Result = %v, want %v", got, 3)
	}
	if got := len(de.Dice); got != 1 {
		t.Errorf("len(Dice) = %v, want 1", got)
	}
}

func TestEvaluateExpressionQueryParameters(t *testing.T) {
	ctx := context.WithValue(NewContextFromContext(context.Background()), ast.CtxKeyParameters, map[string]string{
		"foo":  "1d1",
		"qux":  "2+3",
		"2d20": "1",
	})

	tests := []struct {
		name       string
		expression string
		want       float64
		wantErr    bool
	}{
		{"query", "?{foo}", 1, false},
		{"query case insensitive", "?{FOO}", 1, false},
		{"query default option", "?{unset|5}", 5, false},
		{"query and query", "?{foo} + ?{qux}", 6, false},
		{"two queries", "?{foo} + ?{2d20}", 2, false},
		{"ambiguous query name", "?{2d20}", 1, false},
		{"unresolved query", "?{missing}", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			de, err := EvaluateExpression(ctx, tt.expression)
			if (err != nil) != tt.wantErr {
				t.Fatalf("EvaluateExpression(%q) error = %v, wantErr %v", tt.expression, err, tt.wantErr)
			}
			if !tt.wantErr && de.Result != tt.want {
				t.Errorf("EvaluateExpression(%q) = %v, want %v", tt.expression, de.Result, tt.want)
			}
		})
	}
}

func TestEvaluateExpressionRollCount(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		want       uint64
	}{
		{"single die", "d6", 1},
		{"multiple dice", "4d6", 4},
		{"modifiers add no rolls", "4d6kh3", 4},
		{"two expressions", "1d6+1d6", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := makeTestContext()
			if _, err := EvaluateExpression(ctx, tt.expression); err != nil {
				t.Fatalf("error evaluating \"%s\": %s", tt.expression, err)
			}
			count, err := CtxTotalRolls(ctx)
			if err != nil {
				t.Fatalf("CtxTotalRolls() error = %v", err)
			}
			if got := *count; got != tt.want {
				t.Errorf("CtxTotalRolls() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEvaluateExpressionRollCountNestedQuery(t *testing.T) {
	ctx := context.WithValue(makeTestContext(), ast.CtxKeyParameters, map[string]string{
		"roll": "2d20",
	})
	if _, err := EvaluateExpression(ctx, "?{roll}"); err != nil {
		t.Fatalf("error evaluating: %s", err)
	}
	count, err := CtxTotalRolls(ctx)
	if err != nil {
		t.Fatalf("CtxTotalRolls() error = %v", err)
	}
	if got := *count; got != 2 {
		t.Errorf("CtxTotalRolls() = %v, want %v", got, uint64(2))
	}
}

func TestEvaluateExpressionFunctions(t *testing.T) {
	testCases := []struct {
		name       string
		expression string
		result     float64
	}{
		{"abs-neg", "abs(-1)", 1},
		{"abs-pos", "abs(1)", 1},
		{"abs-zero", "abs(0)", 0},
		{"ceil0.5", "ceil(0.5)", 1},
		{"ceil0", "ceil(0.0)", 0},
		{"floor0.5", "floor(0.5)", 0},
		{"floor0.6", "floor(0.6)", 0},
		{"max01", "max(0,1)", 1},
		{"min01", "min(0,1)", 0},
		{"round-down", "round(0.49)", 0},
		{"round-up", "round(0.5)", 1},
	}
	var de *EvaluationTrace
	for _, tc := range testCases {
		ctx := context.Background()
		de, err := EvaluateExpression(ctx, tc.expression)
		if err != nil {
			t.Fatalf("error evaluating %s: %s", tc.expression, err)
		}
		if de.Result != tc.result {
			t.Errorf("evaluated %s; got result %v, wanted %v", tc.expression, de.Result, tc.result)
		}
	}
	global = de
}
