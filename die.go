package dice

import (
	"bytes"
	"context"
	"fmt"
	"sync/atomic"
)

// DieType is the enum of types that a die or dice can be
type DieType string

// Types of dice/dice groups.
const (
	// Concrete dice types: these can be used to instantiate a new rollable.
	TypePolyhedron DieType = ""
	TypeFudge      DieType = "fudge"

	// Meta dice types: these are used to classify rollable groups and unknown
	// dice.
	TypeUnknown DieType = "unknown"
)

func (t DieType) String() string {
	switch t {
	case TypePolyhedron:
		return "polyhedron"
	case TypeFudge:
		return "fudge"
	default:
		return "unknown"
	}
}

// Die represents an internally-typed die. If Result is a non-nil pointer, it
// is considered rolled.
type Die struct {
	// Generic properties
	Type DieType `json:"type,omitempty" mapstructure:"type"`
	Size int     `json:"size" mapstructure:"size"`

	Rerolls int `json:"rerolls,omitempty" mapstructure:"rerolls"`
	*Result `json:"result,omitempty" mapstructure:"result"`

	Modifiers ModifierList `json:"modifiers,omitempty" mapstructure:"modifiers"`

	parent Roller
}

// NewDie creates a new, unrolled die of the given type and size with the
// supplied modifiers. A negative size is an error, a fudge die with a size of
// zero defaults to a size of one, and unknown die types are rejected.
func NewDie(typ DieType, size int, modifiers ModifierList) (*Die, error) {
	switch typ {
	case TypePolyhedron, TypeFudge:
	default:
		return nil, fmt.Errorf("unsupported die type %q", typ)
	}

	if size < 0 {
		return nil, ErrImpossibleDie
	}

	if typ == TypeFudge && size == 0 {
		size = 1
	}

	return &Die{
		Type:      typ,
		Size:      size,
		Modifiers: modifiers,
	}, nil
}

// Roll rolls a die based on the die's size and type and calculates a value.
func (d *Die) Roll(ctx context.Context) error {
	if d == nil {
		return ErrNilDie
	}

	// Check if rolled too many times already
	ctxMaxRolls, _ := CtxMaxRolls(ctx)
	count, _ := CtxTotalRolls(ctx)
	if *count >= ctxMaxRolls {
		return ErrMaxRolls
	}

	// bump context roll count
	atomic.AddUint64(count, 1)

	if d.Size == 0 {
		d.Result = NewResult(0)
		return nil
	}

	switch d.Type {
	case TypeFudge:
		d.Result = NewResult(float64(Source.Intn(int(d.Size*2+1)) - int(d.Size)))
		if d.Result.Value == -float64(d.Size) {
			d.CritFailure = true
		}
	default:
		d.Result = NewResult(float64(1 + Source.Intn(int(d.Size))))
		if d.Result.Value == 1 {
			d.CritFailure = true
		}
	}
	// default critical success on max roll; override via modifiers
	if d.Result.Value == float64(d.Size) {
		d.CritSuccess = true
	}

	return nil
}

// FullRoll rolls the Die. The die will be reset if it had been rolled
// previously.
func (d *Die) FullRoll(ctx context.Context) error {
	if d == nil {
		return ErrNilDie
	}

	// ensure the context has a roll counter and maximum rolls, if not present
	ctx = NewContextFromContext(ctx)

	// Check if rolled too many times already
	ctxMaxRolls, _ := CtxMaxRolls(ctx)
	if count, _ := CtxTotalRolls(ctx); *count >= ctxMaxRolls {
		return ErrMaxRolls
	}

	if err := d.Roll(ctx); err != nil {
		return err
	}

	// Apply modifiers
	for i := 0; i < len(d.Modifiers); i++ {
		err := d.Modifiers[i].Apply(ctx, d)
		switch {
		// die rerolled, so restart validation checks with new modifiers
		case err == ErrRerolled:
			i = -1
			// i++ => 0 to restart from first modifier
			break
		case err != nil:
			return err
		}
	}
	return nil
}

// Reroll performs a reroll after resetting a Die.
func (d *Die) Reroll(ctx context.Context) error {
	if d == nil {
		return ErrNilDie
	}
	if d.Result == nil {
		return ErrUnrolled
	}

	d.Result = nil
	d.Rerolls++
	// reroll without reapplying all modifiers
	return d.Roll(ctx)
}

// String returns an expression-like representation of a rolled die or its type,
// if it has not been rolled.
func (d *Die) String() string {
	if d == nil {
		return ""
	}
	if d.Result != nil {
		total, _ := d.Total(context.Background())
		return fmt.Sprintf("%.0f", total)
	}
	switch d.Type {
	case TypePolyhedron:
		return fmt.Sprintf("d%d%s", d.Size, d.Modifiers)
	case TypeFudge:
		if d.Size == 1 {
			return fmt.Sprintf("dF%s", d.Modifiers)
		}
		return fmt.Sprintf("f%d%s", d.Size, d.Modifiers)
	default:
		return d.Type.String()
	}
}

// Total implements the Total method. An ErrUnrolled error will be returned if
// the die has not been rolled.
func (d *Die) Total(ctx context.Context) (float64, error) {
	if d == nil {
		return 0.0, ErrNilDie
	}
	if d.Result == nil {
		return 0.0, ErrUnrolled
	}
	return d.Result.Total(ctx)
}

// Value returns the Result.Value of a Die, regardless of whether the Die was
// dropped.
func (d *Die) Value(ctx context.Context) (float64, error) {
	if d == nil {
		return 0.0, ErrNilDie
	}
	if d.Result == nil {
		return 0.0, ErrUnrolled
	}
	return d.Result.Value, nil
}

// Parent returns the Die's parent, which will be nil if an orphan.
func (d *Die) Parent() Roller {
	return d.parent
}

func (d *Die) SetParent(r Roller) {
	d.parent = r
}

// Add causes a panic as a single Die cannot have a descendent.
func (d *Die) Add(r Roller) {
	panic("impossible action")
}

func (d *Die) ToGraphviz() string {
	if d == nil {
		return ""
	}

	var b bytes.Buffer
	write := fmt.Fprintf
	write(&b, "\"%p\" [label=\"%v\"];\n", d, d.String())
	if d.Parent() != nil {
		fmt.Fprintf(&b, "\"%p\" -> \"%p\" [dir=back style=dotted color=red];\n", d.Parent(), d)
	}
	return b.String()
}
