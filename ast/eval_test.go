package ast

import (
	"testing"

	"github.com/travis-g/dice"
)

var _ Tracer = (*Root)(nil)

// TestEvaluateRoot tests that expressions evaluate in general. It does not test
// the correctness of the evaluation, only that expressions can be evaluated as
// expected.
func TestEvaluateRoot(t *testing.T) {
	testCases := []struct {
		expression string
		want       float64
		wantErr    bool
	}{
		{"1+1", 2, false},
		{"3+5*2", 13, false},
		{"(3+5)*2", 16, false},
		{"2*3**2", 18, false},
		{"(2*3)**2", 36, false},
		{"10-(3+2)", 5, false},
		{"1/2", 0.5, false},
		{"min(1,2)", 1, false},
		{"min(1)", 1, false},
		{"max(1,2)", 2, false},
		{"round(1.5)", 2, false},
		{"abs(-1)", 1, false},
		{"abs(0-3)", 3, false},
		{"max(1 + 2, 0)", 3, false},
		{"min(1 + 2, 0)", 0, false},
		{"1d1", 1, false},
		{"1d1-1", 0, false},
		{"1d0-1", -1, false},
		{"2d1dl-1", 0, false},
		{"-1", -1, false},
		{"1--1", 2, false},
		{"2d0", 0, false},
		{"2d0-1d0", 0, false},
		{"2d1d1", 1, false},
		{"2d1k1", 1, false},
		{"2d1d", 1, false},
		{"2d1k1", 1, false},
		{"2d1d2", 0, false},
		{"?{foo}", 1, false},
		{"?{bar}", 3, false},
		{"?{foo}+?{bar}", 4, false},
		{"?{unset}", 0, true},    // won't resolve
		{"?{unset|1}", 1, false}, // default option
		{"min(?{foo}, 2)", 1, false},
		{"min(?{unset|1}, 2)", 1, false},
		{"max(?{foo}, 2)", 2, false},
		{"max(?{roll}, 41)", 41, false},
		{"?{macro}", 2, false},
		{"?{2d20}", 1, false},
	}

	for _, tc := range testCases {
		ctx := newContextWithParams(testParams)
		t.Run(tc.expression, func(t *testing.T) {
			root, err := ParseString(tc.expression, false)
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}
			got, err := root.Evaluate(ctx)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Evaluate() error = %v, wantErr %v", err, tc.wantErr)
			}
			if err == nil && got != tc.want {
				t.Fatalf("Evaluate() = %v, want %v", got, tc.want)
			}
		})
	}
}

func Test_evaluateExpressionValues(t *testing.T) {
	tests := []struct {
		name    string
		values  []float64
		ops     []string
		want    float64
		wantErr bool
	}{
		{"addition", []float64{1, 2}, []string{"+"}, 3, false},
		{"subtraction", []float64{5, 3}, []string{"-"}, 2, false},
		{"multiplication", []float64{2, 3}, []string{"*"}, 6, false},
		{"division", []float64{10, 2}, []string{"/"}, 5, false},
		{"modulo", []float64{10, 3}, []string{"%"}, 1, false},
		{"power", []float64{3, 3}, []string{"**"}, 27, false},
		{"caret", []float64{3, 3}, []string{"^"}, 27, false},
		{"shift_left", []float64{1, 2}, []string{"<<"}, 4, false},
		{"shift_right", []float64{8, 3}, []string{">>"}, 1, false},
		{"order_of_operations", []float64{2, 3, 4}, []string{"+", "*"}, 14, false},
		{"order_of_operations_alt", []float64{2, 3, 4}, []string{"*", "+"}, 10, false},
		{"no_args", []float64{}, []string{}, 0, true},
		{"invalid_arg_count", []float64{1}, []string{"+"}, 0, true},
		{"invalid_struct_field", []float64{}, []string{"+", "-"}, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := evaluateExpressionValues(tt.values, tt.ops)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("evaluateExpressionValues() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("evaluateExpressionValues() succeeded unexpectedly")
			}
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("evaluateExpressionValues() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEvaluateRootRollCount(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		want       uint64
		wantErr    bool
	}{
		{"single die", "1d6", 1, false},
		{"multiple dice", "4d6", 4, false},
		{"modifiers add no rolls", "4d6kh3", 4, false},
		{"nested query roll", "?{roll}", 2, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := dice.NewContextFromContext(newContextWithParams(testParams))
			root, err := ParseString(tt.expression, false)
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}
			if _, err := root.Evaluate(ctx); (err != nil) != tt.wantErr {
				t.Fatalf("Evaluate() error = %v, wantErr %v", err, tt.wantErr)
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

func TestEvaluateRootRollCountAccumulates(t *testing.T) {
	ctx := dice.NewContextFromContext(newContextWithParams(testParams))
	root, err := ParseString("1d6", false)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	for i := 0; i < 2; i++ {
		if _, err := root.Evaluate(ctx); err != nil {
			t.Fatalf("Evaluate() error = %v", err)
		}
	}
	count, err := dice.CtxTotalRolls(ctx)
	if err != nil {
		t.Fatalf("CtxTotalRolls() error = %v", err)
	}
	if got := *count; got != 2 {
		t.Errorf("CtxTotalRolls() = %v, want %v", got, uint64(2))
	}
}
