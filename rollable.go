package dice

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"
)

// Roller must be implemented for an object to be considered rollable.
// Internally, a Roller and should maintain a "total rolls" count.
type Roller interface {
	// FullRoll rolls the object at the macro level, inclusive of testing and
	// applying modifiers.
	FullRoll(context.Context) error

	// Roll rolls and records the object's Result. Roll should not apply
	// modifiers. However, it should always increment [CtxKeyTotalRolls].
	Roll(context.Context) error

	// Reroll resets the object and should re-roll the core die by calling Roll.
	// Methods used by Reroll should not call FullRoll without safeguards to
	// prevent a stack overflow.
	Reroll(context.Context) error

	// Total returns the summed results, omitting any dropped results.
	Total(context.Context) (float64, error)

	// Value returns the rolled face value of the Roller, regardless of whether
	// the Roller was dropped. Value should be used when sorting.
	Value(context.Context) (float64, error)

	// Drop marks the object dropped based on a provided boolean.
	Drop(context.Context, bool)

	// IsDropped returns the dropped status of the Roller.
	IsDropped(context.Context) bool

	// Parent returns the parent of the Roller, or nil.
	Parent() Roller

	// SetParent sets the parent of the Roller.
	SetParent(Roller)

	// Add associates a Roller as a child.
	Add(Roller)

	// Must implement a String method; if the object has not been rolled String
	// should return a stringified representation of that can be re-parsed to
	// yield an equivalent property set.
	fmt.Stringer

	// Returns a valid DOT/Graphviz grammar for the Roller.
	ToGraphviz() string
}

// Markdowner is an optional interface for a Roller that can render itself as
// Markdown, for example to bold critical successes in a chat client.
type Markdowner interface {
	// Markdown returns a Markdown representation of the object.
	Markdown() string
}

// A Group is a set of Rollers that are rolled together. Modifiers at this level
// apply to the group as a whole, such as drop/keep and sort modifiers.
type Group struct {
	// Dice are the Rollers that belong to the group.
	Dice []Roller `json:"dice" mapstructure:"dice"`

	// Modifiers apply to the group as a whole.
	Modifiers ModifierList `json:"modifiers,omitempty" mapstructure:"modifiers"`

	parent Roller
}

// Total implements the Total method and sums a dice group's totals, excluding
// values of dropped dice.
func (g *Group) Total(ctx context.Context) (total float64, err error) {
	for _, dice := range g.Dice {
		result, err := dice.Total(ctx)
		if err != nil {
			return total, err
		}
		total += result
	}
	return
}

// Value returns the total value of a Group for sorting purposes. It should
// return the Group's Total still.
func (g *Group) Value(ctx context.Context) (float64, error) {
	return g.Total(ctx)
}

// String returns the group's kept dice as an array, followed by the group's
// total.
func (g *Group) String() string {
	t, _ := g.Total(context.TODO())
	return fmt.Sprintf("%s => %.0f", g.Expression(), t)
}

// Drop is (presently) a noop on the group.
func (g *Group) Drop(_ context.Context, _ bool) {
	// noop
}

// IsDropped returns whether the Group is dropped. It always returns false.
func (g *Group) IsDropped(_ context.Context) bool {
	return false
}

// Copy returns a copy of the dice within the group.
func (g *Group) Copy() []Roller {
	return slices.Clone(g.Dice)
}

// FullRoll implements the Roller interface's FullRoll method by rolling each
// Roller within the group and then applying the group's modifiers. This method
// is not thread safe.
func (g *Group) FullRoll(ctx context.Context) (err error) {
	// ensure the context has a roll counter and maximum rolls, if not present
	ctx = NewContextFromContext(ctx)

	// as Groups can extend if exploded, iterate by index until the end is
	// found. This is not thread safe.
	i := 0
	for i < len(g.Dice) {
		err = g.Dice[i].FullRoll(ctx)
		if err != nil {
			return err
		}
		i++
	}
	return g.applyModifiers(ctx)
}

// Roll rolls each of the dice in the group without applying their modifiers.
func (g *Group) Roll(ctx context.Context) (err error) {
	for _, dice := range g.Dice {
		err = dice.Roll(ctx)
		if err != nil {
			break
		}
	}
	return err
}

// Reroll implements the Reroll method by rerolling each Roller in the group and
// then applying the group's modifiers.
func (g *Group) Reroll(ctx context.Context) (err error) {
	for _, dice := range g.Dice {
		err = dice.Reroll(ctx)
		if err != nil {
			return err
		}
	}
	return g.applyModifiers(ctx)
}

// applyModifiers applies the group-level modifiers to the Group.
func (g *Group) applyModifiers(ctx context.Context) error {
	for _, mod := range g.Modifiers {
		if err := mod.Apply(ctx, g); err != nil {
			return err
		}
	}
	return nil
}

// Expression returns an array representation of the group's dice. Dice in the
// group that are unrolled are replaced with their roll notations and dropped
// dice results are omitted.
func (g *Group) Expression() string {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dice := make([]string, 0, len(g.Dice))
	for _, die := range g.Dice {
		if !die.IsDropped(ctx) {
			dice = append(dice, die.String())
		}
	}
	return "[" + strings.Join(dice, ", ") + "]"
}

// Parent returns the parent of the Group, or nil.
func (g *Group) Parent() Roller {
	return g.parent
}

// SetParent sets the parent of the Group.
func (g *Group) SetParent(r Roller) {
	g.parent = r
}

// Add associates a Roller with the Group and sets the Group as its parent.
func (g *Group) Add(r Roller) {
	r.SetParent(g)
	g.Dice = append(g.Dice, r)
}

// ToGraphviz returns a valid DOT/Graphviz grammar for the Group.
func (g *Group) ToGraphviz() string {
	var b bytes.Buffer
	fmt.Fprintf(&b, "\"%p\" [label=\"%T\"];\n", g, g)
	for _, die := range g.Dice {
		fmt.Fprintf(&b, "%s", die.ToGraphviz())
		fmt.Fprintf(&b, "\"%p\" -> \"%p\";\n", g, die)
	}
	if g.Parent() != nil {
		fmt.Fprintf(&b, "\"%p\" -> \"%p\" [dir=back style=dashed color=red];\n", g.Parent(), g)
	}
	return b.String()
}

// Len returns the number of elements in a Group.
func (g *Group) Len() int {
	return len(g.Dice)
}

// Less determines the sort order of Rollers in a Group.
func (g *Group) Less(i, j int) bool {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// if i's face value is less than j's, sort j after
	iv, _ := g.Dice[i].Value(ctx)
	jv, _ := g.Dice[j].Value(ctx)
	return iv < jv
}

// Swap swaps the positions of two Rollers in a Group. This method is not thread
// safe.
func (g *Group) Swap(i, j int) {
	g.Dice[i], g.Dice[j] = g.Dice[j], g.Dice[i]
}

// NewGroup creates a group of count dice of the given type and size, applying
// copies of dieModifiers to each die and groupModifiers to the group. A count
// of zero returns an empty group, and a negative count or size is an error.
func NewGroup(count, size int, typ DieType, dieModifiers, groupModifiers ModifierList) (*Group, error) {
	if count < 0 || size < 0 {
		return nil, ErrImpossibleDie
	}
	g := &Group{
		Modifiers: groupModifiers,
	}
	if count == 0 {
		return g, nil
	}
	g.Dice = make([]Roller, count)
	for i := range g.Dice {
		die, err := NewDie(typ, size, slices.Clone(dieModifiers))
		if err != nil {
			return nil, err
		}
		die.SetParent(g)
		g.Dice[i] = die
	}
	return g, nil
}

// All is a helper function that returns true if all Rollers of a slice match a
// predicate. All will return false on the first failure.
func All(vs []Roller, f func(Roller) bool) bool {
	for _, v := range vs {
		if !f(v) {
			return false
		}
	}
	return true
}

// Filter is a helper function that returns a slice of Rollers that match a
// predicate out of an input slice.
func Filter(vs []Roller, f func(Roller) bool) []Roller {
	var rolls = []Roller{}
	for _, v := range vs {
		if f(v) {
			rolls = append(rolls, v)
		}
	}
	return rolls
}
