package dice

import (
	"context"
	"fmt"
	"strconv"

	"github.com/travis-g/dice/ast"
)

// An EvaluationTrace is the result of evaluating a dice expression. It holds
// the original input, the rolled rendering, the rolled total, the dice groups
// rolled, and the pure math trace from the ast package.
type EvaluationTrace struct {
	// Original is the original expression input.
	Original string `json:"original"`

	// Rolled is the original expression but with any dice expressions rolled
	// and expanded.
	Rolled string `json:"rolled"`

	// Result is the expression's evaluated total.
	Result float64 `json:"result"`

	// Dice is the list of dice groups rolled as part of the expression.
	Dice []*Group `json:"dice,omitempty"`

	// AST is the ast package's trace after dice terms were replaced by their
	// totals.
	AST *ast.EvaluationTrace `json:"ast,omitempty"`
}

// String implements fmt.Stringer.
func (et *EvaluationTrace) String() string {
	if et == nil {
		return ""
	}
	// as there could be a float/decimal result, format the float properly
	return fmt.Sprintf("%s = %s", et.Rolled, strconv.FormatFloat(et.Result, 'f', -1, 64))
}

// GoString implements fmt.GoStringer.
func (et *EvaluationTrace) GoString() string {
	return fmt.Sprintf("%#v", *et)
}

/*
EvaluateExpression evaluates a string expression of dice, math, or a combination of the
two, and returns the resulting EvaluationTrace. The evaluation order needs to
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
func EvaluateExpression(ctx context.Context, expression string) (*EvaluationTrace, error) {
	// ensure the context has a roll counter and maximum rolls, if not present
	ctx = NewContextFromContext(ctx)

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
		return nil, ErrNilResult
	}

	return &EvaluationTrace{
		Original: expression,
		Rolled:   trace.String(),
		Result:   trace.Value,
		Dice:     roller.groups,
		AST:      trace,
	}, nil
}
