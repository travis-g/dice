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
		{"ast", "ast"},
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
			if cmd, ok := findCommand(tt.name); ok {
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
		cmd     string // command name; defaults to eval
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
			name: "parameters",
			args: []string{"--param", "foo=1", "--param", "bar=2+1", "1d6"},
			want: options{params: keyValueFlag{"foo": "1", "bar": "2+1"}, args: []string{"1d6"}},
		},
		{
			name: "parameter shorthand",
			args: []string{"-p", "foo=1", "1d6"},
			want: options{params: keyValueFlag{"foo": "1"}, args: []string{"1d6"}},
		},
		{
			name: "parameter empty value",
			args: []string{"--param", "foo="},
			want: options{params: keyValueFlag{"foo": ""}, args: []string{}},
		},
		{
			name:    "parameter without separator",
			args:    []string{"--param", "foo"},
			wantErr: true,
		},
		{
			name:    "parameter empty key",
			args:    []string{"--param", "=1"},
			wantErr: true,
		},
		{
			name: "trace flag",
			cmd:  "ast",
			args: []string{"--trace", "1d20"},
			want: options{trace: true, args: []string{"1d20"}},
		},
		{
			name: "diagram flag",
			cmd:  "ast",
			args: []string{"--diagram"},
			want: options{diagram: true, args: []string{}},
		},
		{
			name:    "trace flag outside ast",
			args:    []string{"--trace", "1d20"},
			wantErr: true,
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
			name := tt.cmd
			if name == "" {
				name = "eval"
			}
			_, _, _ = capture(t, func() error {
				got, err = parseOptions(command{name: name}, tt.args)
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
