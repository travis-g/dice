package main

import (
	"context"
	"io"
	"os"
	"reflect"
	"testing"

	"github.com/travis-g/dice"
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

// captureStdout runs f, returning what it printed to stdout and its error.
func captureStdout(t *testing.T, f func() error) (string, error) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	runErr := f()
	w.Close()
	os.Stdout = old

	out, err := io.ReadAll(r)
	r.Close()
	if err != nil {
		t.Fatal(err)
	}
	return string(out), runErr
}

func TestOptionsContext(t *testing.T) {
	tests := []struct {
		name    string
		params  keyValueFlag
		want    map[string]string
		wantErr bool
	}{
		{"no parameters", nil, map[string]string{}, true},
		{"parameters", keyValueFlag{"foo": "1", "bar": "2+1"}, map[string]string{"foo": "1", "bar": "2+1"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := options{params: tt.params}.context(context.Background())

			got, err := dice.CtxParameters(ctx)
			if (err != nil) != tt.wantErr {
				t.Fatalf("CtxParameters() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("CtxParameters() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEvalCommand(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		field   string
		format  string
		want    string
		wantErr bool
	}{
		{"result", []string{"1d1"}, "result", "", "1\n", false},
		{"result with modifier", []string{"1d1+1"}, "result", "", "2\n", false},
		{"invalid expression", []string{"1d"}, "", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := options{format: tt.format, field: tt.field, args: tt.args}
			got, err := captureStdout(t, func() error { return evalCommand(ctx) })
			if (err != nil) != tt.wantErr {
				t.Fatalf("evalCommand() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("evalCommand() output = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRollCommand(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		field   string
		format  string
		want    string
		wantErr bool
	}{
		{"group json", []string{"1d1"}, "group", "json", `[{"result":{"crit":true,"fumble":true,"value":1},"size":1}]` + "\n", false},
		{"count over max rolls", []string{"100000d6"}, "", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := options{format: tt.format, field: tt.field, args: tt.args}
			got, err := captureStdout(t, func() error { return rollCommand(ctx) })
			if (err != nil) != tt.wantErr {
				t.Fatalf("rollCommand() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("rollCommand() output = %q, want %q", got, tt.want)
			}
		})
	}
}
