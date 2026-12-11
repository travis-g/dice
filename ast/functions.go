package ast

import (
	"fmt"
	"math"
	"slices"
)

// mathFunc is the signature of a built-in math function evaluated by the AST.
type mathFunc func(args []float64) (float64, error)

// mathFunctions is the registry of built-in math functions, keyed by the
// lowercase function name used in expressions.
var mathFunctions = map[string]mathFunc{
	"abs": func(args []float64) (float64, error) {
		if len(args) != 1 {
			return 0, ErrInvalidArgCount
		}
		return math.Abs(args[0]), nil
	},
	"ceil": func(args []float64) (float64, error) {
		if len(args) != 1 {
			return 0, ErrInvalidArgCount
		}
		return math.Ceil(args[0]), nil
	},
	"floor": func(args []float64) (float64, error) {
		if len(args) != 1 {
			return 0, ErrInvalidArgCount
		}
		return math.Floor(args[0]), nil
	},
	"max": func(args []float64) (float64, error) {
		if len(args) < 1 {
			return 0, ErrNotEnoughArgs
		}
		return slices.Max(args), nil
	},
	"min": func(args []float64) (float64, error) {
		if len(args) < 1 {
			return 0, ErrNotEnoughArgs
		}
		return slices.Min(args), nil
	},
	"round": func(args []float64) (float64, error) {
		if len(args) != 1 {
			return 0, ErrInvalidArgCount
		}
		return math.Round(args[0]), nil
	},
}

// evaluateFunction evaluates a named function against args. The name must be
// lowercase; callers are expected to normalize it.
func evaluateFunction(name string, args []float64) (float64, error) {
	fn, ok := mathFunctions[name]
	if !ok {
		return 0, fmt.Errorf("unknown function %q", name)
	}
	return fn(args)
}
