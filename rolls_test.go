package dice

import (
	"context"
	"errors"
	"testing"

	"github.com/travis-g/dice/ast"
)

// Ensure diceRoller implements the interface the ast package consumes.
var _ ast.Roller = (*diceRoller)(nil)

// rollTestContext returns a context with a fresh roll counter and a maximum of
// maxRolls rolls.
func rollTestContext(t *testing.T, maxRolls uint64) context.Context {
	t.Helper()
	return context.WithValue(
		NewContextFromContext(context.Background()),
		CtxKeyMaxRolls,
		maxRolls,
	)
}

// rollNotation parses notation, creates a group, and fully rolls it, returning
// the final roll count and any error encountered along the way.
func rollNotation(t *testing.T, ctx context.Context, notation string) (uint64, error) {
	t.Helper()
	_, err := RollNotation(ctx, notation)
	count, countErr := CtxTotalRolls(ctx)
	if countErr != nil {
		return 0, countErr
	}
	return *count, err
}

func TestRollCount(t *testing.T) {
	tests := []struct {
		name     string
		notation string
		maxRolls uint64
		want     uint64
		wantErr  error
	}{
		{"single die", "d6", 100, 1, nil},
		{"multiple dice", "4d6", 100, 4, nil},
		{"fudge dice", "3dF", 100, 3, nil},
		{"drop lowest", "4d6dl2", 100, 4, nil},
		{"keep highest", "4d6kh2", 100, 4, nil},
		{"sort", "4d6s", 100, 4, nil},
		{"count equal to budget", "2d6", 2, 2, nil},
		{"zero dice", "0d6", 100, 0, nil},
		{"count over budget", "101d6", 100, 0, ErrMaxRolls},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := rollNotation(t, rollTestContext(t, tt.maxRolls), tt.notation)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("rollNotation(%q) error = %v, want %v", tt.notation, err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("rollNotation(%q) = %v rolls, want %v", tt.notation, got, tt.want)
			}
		})
	}
}

func TestRollCountModifiers(t *testing.T) {
	tests := []struct {
		name     string
		notation string
		maxRolls uint64
		want     uint64
		wantErr  error
	}{
		{"impossible reroll", "1d1r1", 5, 5, ErrMaxRolls},
		{"reroll once", "1d1ro1", 10, 2, nil},
		{"infinite explosion", "1d1!", 5, 5, ErrMaxRolls},
		{"explosion on target", "1d1!1", 5, 5, ErrMaxRolls},
		{"no matching explosion", "1d1!2", 5, 1, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := rollNotation(t, rollTestContext(t, tt.maxRolls), tt.notation)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("rollNotation(%q) error = %v, want %v", tt.notation, err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("rollNotation(%q) = %v rolls, want %v", tt.notation, got, tt.want)
			}
		})
	}
}

func TestRollCountAccumulatesAcrossRolls(t *testing.T) {
	ctx := NewContextFromContext(context.Background())

	for i := 0; i < 3; i++ {
		if _, err := rollNotation(t, ctx, "1d6"); err != nil {
			t.Fatalf("rollNotation() error = %v", err)
		}
	}
	count, err := CtxTotalRolls(ctx)
	if err != nil {
		t.Fatalf("CtxTotalRolls() error = %v", err)
	}
	if got := *count; got != 3 {
		t.Errorf("CtxTotalRolls() = %v, want %v", got, uint64(3))
	}
}

func TestNewContextFromContextDoesNotResetCounter(t *testing.T) {
	ctx := NewContextFromContext(context.Background())
	if _, err := rollNotation(t, ctx, "1d6"); err != nil {
		t.Fatalf("rollNotation() error = %v", err)
	}
	// reinitializing must not zero the existing counter
	ctx = NewContextFromContext(ctx)
	count, err := CtxTotalRolls(ctx)
	if err != nil {
		t.Fatalf("CtxTotalRolls() error = %v", err)
	}
	if got := *count; got != 1 {
		t.Errorf("CtxTotalRolls() = %v, want %v", got, uint64(1))
	}
}
