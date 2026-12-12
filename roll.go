package dice

import (
	"context"
	"fmt"
	"strings"

	"github.com/travis-g/dice/ast"
)

// maxQueryDepth bounds recursive query resolution.
const maxQueryDepth = 32

// rendered is a rendered expression fragment.
type rendered struct {
	text string
	// dice reports whether the fragment contains a dice term.
	dice bool
	// compound reports whether the text has top-level binary operators, so a
	// parent expression must give it parentheses.
	compound bool
}

// diceResolver rolls dice terms and rewrites them to their totals while
// rendering the rolled expression.
type diceResolver struct {
	ctx    context.Context
	groups []*RollerGroup
}

// resolveRoot rolls every dice term in root and renders the rolled expression.
func (rs *diceResolver) resolveRoot(root *ast.Root, depth int) (rendered, error) {
	if root == nil || root.Expr == nil {
		return rendered{}, nil
	}
	return rs.resolveExpr(root.Expr, depth)
}

func (rs *diceResolver) resolveExpr(e *ast.Expr, depth int) (rendered, error) {
	if e == nil || e.L == nil {
		return rendered{}, ast.ErrInvalidStructField
	}
	left, err := rs.resolveTerm(e.L, depth)
	if err != nil {
		return rendered{}, err
	}
	if left.compound && len(e.R) > 0 {
		left.text = "(" + left.text + ")"
	}
	var b strings.Builder
	b.WriteString(left.text)
	containsDice := left.dice
	for _, opTerm := range e.R {
		if opTerm == nil || opTerm.Term == nil {
			return rendered{}, ast.ErrInvalidStructField
		}
		term, err := rs.resolveTerm(opTerm.Term, depth)
		if err != nil {
			return rendered{}, err
		}
		containsDice = containsDice || term.dice
		if term.compound {
			term.text = "(" + term.text + ")"
		}
		b.WriteString(opTerm.Op)
		b.WriteString(term.text)
	}
	return rendered{
		text:     b.String(),
		dice:     containsDice,
		compound: len(e.R) > 0 || left.compound,
	}, nil
}

func (rs *diceResolver) resolveTerm(t *ast.Term, depth int) (rendered, error) {
	if t == nil {
		return rendered{}, ast.ErrInvalidStructField
	}
	switch {
	case t.Dice != nil:
		group, err := rollDiceGroup(rs.ctx, t.Dice, t.Modifiers, t.GroupModifier)
		if err != nil {
			return rendered{}, err
		}
		total, err := group.Total(rs.ctx)
		if err != nil {
			return rendered{}, err
		}
		rs.groups = append(rs.groups, group)
		t.Number = ptr(total)
		t.Dice = nil
		t.Modifiers = nil
		t.GroupModifier = nil
		return rendered{text: group.Expression(), dice: true}, nil
	case t.Subexpr != nil:
		inner, err := rs.resolveExpr(t.Subexpr, depth)
		if err != nil {
			return rendered{}, err
		}
		return rendered{text: "(" + inner.text + ")", dice: inner.dice}, nil
	case t.Query != nil:
		return rs.resolveQuery(t, depth)
	case t.Func != nil:
		return rs.resolveFunc(t.Func, depth)
	case t.Number != nil:
		return rendered{text: t.String()}, nil
	default:
		return rendered{}, ast.ErrInvalidStructField
	}
}

func (rs *diceResolver) resolveFunc(f *ast.Func, depth int) (rendered, error) {
	var b strings.Builder
	b.WriteString(strings.ToLower(f.Name))
	b.WriteByte('(')
	containsDice := false
	if f.Args != nil {
		for i, arg := range f.Args.Arg {
			if arg == nil {
				return rendered{}, ast.ErrInvalidStructField
			}
			if i > 0 {
				b.WriteString(", ")
			}
			resolved, err := rs.resolveExpr(arg, depth)
			if err != nil {
				return rendered{}, err
			}
			containsDice = containsDice || resolved.dice
			b.WriteString(resolved.text)
		}
	}
	b.WriteByte(')')
	return rendered{text: b.String(), dice: containsDice}, nil
}

// resolveQuery resolves a query value. A value that contains dice is rolled,
// the query term is replaced by the total, and the rendered value is returned.
func (rs *diceResolver) resolveQuery(t *ast.Term, depth int) (rendered, error) {
	query := t.Query
	value, ok := query.Value(rs.ctx)
	if !ok {
		return rendered{text: query.String()}, nil
	}
	value = strings.TrimSpace(value)
	if depth >= maxQueryDepth {
		return rendered{}, fmt.Errorf("query %q nested more than %d levels deep", query.Name, maxQueryDepth)
	}
	subroot, err := ast.ParseString(value, false)
	if err != nil {
		return rendered{text: value}, nil
	}
	resolved, err := rs.resolveRoot(subroot, depth+1)
	if err != nil {
		return rendered{}, err
	}
	if !resolved.dice {
		return resolved, nil
	}
	total, err := subroot.Evaluate(rs.ctx)
	if err != nil {
		return rendered{}, err
	}
	t.Number = ptr(total)
	t.Query = nil
	return resolved, nil
}

// RollNotation parses a single dice notation term, such as "4d6kh3", and rolls
// it, returning the resulting group.
func RollNotation(ctx context.Context, notation string) (*RollerGroup, error) {
	root, err := ast.ParseString(notation, false)
	if err != nil {
		return nil, err
	}
	if root == nil || root.Expr == nil || root.Expr.L == nil || len(root.Expr.R) > 0 {
		return nil, fmt.Errorf("notation %q is not a single dice term", notation)
	}
	term := root.Expr.L
	if term.Dice == nil || term.Func != nil || term.Query != nil || term.Number != nil || term.Subexpr != nil {
		return nil, fmt.Errorf("notation %q is not a single dice term", notation)
	}
	ctx = NewContextFromContext(ctx)
	return rollDiceGroup(ctx, term.Dice, term.Modifiers, term.GroupModifier)
}

// rollDiceGroup converts an AST dice term and its modifiers into a RollerGroup
// and fully rolls it.
func rollDiceGroup(ctx context.Context, d *ast.Dice, modifiers []*ast.Modifier, groupModifiers []*ast.GroupModifier) (*RollerGroup, error) {
	props, err := newRollerProperties(d, modifiers, groupModifiers)
	if err != nil {
		return nil, err
	}
	// Reject dice sets whose count alone would exceed the context's maximum
	// number of rolls before any dice are allocated.
	if max, _ := CtxMaxRolls(ctx); uint64(props.Count) > max {
		return nil, ErrMaxRolls
	}
	group, err := NewRollerGroup(props)
	if err != nil {
		return nil, err
	}
	if err := group.FullRoll(ctx); err != nil {
		return nil, err
	}
	return group, nil
}

// newRollerProperties converts an AST dice term into the RollerProperties
// required by [NewRollerGroup].
func newRollerProperties(d *ast.Dice, modifiers []*ast.Modifier, groupModifiers []*ast.GroupModifier) (*RollerProperties, error) {
	if d == nil {
		return nil, ast.ErrInvalidStructField
	}
	props := &RollerProperties{
		DieModifiers:   ModifierList{},
		GroupModifiers: ModifierList{},
	}
	if d.Fudge {
		props.Type = TypeFudge
		props.Size = 1
	} else if d.Size != nil {
		props.Size = *d.Size
	}
	if d.Count != nil {
		props.Count = *d.Count
	}
	for _, m := range modifiers {
		mod, err := newModifier(m)
		if err != nil {
			return nil, err
		}
		switch mod.(type) {
		case *DropKeepModifier, *SortModifier:
			props.GroupModifiers = append(props.GroupModifiers, mod)
		default:
			props.DieModifiers = append(props.DieModifiers, mod)
		}
	}
	// Group modifiers (comparisons against the group total, such as f<19) are
	// not yet implemented by this package and are ignored.
	_ = groupModifiers
	return props, nil
}

// newModifier converts an AST modifier into a Modifier of this package.
func newModifier(m *ast.Modifier) (Modifier, error) {
	if m == nil {
		return nil, ErrNilModifier
	}
	typ := strings.ToLower(m.Type)

	var compare CompareOp
	if m.CompareOp != nil {
		compare = LookupCompareOp(*m.CompareOp)
	}
	target := 0
	if m.Value != nil {
		target = *m.Value
	}
	compareTarget := &CompareTarget{Compare: compare, Target: target}

	switch {
	case typ == "r" || typ == "ro":
		return &RerollModifier{CompareTarget: compareTarget, Once: typ == "ro"}, nil
	case typ == "cs":
		return &CriticalSuccessModifier{CompareTarget: compareTarget}, nil
	case typ == "cf":
		return &CriticalFailureModifier{CompareTarget: compareTarget}, nil
	case strings.HasPrefix(typ, "!"):
		return &ExplodeModifier{CompareTarget: compareTarget, Once: false}, nil
	case typ == "d" || typ == "dl" || typ == "dh" || typ == "k" || typ == "kl" || typ == "kh":
		num := 1
		if m.Value != nil {
			num = *m.Value
		}
		return &DropKeepModifier{Method: DropKeepMethod(typ), Num: num}, nil
	case typ == "s" || typ == "sa" || typ == "sd":
		direction := SortDirectionAscending
		if typ == "sd" {
			direction = SortDirectionDescending
		}
		return &SortModifier{Direction: direction}, nil
	default:
		return nil, fmt.Errorf("unknown modifier %q", m.Type)
	}
}
