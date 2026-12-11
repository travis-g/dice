package main

import (
	"reflect"
	"testing"
)

func TestFindCommand(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"eval", "eval"},
		{"e", "eval"},
		{"repl", "repl"},
		{"roll", "roll"},
		{"r", "roll"},
		{"unknown", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ""
			if cmd := findCommand(tt.name); cmd != nil {
				got = cmd.name
			}
			if got != tt.want {
				t.Errorf("findCommand(%q) = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

func TestParseOptions(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    options
		wantErr bool
	}{
		{
			name: "flags before arguments",
			args: []string{"--format", "json", "1d6"},
			want: options{format: "json", args: []string{"1d6"}},
		},
		{
			name: "flags after arguments are positional",
			args: []string{"1d6", "--format", "json"},
			want: options{args: []string{"1d6", "--format", "json"}},
		},
		{
			name: "double dash ends flags",
			args: []string{"--", "--format"},
			want: options{args: []string{"--format"}},
		},
		{
			name:    "unknown flag",
			args:    []string{"--nope"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got options
			var err error
			_, _ = captureStdout(t, func() error {
				got, err = parseOptions(command{name: "eval"}, tt.args)
				return nil
			})
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseOptions() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseOptions() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
