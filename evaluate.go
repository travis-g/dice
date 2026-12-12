package dice

import (
	"context"
	"fmt"
	"strconv"

	"github.com/travis-g/dice/ast"
)

// An ExpressionResult is a representation of a dice roll that has been
// evaluated.
type ExpressionResult struct {
	// Original is the original expression input.
	Original string `json:"original"`

	// Rolled is the original expression but with any dice expressions rolled
	// and expanded.
	Rolled string `json:"rolled"`

	// Result is the expression's evaluated total.
	Result float64 `json:"result"`

	// Dice is the list of dice groups rolled as part of the expression.
	Dice []*RollerGroup `json:"dice,omitempty"`

	// Trace is the full dice-aware evaluation tree of the expression,
	// preserving each step of the evaluation in order of operations.
	Trace *EvaluationTrace `json:"trace,omitempty"`
}

// An EvaluationTrace is a dice-aware evaluation trace. It wraps the pure math
// trace from the ast package, the dice groups rolled before evaluation, and the
// rendered rolled expression.
type EvaluationTrace struct {
	// AST is the ast package's trace after dice terms were replaced by their
	// totals.
	AST *ast.EvaluationTrace `json:"ast,omitempty"`

	// Dice is the list of dice groups rolled as part of the expression.
	Dice []*RollerGroup `json:"dice,omitempty"`

	// Rolled is the expression with dice terms replaced by their rolled
	// groups.
	Rolled string `json:"rolled"`

	// Value is the expression's evaluated total.
	Value float64 `json:"value"`
}

// String implements fmt.Stringer.
func (er *ExpressionResult) String() string {
	if er == nil {
		return ""
	}
	// as there could be a float/decimal result, format the float properly
	return fmt.Sprintf("%s = %s", er.Rolled, strconv.FormatFloat(er.Result, 'f', -1, 64))
}

// GoString implements fmt.GoStringer.
func (er *ExpressionResult) GoString() string {
	return fmt.Sprintf("%#v", *er)
}

/*
EvaluateExpression evaluates a string expression of dice, math, or a combination of the
two, and returns the resulting ExpressionResult. The evaluation order needs to
follow order of operations.

The expression passed must evaluate to a float64 result. A parsable expression
could be a simple expression or more complex.

	d20
	2d20dl1+5
	4d6-3d5+30
	min(d20,d20)+1
	floor(max(d20,2d12k1)/2+3)

The ast package parses and evaluates the expression but does not roll dice.
This package supplies an [ast.Roller] that rolls each dice term during
evaluation. Context parameters are resolved from query expressions such as
?{name} during evaluation.
*/
func EvaluateExpression(ctx context.Context, expression string) (*ExpressionResult, error) {
	// ensure the context has a roll counter and maximum rolls, if not present
	ctx = NewContextFromContext(ctx)

	er := &ExpressionResult{
		Original: expression,
	}

	// check for context expiry before evaluating
	select {
	default:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	root, err := ast.ParseString(expression, false)
	if err != nil {
		return nil, err
	}
	if root == nil {
		return nil, ast.ErrNilExpression
	}

	// roll each dice term and substitute its total during evaluation
	roller := &diceRoller{}
	trace, err := root.TraceWith(ctx, roller)
	if err != nil {
		return nil, err
	}
	if trace == nil {
		return er, ErrNilResult
	}

	rolled := trace.String()
	er.Dice = roller.groups
	er.Result = trace.Value
	er.Rolled = rolled
	er.Trace = &EvaluationTrace{
		AST:    trace,
		Dice:   roller.groups,
		Rolled: rolled,
		Value:  trace.Value,
	}

	return er, nil
}
