package ast

import (
	"context"
	"sort"
	"strconv"
	"strings"
)

// fakeRoller is a deterministic [DiceRoller] for tests: every die face equals
// the die's size (or 1 for fudge dice), so rerolls and explosions can never
// trigger.
type fakeRoller struct{}

var _ DiceRoller = fakeRoller{}

// RollDice implements [DiceRoller]. Criticals, rerolls and explosions are
// no-ops (the faces they would match can never occur); drop/keep and sort
// modifiers are applied as this package's consumers expect.
func (fakeRoller) RollDice(ctx context.Context, d *Dice, modifiers []*Modifier, groupModifiers []*GroupModifier) (RolledDice, error) {
	if d == nil {
		return nil, ErrInvalidStructField
	}
	count := 1
	if d.Count != nil {
		count = *d.Count
	}
	size := 6
	if d.Size != nil {
		size = *d.Size
	}
	if d.Fudge {
		size = 1
	}

	faces := make([]float64, count)
	for i := range faces {
		faces[i] = float64(size)
	}
	faces = fakeApplyModifiers(faces, modifiers)

	return &fakeRolledDice{faces: faces}, nil
}

// fakeApplyModifiers applies drop/keep and sort modifiers to the faces of a
// rolled group; other modifier types are ignored.
func fakeApplyModifiers(faces []float64, modifiers []*Modifier) []float64 {
	for _, m := range modifiers {
		if m == nil {
			continue
		}
		num := 1
		if m.Value != nil {
			num = *m.Value
		}
		switch m.Type {
		case "d", "dl":
			faces = fakeDrop(faces, num, false)
		case "dh":
			faces = fakeDrop(faces, num, true)
		case "k", "kh":
			faces = fakeKeep(faces, num, true)
		case "kl":
			faces = fakeKeep(faces, num, false)
		case "s", "sa", "sd":
			faces = append([]float64(nil), faces...)
			sort.Slice(faces, func(i, j int) bool {
				if m.Type == "sd" {
					return faces[i] > faces[j]
				}
				return faces[i] < faces[j]
			})
		}
	}
	return faces
}

// fakeDrop removes the num lowest (or highest when high is true) faces from
// the group, marking them dropped.
func fakeDrop(faces []float64, num int, high bool) []float64 {
	if num <= 0 {
		return faces
	}
	if num >= len(faces) {
		return []float64{}
	}
	faces = append([]float64(nil), faces...)
	sort.Slice(faces, func(i, j int) bool { return faces[i] < faces[j] })
	if high {
		// keep only the len-num lowest
		return faces[:len(faces)-num]
	}
	return faces[num:]
}

// fakeKeep keeps only the num highest (or lowest when high is false) faces,
// marking the rest dropped.
func fakeKeep(faces []float64, num int, high bool) []float64 {
	if num <= 0 {
		return []float64{}
	}
	if num >= len(faces) {
		return faces
	}
	faces = append([]float64(nil), faces...)
	sort.Slice(faces, func(i, j int) bool { return faces[i] < faces[j] })
	if high {
		return faces[len(faces)-num:]
	}
	return faces[:num]
}

// fakeRolledDice is a [RolledDice] backed by a list of die faces.
type fakeRolledDice struct {
	faces []float64
}

var _ RolledDice = (*fakeRolledDice)(nil)

// Expression implements [RolledDice], rendering the group like a real
// [dice.Group] would.
func (f *fakeRolledDice) Expression() string {
	if f == nil {
		return ""
	}
	parts := make([]string, len(f.faces))
	for i, v := range f.faces {
		parts[i] = strconv.FormatFloat(v, 'f', -1, 64)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// Total implements [RolledDice], returning the sum of the group's faces.
func (f *fakeRolledDice) Total(context.Context) (float64, error) {
	if f == nil {
		return 0, nil
	}
	var total float64
	for _, v := range f.faces {
		total += v
	}
	return total, nil
}
