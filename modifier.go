package dice

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/pkg/errors"
)

// A Modifier is a dice modifier that can apply to a set or a single die.
type Modifier interface {
	// Apply executes a modifier against a Die.
	Apply(context.Context, Roller) error
	fmt.Stringer
}

// ModifierList is a slice of modifiers that implements Stringer.
type ModifierList []Modifier

func (m ModifierList) String() string {
	var b strings.Builder
	for _, mod := range m {
		b.WriteString(mod.String())
	}
	return b.String()
}

// Modifier type discriminators included in JSON encodings of modifiers.
const (
	ModifierTypeReroll          = "reroll"
	ModifierTypeExplode         = "explode"
	ModifierTypeDropKeep        = "dropkeep"
	ModifierTypeSort            = "sort"
	ModifierTypeCriticalSuccess = "critical_success"
	ModifierTypeCriticalFailure = "critical_failure"
)

// UnmarshalJSON decodes a JSON list of modifiers, using each element's type
// property to determine the concrete modifier type.
func (m *ModifierList) UnmarshalJSON(data []byte) error {
	var raws []json.RawMessage
	if err := json.Unmarshal(data, &raws); err != nil {
		return errors.Wrap(err, "error unmarshaling json to ModifierList")
	}

	mods := make(ModifierList, len(raws))
	for i, raw := range raws {
		var disc struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(raw, &disc); err != nil {
			return errors.Wrap(err, "error unmarshaling modifier type")
		}

		var mod Modifier
		switch disc.Type {
		case ModifierTypeReroll:
			mod = new(RerollModifier)
		case ModifierTypeExplode:
			mod = new(ExplodeModifier)
		case ModifierTypeDropKeep:
			mod = new(DropKeepModifier)
		case ModifierTypeSort:
			mod = new(SortModifier)
		case ModifierTypeCriticalSuccess:
			mod = new(CriticalSuccessModifier)
		case ModifierTypeCriticalFailure:
			mod = new(CriticalFailureModifier)
		default:
			return fmt.Errorf("unknown modifier type %q", disc.Type)
		}
		if err := json.Unmarshal(raw, mod); err != nil {
			return errors.Wrapf(err, "error unmarshaling %s modifier", disc.Type)
		}
		mods[i] = mod
	}

	*m = mods
	return nil
}

// CompareOp is an comparison operator usable in modifiers.
type CompareOp int

// Comparison operators.
const (
	EMPTY CompareOp = iota

	compareOpStart
	EQL // =
	LSS // <
	GTR // >
	LEQ // <=
	GEQ // >=
	compareOpEnd
)

var compares = [...]string{
	EMPTY: "",

	EQL: "=",
	LSS: "<",
	GTR: ">",
	LEQ: "<=",
	GEQ: ">=",
}
var compareStringMap map[string]CompareOp

// Initialize the compareStringMap for LookupCompareOp
func init() {
	compareStringMap = make(map[string]CompareOp)
	for i := compareOpStart + 1; i < compareOpEnd; i++ {
		compareStringMap[compares[i]] = i
	}
}

// LookupCompareOp returns the CompareOp that is represented by a given string.
func LookupCompareOp(s string) CompareOp {
	return compareStringMap[s]
}

func (c CompareOp) String() string {
	s := ""
	if 0 <= c && c < CompareOp(len(compares)) {
		s = compares[c]
	}
	return s
}

// MarshalJSON ensures the CompareOp is encoded as its string representation.
func (c *CompareOp) MarshalJSON() ([]byte, error) {
	return json.Marshal(c.String())
}

// UnmarshalJSON enables JSON encoded string versions of CompareOps to be
// converted to their appropriate counterparts.
func (c *CompareOp) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return errors.Wrap(err, "error unmarshaling json to CompareOp")
	}
	*c = LookupCompareOp(str)
	return nil
}

// CompareTarget is the base comparison
type CompareTarget struct {
	Compare CompareOp `json:"compare,omitempty"`
	Target  int       `json:"target"`
}

// RerollModifier is a modifier that rerolls a Die if a comparison against the
// compare target is true.
type RerollModifier struct {
	*CompareTarget
	Once bool `json:"once,omitempty"`
}

// MarshalJSON marshals the modifier into JSON and includes an internal type
// property.
func (m *RerollModifier) MarshalJSON() ([]byte, error) {
	type alias RerollModifier
	return json.Marshal(&struct {
		Type string `json:"type"`
		*alias
	}{
		Type:  ModifierTypeReroll,
		alias: (*alias)(m),
	})
}

func (m *RerollModifier) String() string {
	var b strings.Builder
	write := b.WriteString
	write("r")
	// inferred equals if not specified
	if m.Compare != EQL {
		write(m.Compare.String())
	}
	write(strconv.Itoa(m.Target))
	return b.String()
}

// Apply executes a RerollModifier against a Roller. The modifier may be
// slightly modified the first time it is applied to ensure property
// consistency.
//
// The full roll needs to be recalculated in the event that one result may be
// acceptable for one reroll criteria, but not for one that was already
// evaluated. An ErrRerolled error will be returned if the die was rerolled in
// case other modifiers on the die need to be reapplied. Impossible rerolls are
// bounded by the context's maximum number of rolls ([CtxKeyMaxRolls]) and
// return [ErrMaxRolls] when the budget is exhausted.
func (m *RerollModifier) Apply(ctx context.Context, r Roller) error {
	if m == nil {
		return errors.New("nil modifier")
	}
	if m.Compare == EMPTY {
		m.Compare = EQL
	}
	ok, err := m.Valid(ctx, r)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	// if once, do only once
	if m.Once {
		return r.Reroll(ctx)
	}
	// reroll until valid
	return rerollApply(ctx, m, r)
}

// rerollApply rerolls a die until the modifier's comparison is satisfied. The
// error returned must be an ErrRerolled to indicate the die was changed via
// rerolling. ErrRerolled may need to bubble up to the rollable's core rolling
// functions to indicate other modifiers must be reapplied.
//
// An iterative loop is used instead of recursion to prevent a stack overflow
// when a reroll can never settle, such as "3d6r<6". Each reroll is a Roll and
// counts toward the context's maximum number of rolls, so the loop terminates
// with ErrMaxRolls when the roll budget is exhausted.
func rerollApply(ctx context.Context, m *RerollModifier, r Roller) error {
	if m == nil {
		return errors.New("nil modifier")
	}
	for {
		if err := r.Reroll(ctx); err != nil {
			return err
		}
		ok, err := m.Valid(ctx, r)
		if err != nil {
			return err
		}
		// Now that die has settled, return rerolled error
		if ok {
			return ErrRerolled
		}
	}
}

// Valid checks if the supplied die is valid against the modifier. If not valid
// the reroll modifier should be applied, unless there is an error.
func (m *RerollModifier) Valid(ctx context.Context, r Roller) (bool, error) {
	if m == nil {
		return false, errors.New("nil modifier")
	}
	var (
		result float64
		err    error
	)
	if m.Compare == EMPTY {
		m.Compare = EQL
	}
	if result, err = r.Total(ctx); err != nil {
		// return invalid if error
		return false, err
	}
	switch m.Compare {
	// until the comparison operation succeeds and the reroll passes, keep
	// rerolling.
	case EQL:
		return result != float64(m.Target), nil
	case LSS, LEQ:
		return !(result <= float64(m.Target)), nil
	case GTR, GEQ:
		return !(result >= float64(m.Target)), nil
	default:
		err = &ErrNotImplemented{
			fmt.Sprintf("uncaught case for reroll compare: %s", m.Compare),
		}
		return false, err
	}
}

// A DropKeepMethod is a method to use when evaluating a drop/keep modifier
// against a dice group.
type DropKeepMethod string

// Drop/keep methods.
const (
	DropKeepMethodUnknown     DropKeepMethod = ""
	DropKeepMethodDrop        DropKeepMethod = "d"
	DropKeepMethodDropLowest  DropKeepMethod = "dl"
	DropKeepMethodDropHighest DropKeepMethod = "dh"
	DropKeepMethodKeep        DropKeepMethod = "k"
	DropKeepMethodKeepLowest  DropKeepMethod = "kl"
	DropKeepMethodKeepHighest DropKeepMethod = "kh"
)

// A DropKeepModifier is a modifier to drop the highest or lowest Num dice
// within a group by marking them as Dropped. The Method used to apply the
// modifier defines if the dice are dropped or kept (meaning the Num highest
// dice are not dropped).
type DropKeepModifier struct {
	Method DropKeepMethod `json:"op,omitempty"`
	Num    int            `json:"num"`
}

// MarshalJSON marshals the modifier into JSON and includes an internal type
// property.
func (d *DropKeepModifier) MarshalJSON() ([]byte, error) {
	type alias DropKeepModifier
	return json.Marshal(&struct {
		Type string `json:"type"`
		*alias
	}{
		Type:  ModifierTypeDropKeep,
		alias: (*alias)(d),
	})
}

func (d *DropKeepModifier) String() string {
	return string(d.Method)
}

// Apply executes a DropKeepModifier against a Roller. If the Roller is not a
// Group an error is returned.
func (d *DropKeepModifier) Apply(ctx context.Context, r Roller) error {
	group, ok := r.(*RollerGroup)
	if !ok {
		return errors.New("target for modifier not a dice group")
	}

	// create a duplicate of the slice to sort
	dice := group.Copy()

	// TODO: do these dice need to be sorted by their result value/should
	// already-dropped dice be filtered and excluded?
	sort.Slice(dice, func(i, j int) bool {
		ti, _ := (dice[i]).Total(ctx)
		tj, _ := (dice[j]).Total(ctx)
		return ti < tj
	})

	switch d.Method {
	case DropKeepMethodDrop, DropKeepMethodDropLowest:
		// drop lowest Num
		for i := 0; i < d.Num && i < len(dice); i++ {
			dice[i].Drop(ctx, true)
		}
	case DropKeepMethodKeep, DropKeepMethodKeepHighest:
		// drop all but highest Num
		for i := 0; i < len(dice)-d.Num && i < len(dice); i++ {
			dice[i].Drop(ctx, true)
		}
	case DropKeepMethodDropHighest:
		for i := len(dice) - d.Num; i < len(dice); i++ {
			dice[i].Drop(ctx, true)
		}
	case DropKeepMethodKeepLowest:
		for i := d.Num; i < len(dice); i++ {
			dice[i].Drop(ctx, true)
		}
	default:
		return &ErrNotImplemented{"unknown drop/keep method"}
	}
	return nil
}

// A CriticalSuccessModifier shifts or sets the compare point/range used to
// classify a die's result as a critical success.
type CriticalSuccessModifier struct {
	*CompareTarget
}

// MarshalJSON marshals the modifier into JSON and includes an internal type
// property.
func (m *CriticalSuccessModifier) MarshalJSON() ([]byte, error) {
	type alias CriticalSuccessModifier
	return json.Marshal(&struct {
		Type string `json:"type"`
		*alias
	}{
		Type:  ModifierTypeCriticalSuccess,
		alias: (*alias)(m),
	})
}

func (m *CriticalSuccessModifier) String() string {
	var b strings.Builder
	write := b.WriteString
	write("cs")
	// inferred equals if not specified
	if m.Compare != EQL {
		write(m.Compare.String())
	}
	write(strconv.Itoa(m.Target))
	return b.String()
}

// Apply applies a critical success modifier to a Roller. Currently a no-op.
func (m *CriticalSuccessModifier) Apply(ctx context.Context, r Roller) error {
	if m == nil {
		return errors.New("nil modifier")
	}
	return nil
}

// A CriticalFailureModifier shifts or sets the compare point/range used to
// classify a die's result as a critical failure.
type CriticalFailureModifier struct {
	*CompareTarget
}

// MarshalJSON marshals the modifier into JSON and includes an internal type
// property.
func (m *CriticalFailureModifier) MarshalJSON() ([]byte, error) {
	type alias CriticalFailureModifier
	return json.Marshal(&struct {
		Type string `json:"type"`
		*alias
	}{
		Type:  ModifierTypeCriticalFailure,
		alias: (*alias)(m),
	})
}

func (m *CriticalFailureModifier) String() string {
	var b strings.Builder
	write := b.WriteString
	write("cf")
	// inferred equals if not specified
	if m.Compare != EQL {
		write(m.Compare.String())
	}
	write(strconv.Itoa(m.Target))
	return b.String()
}

// Apply applies a critical failure modifier to a Roller. Currently a no-op.
func (m *CriticalFailureModifier) Apply(ctx context.Context, r Roller) error {
	if m == nil {
		return errors.New("nil modifier")
	}
	return nil
}

// SortDirection is a possible direction for sorting dice.
type SortDirection uint8

// Sort directions for sorting modifiers.
const (
	SortDirectionAscending SortDirection = iota
	SortDirectionDescending
)

// SortModifier is a modifier that will sort the Roller group.
type SortModifier struct {
	Direction SortDirection `json:"direction"`
}

// MarshalJSON marshals the modifier into JSON and includes an internal type
// property.
func (s *SortModifier) MarshalJSON() ([]byte, error) {
	type alias SortModifier
	return json.Marshal(&struct {
		Type string `json:"type"`
		*alias
	}{
		Type:  ModifierTypeSort,
		alias: (*alias)(s),
	})
}

func (s *SortModifier) String() string {
	if s.Direction == SortDirectionDescending {
		return "sd"
	}
	return "s"
}

// Apply applies a sort to a Roller.
func (s *SortModifier) Apply(ctx context.Context, r Roller) error {
	group, ok := r.(*RollerGroup)
	if !ok {
		return errors.New("target for modifier not a dice group")
	}

	switch s.Direction {
	case SortDirectionAscending:
		sort.Sort(group.Group)
	case SortDirectionDescending:
		sort.Sort(sort.Reverse(group.Group))
	}
	return nil
}

type ExplodeModifier struct {
	*CompareTarget
	Once bool `json:"once,omitempty"`
}

// MarshalJSON marshals the modifier into JSON and includes an internal type
// property.
func (m *ExplodeModifier) MarshalJSON() ([]byte, error) {
	type alias ExplodeModifier
	return json.Marshal(&struct {
		Type string `json:"type"`
		*alias
	}{
		Type:  ModifierTypeExplode,
		alias: (*alias)(m),
	})
}

func (m *ExplodeModifier) String() string {
	var b strings.Builder
	write := b.WriteString
	write("!")
	if m.Once {
		write("o")
	}
	// inferred equals if not specified
	if m.Compare != EQL {
		write(m.Compare.String())
	}
	if m.Target > 0 {
		write(strconv.Itoa(m.Target))
	}
	return b.String()
}

func (m *ExplodeModifier) Apply(ctx context.Context, r Roller) error {
	die, ok := r.(*Die)
	if !ok {
		return errors.New("roller not a die")
	}

	parent := die.Parent()
	group, ok := parent.(*Group)
	if !ok {
		// dice created through NewRollerGroup have their RollerGroup as a
		// parent, so use its embedded Group
		rg, ok := parent.(*RollerGroup)
		if !ok {
			return errors.New("parent is not a Group")
		}
		group = &rg.Group
	}
	if group == nil {
		return errors.New("parent is nil")
	}
	if ok, err := m.Valid(ctx, r); err == nil && ok {
		group.Add(&Die{
			Type:      die.Type,
			Size:      die.Size,
			Modifiers: die.Modifiers, // FIXME: these need to be a copy
			parent:    group,
		})
	}

	return nil
}

// Valid checks if the supplied die should explode. A die explodes when its
// rolled value satisfies the modifier's comparison.
func (m *ExplodeModifier) Valid(ctx context.Context, r Roller) (bool, error) {
	if m == nil {
		return false, errors.New("nil modifier")
	}
	var (
		result float64
		err    error
	)

	result, err = r.Value(ctx)
	if err != nil {
		return false, err
	}

	// if no comparison is specified, default to equals
	if m.Compare == EMPTY {
		m.Compare = EQL
		// default to the die's maximum value
		if m.Target == 0 {
			if die, ok := r.(*Die); ok {
				m.Target = die.Size
			}
		}
	}

	// the die explodes when its result satisfies the comparison
	switch m.Compare {
	case EQL:
		return result == float64(m.Target), nil
	case LSS:
		return result < float64(m.Target), nil
	case LEQ:
		return result <= float64(m.Target), nil
	case GTR:
		return result > float64(m.Target), nil
	case GEQ:
		return result >= float64(m.Target), nil
	default:
		err = &ErrNotImplemented{
			fmt.Sprintf("uncaught case for exploding compare: %s", m.Compare),
		}
		return false, err
	}
}
