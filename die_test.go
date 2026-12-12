package dice

import (
	"context"
	"fmt"
	"testing"
)

// Ensure Die and DieType implement the interfaces they are expected to.
var (
	_ Roller       = (*Die)(nil)
	_ fmt.Stringer = (*Die)(nil)
	_ fmt.Stringer = DieType("")
)

func TestDie_Roll(t *testing.T) {
	tests := []struct {
		name    string
		d       *Die
		result  *int
		wantErr bool
	}{
		{
			name:    "0-sided",
			d:       Must(NewDie(TypePolyhedron, 0, nil)),
			result:  ptr(0),
			wantErr: false,
		},
		{
			name:    "1-sided",
			d:       Must(NewDie(TypePolyhedron, 1, nil)),
			result:  ptr(1),
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.d.Roll(context.TODO()); (err != nil) != tt.wantErr {
				t.Fatalf("Die.Roll() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.result == nil {
				return
			}
			total, err := tt.d.Total(context.TODO())
			if err != nil {
				t.Fatalf("Die.Total() error = %v", err)
			}
			if want := float64(*tt.result); total != want {
				t.Errorf("Die.Roll() total = %v, want %v", total, want)
			}
		})
	}
}
