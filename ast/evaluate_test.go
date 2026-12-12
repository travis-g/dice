package ast

import (
	"context"
	"errors"
	"reflect"
	"testing"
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
		{"-1", -1, false},
		{"1--1", 2, false},
		{"?{foo}", 1, false},
		{"?{bar}", 3, false},
		{"?{foo}+?{bar}", 4, false},
		{"?{unset}", 0, true},    // won't resolve
		{"?{unset|1}", 1, false}, // default option
		{"min(?{foo}, 2)", 1, false},
		{"min(?{unset|1}, 2)", 1, false},
		{"max(?{foo}, 2)", 2, false},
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

func TestEvaluateRootWithDice(t *testing.T) {
	ctx := newContextWithParams(testParams)
	tests := []struct {
		name       string
		expression string
		wantValue  float64
		wantTrace  string
		wantTerms  []string
	}{
		{"dice and math", "1d6+1", 3, "[2]+1", []string{"d6"}},
		{"dice in function", "max(1d6, 1)", 2, "max([2], 1)", []string{"d6"}},
		{"dice in query", "?{roll}+1", 3, "[2]+1", []string{"2d20"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, err := ParseString(tt.expression, false)
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}
			roller := &stubRoller{}
			trace, err := root.TraceWith(ctx, roller)
			if err != nil {
				t.Fatalf("TraceWith() error = %v", err)
			}
			if trace.Value != tt.wantValue {
				t.Errorf("TraceWith() value = %v, want %v", trace.Value, tt.wantValue)
			}
			if got := trace.String(); got != tt.wantTrace {
				t.Errorf("TraceWith() trace = %q, want %q", got, tt.wantTrace)
			}
			if !reflect.DeepEqual(roller.terms, tt.wantTerms) {
				t.Errorf("Roll() terms = %v, want %v", roller.terms, tt.wantTerms)
			}
			got, err := root.EvaluateWith(ctx, &stubRoller{})
			if err != nil {
				t.Fatalf("EvaluateWith() error = %v", err)
			}
			if got != tt.wantValue {
				t.Errorf("EvaluateWith() = %v, want %v", got, tt.wantValue)
			}
			if got != trace.Value {
				t.Errorf("EvaluateWith() = %v, want trace.Value %v", got, trace.Value)
			}
		})
	}
}

// stubRoller returns a fixed total for every dice term.
type stubRoller struct {
	terms []string
}

var _ Roller = (*stubRoller)(nil)

func (s *stubRoller) Roll(ctx context.Context, d *Dice, modifiers []*Modifier, groupModifiers []*GroupModifier) (float64, string, error) {
	s.terms = append(s.terms, d.String())
	return 2, "[2]", nil
}

func TestEvaluateRootContainsDice(t *testing.T) {
	ctx := newContextWithParams(testParams)
	tests := []struct {
		name       string
		expression string
		want       bool
	}{
		{"pure math", "1+2*3", false},
		{"dice", "1d6", true},
		{"dice and math", "1+1d6", true},
		{"dice in function", "max(1, 1d6)", true},
		{"dice in subexpression", "(1d6+1)*2", true},
		{"dice query", "?{roll}", true},
		{"pure query", "?{bar}", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, err := ParseString(tt.expression, false)
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}
			if got := root.ContainsDice(ctx); got != tt.want {
				t.Errorf("ContainsDice() = %v, want %v", got, tt.want)
			}
			_, err = root.Evaluate(ctx)
			if tt.want {
				if !errors.Is(err, ErrContainsDice) {
					t.Errorf("Evaluate() error = %v, want %v", err, ErrContainsDice)
				}
				return
			}
			if err != nil {
				t.Errorf("Evaluate() error = %v", err)
			}
		})
	}
}

func TestEvaluateRootDiceErrorPrecedence(t *testing.T) {
	ctx := newContextWithParams(testParams)
	tests := []struct {
		name       string
		expression string
		wantErr    error
	}{
		{"division after dice", "1d6 + (1/0)", ErrDivisionByZero},
		{"division before dice", "1/0 + 1d6", ErrDivisionByZero},
		{"division in function argument", "min(1d6, 1/0)", ErrDivisionByZero},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, err := ParseString(tt.expression, false)
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}
			if _, err := root.Evaluate(ctx); !errors.Is(err, tt.wantErr) {
				t.Errorf("Evaluate() error = %v, want %v", err, tt.wantErr)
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
