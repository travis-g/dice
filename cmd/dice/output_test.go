package main

import (
	"testing"
)

// sampleResult is a stand-in for a command result with JSON tags.
type sampleResult struct {
	Original string  `json:"original"`
	Result   float64 `json:"result"`
}

func TestOutput(t *testing.T) {
	value := map[string]interface{}{
		"original": "1d20",
		"result":   float64(7),
	}

	tests := []struct {
		name    string
		field   string
		format  string
		input   any
		want    string
		wantErr bool
	}{
		{"whole value", "", "", value, "map[original:1d20 result:7]", false},
		{"whole value json", "", "json", value, `{"original":"1d20","result":7}`, false},
		{"field", "result", "", value, "7", false},
		{"field json", "result", "json", value, "7", false},
		{"field table", "result", "table", value, "7", false},
		{"field yaml", "original", "yaml", value, "1d20", false},
		{"struct field", "result", "", sampleResult{Original: "1d20", Result: 7}, "7", false},
		{"missing field", "missing", "", value, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := output(options{format: tt.format, field: tt.field}, tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("output() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("output() = %q, want %q", got, tt.want)
			}
		})
	}
}
