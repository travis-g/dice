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

// capture runs f, returning what it printed to stdout and stderr, and its
// error. It swaps os.Stdout and os.Stderr, so it must not run in parallel with
// other tests.
func capture(t *testing.T, f func() error) (stdout, stderr string, runErr error) {
	t.Helper()
	oldOut, oldErr := os.Stdout, os.Stderr
	rOut, wOut, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	rErr, wErr, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout, os.Stderr = wOut, wErr
	t.Cleanup(func() {
		os.Stdout, os.Stderr = oldOut, oldErr
		wOut.Close()
		wErr.Close()
	})
	runErr = f()
	wOut.Close()
	wErr.Close()
	os.Stdout, os.Stderr = oldOut, oldErr

	outBytes, err := io.ReadAll(rOut)
	rOut.Close()
	if err != nil {
		t.Fatal(err)
	}
	errBytes, err := io.ReadAll(rErr)
	rErr.Close()
	if err != nil {
		t.Fatal(err)
	}
	return string(outBytes), string(errBytes), runErr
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
			ctx := options{params: tt.params}.withContext(context.Background())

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
	got, _, err := capture(t, func() error {
		return evalCommand(options{args: []string{"1d1"}, field: "result"})
	})
	if err != nil {
		t.Fatalf("evalCommand() error = %v", err)
	}
	if got != "1\n" {
		t.Errorf("evalCommand() output = %q, want %q", got, "1\n")
	}
}

func TestRollCommand(t *testing.T) {
	got, _, err := capture(t, func() error {
		return rollCommand(options{args: []string{"1d1"}, field: "group", format: "json"})
	})
	if err != nil {
		t.Fatalf("rollCommand() error = %v", err)
	}
	want := `[{"result":{"crit":true,"fumble":true,"value":1},"size":1}]` + "\n"
	if got != want {
		t.Errorf("rollCommand() output = %q, want %q", got, want)
	}
}
