package ast

import (
	"context"
	"fmt"
)

// A Roller rolls dice terms on behalf of [Root.TraceWith]. It returns the
// term's total and its rendered result, such as "[2, 3, 4]". The ast package
// calls the roller for each dice term and does not modify the term.
type Roller interface {
	Roll(ctx context.Context, d *Dice, modifiers []*Modifier, groupModifiers []*GroupModifier) (total float64, rendered string, err error)
}

// contextKey is an internal custom type for request context keys.
type contextKey string

var _ fmt.Stringer = contextKey("")

func (k contextKey) String() string {
	return "ast context value " + string(k)
}

// Context keys used during evaluation.
var (
	// CtxKeyParameters is the context key for arbitrary query parameters
	// (map[string]string) used to resolve query expressions.
	CtxKeyParameters = contextKey("parameters")

	// CtxKeyFunctions is the context key for functions to be used in the
	// request. NOTE: unimplemented.
	CtxKeyFunctions = contextKey("functions")
)
