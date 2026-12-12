package ast

import (
	"context"
	"errors"
)

// contextKey is an internal custom type for request context keys.
type contextKey string

func (k contextKey) String() string {
	return "ast context value " + string(k)
}

// Context keys used during evaluation.
var (
	// CtxKeyParameters is the context key for arbitrary query parameters
	// (map[string]string) used to resolve query expressions.
	CtxKeyParameters = contextKey("parameters")

	// CtxKeyDiceRoller is the context key for the [DiceRoller] used to roll
	// dice terms during evaluation. Evaluating a dice term without a roller in
	// the context returns [ErrNoDiceRoller].
	CtxKeyDiceRoller = contextKey("dice roller")

	// CtxKeyFunctions is the context key for functions to be used in the
	// request. NOTE: unimplemented.
	CtxKeyFunctions = contextKey("functions")
)

// ErrNoDiceRoller is returned when a dice term is evaluated without a
// [DiceRoller] in the context.
var ErrNoDiceRoller = errors.New("no dice roller in context")

// A DiceRoller rolls dice terms encountered while evaluating an expression.
// The ast package parses and evaluates expressions but does not roll dice
// itself; a DiceRoller must be provided in the context under
// [CtxKeyDiceRoller].
type DiceRoller interface {
	// RollDice rolls the given dice term, including its modifiers, and
	// returns the rolled group.
	RollDice(ctx context.Context, d *Dice, modifiers []*Modifier, groupModifiers []*GroupModifier) (RolledDice, error)
}

// A RolledDice is a rolled group of dice, returned by [DiceRoller.RollDice].
// It is stored on dice leaves of an [EvaluationTrace].
type RolledDice interface {
	// Expression renders the rolled group's kept dice as an expression, for
	// example "[2, 3, 4]".
	Expression() string

	// Total returns the group's total, excluding any dropped dice.
	Total(ctx context.Context) (float64, error)
}
