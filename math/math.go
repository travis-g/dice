package math

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/travis-g/dice"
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

	// Dice is the list of dice groups rolled as part of the expression. As dice
	// are rolled, their GroupProperties are retrieved.
	Dice []*dice.RollerGroup `json:"dice,omitempty"`

	// Trace is the full evaluation tree of the expression, preserving each step
	// of the evaluation in order of operations.
	Trace *ast.EvaluationTrace `json:"trace,omitempty"`
}

// String implements fmt.Stringer.
func (de *ExpressionResult) String() string {
	if de == nil {
		return ""
	}
	// as there could be a float/decimal result, format the float properly
	return fmt.Sprintf("%s = %s", de.Rolled, strconv.FormatFloat(de.Result, 'f', -1, 64))
}

// GoString implements fmt.GoStringer.
func (de *ExpressionResult) GoString() string {
	return fmt.Sprintf("%#v", *de)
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

Expressions are parsed and evaluated through the ast package using direct AST
traversal.
*/
func EvaluateExpression(ctx context.Context, expression string) (*ExpressionResult, error) {
	// ensure the context has a roll counter and maximum rolls, if not present
	ctx = dice.NewContextFromContext(ctx)

	de := &ExpressionResult{
		Original: expression,
		Dice:     make([]*dice.RollerGroup, 0),
	}

	expression = strings.ToLower(expression)

	params, _ := dice.CtxParameters(ctx)
	if len(params) > 0 {
		// TODO: better nesting failout is necessary
		for i := 0; i < dice.MaxDepth; i++ {
			replaced := expression
			for old, new := range params {
				// HACK: lowercase these strings beforehand
				replaced = strings.ReplaceAll(replaced, strings.ToLower(old), strings.ToLower(new))
			}

			if replaced == expression {
				break
			}
			expression = replaced
		}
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
		return nil, ErrNilExpression
	}

	trace, err := root.Trace(ctx)
	if err != nil {
		return nil, err
	}
	if trace == nil {
		return de, ErrNilResult
	}

	de.Trace = trace
	de.Result = trace.Value
	de.Rolled = trace.String()
	de.Dice = append(de.Dice, trace.DiceGroups()...)

	return de, nil
}

// Math package errors.
var (
	ErrNilExpression = errors.New("nil expression")
	ErrNilResult     = errors.New("nil result")
)

// ParseExpressionWithFunc
//
// rolledBytes, err := ParseExpressionWithFunc(ctx, dice.DiceWithModifiersExpressionRegex, de.Original, )
func ParseExpressionWithFunc(ctx context.Context, regexp *regexp.Regexp, expression string, repl func([]byte) []byte) (string, error) {
	bytes := regexp.ReplaceAllFunc([]byte(expression), repl)
	return string(bytes), nil
}
