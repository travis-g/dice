package main

import (
	"reflect"
	"testing"
)

func TestReplCompleterDo(t *testing.T) {
	tests := []struct {
		name string
		prev []string
		line string
		want [][]rune
	}{
		{"single candidate", []string{"1d6", "2d6"}, "1d", [][]rune{[]rune("6")}},
		{"multiple candidates", []string{"1d6", "1d20"}, "1d", [][]rune{[]rune("6"), []rune("20")}},
		{"no match", []string{"1d6"}, "3d", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &replCompleter{prev: tt.prev}
			got, gotOff := c.Do([]rune(tt.line), len(tt.line))
			if !reflect.DeepEqual(got, tt.want) || gotOff != len(tt.line) {
				t.Errorf("Do(%q) = %q, %d, want %q, %d", tt.line, got, gotOff, tt.want, len(tt.line))
			}
		})
	}
}
