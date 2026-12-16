package dice

import (
	"context"
	"math/rand/v2"
	"testing"
)

// ensure Die implements Roller
var _ Roller = (*Die)(nil)

func TestDie_Roll(t *testing.T) {
	type args struct {
		ctx context.Context
	}
	tests := []struct {
		name    string
		d       *Die
		args    args
		wantErr bool
	}{
		{
			name: "0-sided",
			d: MustNewDie(&RollerProperties{
				Type:  TypePolyhedron,
				Size:  0,
				Count: 1,
			}).(*Die),
			args: args{context.TODO()},
		},
		{
			name: "1-sided",
			d: MustNewDie(&RollerProperties{
				Type:  TypePolyhedron,
				Size:  1,
				Count: 1,
			}).(*Die),
			args: args{context.TODO()},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.d.Roll(tt.args.ctx, rand.New(rand.NewPCG(1, 2))); (err != nil) != tt.wantErr {
				t.Errorf("Die.Roll() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDieRollUsesProvidedRand(t *testing.T) {
	const seed1, seed2 = 11, 12
	ctx := NewContextFromContext(context.Background())

	first := MustNewDie(&RollerProperties{Type: TypePolyhedron, Size: 20}).(*Die)
	if err := first.Roll(ctx, rand.New(rand.NewPCG(seed1, seed2))); err != nil {
		t.Fatalf("first Die.Roll() error = %v", err)
	}

	second := MustNewDie(&RollerProperties{Type: TypePolyhedron, Size: 20}).(*Die)
	if err := second.Roll(ctx, rand.New(rand.NewPCG(seed1, seed2))); err != nil {
		t.Fatalf("second Die.Roll() error = %v", err)
	}

	if first.Result.Value != second.Result.Value {
		t.Errorf("same seeds gave %v and %v", first.Result.Value, second.Result.Value)
	}
	want := float64(1 + rand.New(rand.NewPCG(seed1, seed2)).IntN(20))
	if first.Result.Value != want {
		t.Errorf("Die.Roll() = %v, want %v", first.Result.Value, want)
	}

	if err := first.Roll(ctx, nil); err != ErrNilRNG {
		t.Errorf("Die.Roll() with nil RNG error = %v, want %v", err, ErrNilRNG)
	}
}
