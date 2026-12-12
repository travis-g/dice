package dice

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"testing"

	"github.com/travis-g/dice/ast"
)

// Ensure Group implements the interfaces it is expected to.
var (
	_ Roller         = (*Group)(nil)
	_ sort.Interface = (*Group)(nil)
	_ fmt.Stringer   = (*Group)(nil)
)

func newInt(i int) *int {
	return &i
}

func newFloat(f float64) *float64 {
	return &f
}

var groupProperties = []struct {
	name  string
	count int
	size  int
	typ   DieType
}{{"3d6", 3, 6, TypePolyhedron}, {"3dF", 3, 0, TypeFudge}}

func BenchmarkGroup(b *testing.B) {
	for _, bench := range groupProperties {
		b.Run(fmt.Sprintf("%s", bench.name), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				NewGroup(bench.count, bench.size, bench.typ, nil, nil)
			}
		})
	}
}

// benchNotations lists the notations shared by the benchmark suites. Most
// represent common tabletop play and cover each modifier branch: drop/keep,
// sort, explode, and reroll. The 100d6 case scales the count.
var benchNotations = []string{
	"1d20",
	"3d6",
	"4d6kh3",
	"8d6",
	"100d6",
	"4d6!",
	"3d6r<2",
	"4d6!s",
}

// seedSource replaces the package RNG with a deterministic one for the
// duration of the benchmark so that runs are reproducible.
func seedSource(tb testing.TB) {
	tb.Helper()
	prev := Source
	Source = rand.New(rand.NewSource(1))
	tb.Cleanup(func() { Source = prev })
}

// BenchmarkRollDiceGroup measures rolling a single parsed dice term. Parsing
// happens once per case, so the benchmark isolates dice construction, rolling,
// and modifier application. A new Group is built per iteration because
// exploding dice extend their group in place.
func BenchmarkRollDiceGroup(b *testing.B) {
	b.ReportAllocs()
	seedSource(b)
	ctx := NewContextFromContext(context.Background())
	for _, notation := range benchNotations {
		root, err := ast.ParseString(notation, false)
		if err != nil {
			b.Fatalf("ParseString(%q) error = %v", notation, err)
		}
		if root.Expr == nil || root.Expr.L == nil || len(root.Expr.R) > 0 {
			b.Fatalf("%q is not a single dice term", notation)
		}
		term := root.Expr.L
		b.Run(notation, func(b *testing.B) {
			b.ReportAllocs()
			var group *Group
			for i := 0; i < b.N; i++ {
				group, err = rollDiceGroup(ctx, term.Dice, term.Modifiers, term.GroupModifier)
				if err != nil {
					b.Fatalf("rollDiceGroup(%q) error = %v", notation, err)
				}
			}
			global = group
		})
	}
}

func TestGroup_Total(t *testing.T) {
	tests := []struct {
		name string
		g    Group
		want float64
	}{
		{
			name: "basic",
			g: Group{Dice: []Roller{
				&Die{Result: &Result{Value: 2.0}},
				&Die{Result: &Result{Value: 3.0}},
				&Die{Result: &Result{Value: 4.0}},
			}},
			want: 9,
		},
		{
			name: "nested",
			g: Group{Dice: []Roller{
				&Die{Result: &Result{Value: 2.0}},
				&Group{Dice: []Roller{
					&Die{Result: &Result{Value: 3.0}},
				}},
				&Die{Result: &Result{Value: 4.0}},
			}},
			want: 9,
		},
		{
			name: "dropped",
			g: Group{Dice: []Roller{
				&Die{Result: &Result{Value: 2.0, Dropped: true}},
				&Die{Result: &Result{Value: 4.0}},
			}},
			want: 4,
		},
		{
			name: "mixed",
			g: Group{Dice: []Roller{
				&Die{Result: &Result{Value: 2.0, Dropped: true}},
				&Die{Result: &Result{Value: 1}},
				&Die{Type: TypeFudge, Result: &Result{Value: -1}},
			}},
			want: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			total, err := tt.g.Total(context.Background())
			if err != nil {
				t.Errorf("Got error on %v: %v", tt, err)
			}
			if got := total; got != tt.want {
				t.Errorf("Group.Total() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGroup_Expression(t *testing.T) {
	tests := []struct {
		name string
		g    Group
		want string
	}{
		{
			name: "basic",
			g: Group{Dice: []Roller{
				&Die{Result: &Result{Value: 2}},
				&Die{Result: &Result{Value: 3}},
				&Die{Result: &Result{Value: 4}},
			}},
			want: "[2, 3, 4]",
		},
		{
			name: "unrolled",
			g: Group{Dice: []Roller{
				&Die{Size: 3},
				&Die{Result: &Result{Value: 3, Dropped: false}},
				&Die{Result: &Result{Value: 4, Dropped: false}},
			}},
			want: "[d3, 3, 4]",
		},
		{
			name: "dropped omitted",
			g: Group{Dice: []Roller{
				&Die{Result: &Result{Value: 2, Dropped: true}},
				&Die{Result: &Result{Value: 4}},
			}},
			want: "[4]",
		},
		{
			name: "empty",
			g:    Group{},
			want: "[]",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.g.Expression(); got != tt.want {
				t.Errorf("Group.Expression() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGroup_String(t *testing.T) {
	tests := []struct {
		name string
		g    Group
		want string
	}{
		{
			name: "basic",
			g: Group{Dice: []Roller{
				&Die{Result: &Result{Value: 2}},
				&Die{Result: &Result{Value: 3}},
				&Die{Result: &Result{Value: 4}},
			}},
			want: "[2, 3, 4] => 9",
		},
		{
			name: "dropped omitted",
			g: Group{Dice: []Roller{
				&Die{Result: &Result{Value: 2, Dropped: true}},
				&Die{Result: &Result{Value: 4}},
			}},
			want: "[4] => 4",
		},
		{
			name: "empty",
			g:    Group{},
			want: "[] => 0",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.g.String(); got != tt.want {
				t.Errorf("Group.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewGroup(t *testing.T) {
	tests := []struct {
		name    string
		count   int
		size    int
		typ     DieType
		wantErr bool
		wantIs  error
	}{
		{name: "negative size", count: 4, size: -1, typ: TypePolyhedron, wantErr: true, wantIs: ErrImpossibleDie},
		{name: "zero count negative size", count: 0, size: -1, typ: TypePolyhedron, wantErr: true, wantIs: ErrImpossibleDie},
		{name: "negative count", count: -1, size: 6, typ: TypePolyhedron, wantErr: true, wantIs: ErrImpossibleDie},
		{name: "unsupported type", count: 1, size: 6, typ: TypeUnknown, wantErr: true},
		{name: "zero count", count: 0, size: 0, typ: TypePolyhedron},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewGroup(tt.count, tt.size, tt.typ, nil, nil)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewGroup() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantIs != nil && !errors.Is(err, tt.wantIs) {
				t.Errorf("NewGroup() error = %v, wantIs %v", err, tt.wantIs)
			}
		})
	}
}

func TestNewGroup_CopiesModifiers(t *testing.T) {
	g, err := NewGroup(2, 6, TypePolyhedron, ModifierList{&DropKeepModifier{}}, nil)
	if err != nil {
		t.Fatalf("NewGroup() error = %v", err)
	}
	first := g.Dice[0].(*Die)
	second := g.Dice[1].(*Die)
	if &first.Modifiers[0] == &second.Modifiers[0] {
		t.Error("dice in a group share a modifier backing array")
	}
}

func TestGroup_FullRoll(t *testing.T) {
	tests := []struct {
		name      string
		d         *Group
		wantTotal *float64
		wantErr   bool
	}{
		{
			name:      "zero-sided",
			d:         Must(NewGroup(4, 0, TypePolyhedron, nil, nil)),
			wantTotal: ptr(0.0),
			wantErr:   false,
		},
		{
			name:      "one-sided",
			d:         Must(NewGroup(4, 1, TypePolyhedron, nil, nil)),
			wantTotal: ptr(4.0),
			wantErr:   false,
		},
		{
			name:      "basic",
			d:         Must(NewGroup(4, 6, TypePolyhedron, nil, nil)),
			wantTotal: nil,
			wantErr:   false,
		},
		{
			name:      "set dice",
			d:         Must(NewGroup(2, 1, TypePolyhedron, nil, nil)),
			wantTotal: ptr(2.0),
			wantErr:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.d.FullRoll(context.Background()); (err != nil) != tt.wantErr {
				t.Errorf("Group.FullRoll() error = %v, wantErr %v", err, tt.wantErr)
			}
			t.Logf("rolls = %v", tt.d.Dice)
			total, _ := tt.d.Total(context.Background())
			if tt.wantTotal != nil && total != *tt.wantTotal {
				t.Errorf("Group.FullRoll() total = %v, wantTotal %v", total, *tt.wantTotal)
			}
		})
	}
}

func TestGroup_FullRollAppliesModifiers(t *testing.T) {
	g := Must(NewGroup(2, 1, TypePolyhedron, nil, ModifierList{
		&DropKeepModifier{Method: DropKeepMethodDropLowest, Num: 1},
	}))
	if err := g.FullRoll(context.Background()); err != nil {
		t.Fatalf("Group.FullRoll() error = %v", err)
	}
	if total, _ := g.Total(context.Background()); total != 1 {
		t.Errorf("Group.FullRoll() total = %v, want 1", total)
	}
}
