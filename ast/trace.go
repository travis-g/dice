package ast

import (
	"context"
	"strings"

	"github.com/travis-g/dice"
)

type Tracer interface {
	// Trace returns a trace of the evaluation of the given node.
	Trace(ctx context.Context) (*EvaluationTrace, error)
}

// An EvaluationTrace records one step of an expression's evaluation. Each node
// mirrors the operation that produced Value, preserving the order of operations
// as a tree.
type EvaluationTrace struct {
	// Expression is the node's expression before any dice were rolled.
	Expression string `json:"expression"`

	// Value is the node's evaluated result.
	Value float64 `json:"value"`

	// Op is the operation that combined the node's children. Binary operators
	// use their symbol, parentheses use "()", and resolved queries use "?{}".
	// Function calls use the lowercased function name. Leaf nodes have no Op.
	Op string `json:"op,omitempty"`

	// Dice is the rolled group for dice leaf nodes.
	Dice *dice.RollerGroup `json:"dice,omitempty"`

	// Children are the operands combined into this node, in evaluation order.
	Children []*EvaluationTrace `json:"children,omitempty"`
}

// String renders the trace as an expression with dice leaves replaced by their
// rolled results.
func (t *EvaluationTrace) String() string {
	return t.render(0)
}

// DiceGroups returns every dice group within the trace in evaluation order.
func (t *EvaluationTrace) DiceGroups() []*dice.RollerGroup {
	if t == nil {
		return nil
	}
	groups := make([]*dice.RollerGroup, 0)
	t.collectDiceGroups(&groups)
	return groups
}

func (t *EvaluationTrace) collectDiceGroups(groups *[]*dice.RollerGroup) {
	if t == nil {
		return
	}
	if t.Dice != nil {
		*groups = append(*groups, t.Dice)
	}
	for _, child := range t.Children {
		child.collectDiceGroups(groups)
	}
}

func (t *EvaluationTrace) render(parentPrecedence int) string {
	if t == nil {
		return ""
	}
	if t.Dice != nil {
		return "(" + t.Dice.Expression() + ")"
	}
	switch t.Op {
	case "":
		return t.Expression
	case "()":
		if len(t.Children) == 0 {
			return t.Expression
		}
		return "(" + t.Children[0].String() + ")"
	case "?{}":
		if len(t.Children) == 0 {
			return t.Expression
		}
		return t.Children[0].String()
	}
	precedence := opPrecedence(t.Op)
	if precedence == 0 {
		args := make([]string, 0, len(t.Children))
		for _, child := range t.Children {
			args = append(args, child.String())
		}
		return t.Op + "(" + strings.Join(args, ", ") + ")"
	}
	if len(t.Children) != 2 {
		return t.Expression
	}
	rendered := t.Children[0].render(precedence) + t.Op + t.Children[1].render(precedence)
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
