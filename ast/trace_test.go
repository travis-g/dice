package ast

import (
	"fmt"
	"testing"
)

// Ensure EvaluationTrace implements fmt.Stringer.
var _ fmt.Stringer = (*EvaluationTrace)(nil)

func TestEvaluationTrace_String(t *testing.T) {
	tests := []struct {
		name  string
		trace *EvaluationTrace
		want  string
	}{
		{
			name:  "number leaf",
			trace: &EvaluationTrace{Expression: "5"},
			want:  "5",
		},
		{
			name: "binary op",
			trace: &EvaluationTrace{
				Op: "+",
				Children: []*EvaluationTrace{
					{Expression: "2"},
					{Expression: "5"},
				},
			},
			want: "2+5",
		},
		{
			name: "op wrapped by precedence",
			trace: &EvaluationTrace{
				Op: "*",
				Children: []*EvaluationTrace{
					{
						Op: "+",
						Children: []*EvaluationTrace{
							{Expression: "2"},
							{Expression: "5"},
						},
					},
					{Expression: "2"},
				},
			},
			want: "(2+5)*2",
		},
		{
			name: "function",
			trace: &EvaluationTrace{
				Op: "max",
				Children: []*EvaluationTrace{
					{Expression: "1"},
					{Expression: "2"},
				},
			},
			want: "max(1, 2)",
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
