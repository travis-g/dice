package ast

import (
	"context"
	"strings"
)

type Tracer interface {
	// Trace returns a trace of the evaluation of the given node.
	Trace(ctx context.Context) (*EvaluationTrace, error)
}

// An EvaluationTrace records one step of an expression's evaluation. Each node
// mirrors the operation that produced Value, preserving the order of operations
// as a tree.
type EvaluationTrace struct {
	// Expression is the node's source expression.
	Expression string `json:"expression"`

	// Value is the node's evaluated result.
	Value float64 `json:"value"`

	// Rendered is the rendered dice result for a dice leaf, such as
	// "[2, 3, 4]". It is set only when the leaf is evaluated through a
	// [Roller].
	Rendered string `json:"rendered,omitempty"`

	// Op is the operation that combined the node's children. Binary operators
	// use their symbol, parentheses use "()", and resolved queries use "?{}".
	// Function calls use the lowercased function name. Leaf nodes have no Op.
	Op string `json:"op,omitempty"`

	// Children are the operands combined into this node, in evaluation order.
	Children []*EvaluationTrace `json:"children,omitempty"`
}

// String renders the trace as an expression.
func (et *EvaluationTrace) String() string {
	return et.render(0)
}

func (et *EvaluationTrace) render(parentPrecedence int) string {
	if et == nil {
		return ""
	}
	switch et.Op {
	case "":
		if et.Rendered != "" {
			return et.Rendered
		}
		return et.Expression
	case "()":
		if len(et.Children) == 0 {
			return et.Expression
		}
		return "(" + et.Children[0].String() + ")"
	case "?{}":
		if len(et.Children) == 0 {
			return et.Expression
		}
		return et.Children[0].render(parentPrecedence)
	}
	precedence := opPrecedence(et.Op)
	if precedence == 0 {
		args := make([]string, 0, len(et.Children))
		for _, child := range et.Children {
			args = append(args, child.String())
		}
		return et.Op + "(" + strings.Join(args, ", ") + ")"
	}
	if len(et.Children) != 2 {
		return et.Expression
	}
	rendered := et.Children[0].render(precedence) + et.Op + et.Children[1].render(precedence)
	if precedence < parentPrecedence {
		return "(" + rendered + ")"
	}
	return rendered
}

// opPrecedence returns the evaluation precedence of a binary operator, or 0 if
// op is not a binary operator. Higher values bind tighter.
func opPrecedence(op string) int {
	switch op {
	case "**", "^":
		return 4
	case "*", "/", "%":
		return 3
	case "+", "-":
		return 2
	case "<<", ">>":
		return 1
	default:
		return 0
	}
}
