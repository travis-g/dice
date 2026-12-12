package dice

import (
	"context"
	"fmt"
	"strings"

	"github.com/travis-g/dice/ast"
)

// diceRoller rolls dice terms for the ast package and records each rolled
// group.
type diceRoller struct {
	groups []*RollerGroup
}

var _ ast.Roller = (*diceRoller)(nil)

// Roll rolls a dice term and returns its total and rendered result.
func (e *diceRoller) Roll(ctx context.Context, d *ast.Dice, modifiers []*ast.Modifier, groupModifiers []*ast.GroupModifier) (float64, string, error) {
	group, err := rollDiceGroup(ctx, d, modifiers, groupModifiers)
	if err != nil {
		return 0, "", err
	}
	total, err := group.Total(ctx)
	if err != nil {
		return 0, "", err
	}
	e.groups = append(e.groups, group)
	return total, group.Expression(), nil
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
	if d == nil {
		return nil, ast.ErrInvalidStructField
	}
	typ := TypePolyhedron
	size := 0
	if d.Fudge {
		typ = TypeFudge
		size = 1
	} else if d.Size != nil {
		size = *d.Size
	}
	count := 0
	if d.Count != nil {
		count = *d.Count
	}
	dieModifiers, groupLevelModifiers, err := newModifiers(modifiers)
	if err != nil {
		return nil, err
	}
	// Group modifiers (comparisons against the group total, such as f<19) are
	// not yet implemented by this package and are ignored.
	_ = groupModifiers
	// Reject dice sets whose count alone would exceed the context's maximum
	// number of rolls before any dice are allocated.
	if max, _ := CtxMaxRolls(ctx); uint64(count) > max {
		return nil, ErrMaxRolls
	}
	group, err := NewRollerGroup(count, size, typ, dieModifiers, groupLevelModifiers)
	if err != nil {
		return nil, err
	}
	if err := group.FullRoll(ctx); err != nil {
		return nil, err
	}
	return group, nil
}

// newModifiers converts AST modifiers into dice modifiers and splits them into
// die modifiers and group modifiers.
func newModifiers(modifiers []*ast.Modifier) (dieModifiers, groupModifiers ModifierList, err error) {
	dieModifiers = ModifierList{}
	groupModifiers = ModifierList{}
	for _, m := range modifiers {
		mod, err := newModifier(m)
		if err != nil {
			return nil, nil, err
		}
		switch mod.(type) {
		case *DropKeepModifier, *SortModifier:
			groupModifiers = append(groupModifiers, mod)
		default:
			dieModifiers = append(dieModifiers, mod)
		}
	}
	return dieModifiers, groupModifiers, nil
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
