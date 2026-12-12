package ast

import (
	"testing"
)

// newTraceGroup returns a rolled group of dice with the supplied face values.
func newTraceGroup(values ...float64) RolledDice {
	faces := make([]float64, len(values))
	for i, v := range values {
		faces[i] = v
	}
	return &fakeRolledDice{faces: faces}
}

func TestEvaluationTrace_String(t *testing.T) {
	tests := []struct {
		name  string
		trace *EvaluationTrace
		want  string
	}{
		{
			name:  "dice leaf",
			trace: &EvaluationTrace{Dice: newTraceGroup(2, 3, 4)},
			want:  "[2, 3, 4]",
		},
		{
			name: "dice in binary op",
			trace: &EvaluationTrace{
				Op: "+",
				Children: []*EvaluationTrace{
					{Dice: newTraceGroup(2, 3, 4)},
					{Expression: "5"},
				},
			},
			want: "[2, 3, 4]+5",
		},
		{
			name: "dice wrapped by precedence",
			trace: &EvaluationTrace{
				Op: "*",
				Children: []*EvaluationTrace{
					{
						Op: "+",
						Children: []*EvaluationTrace{
							{Dice: newTraceGroup(2, 3)},
							{Expression: "5"},
						},
					},
					{Expression: "2"},
				},
			},
			want: "([2, 3]+5)*2",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.trace.String(); got != tt.want {
				t.Errorf("EvaluationTrace.String() = %v, want %v", got, tt.want)
			}
		})
	}
}
