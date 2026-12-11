package ast

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

// typeName returns the name of a Node's type, without the package prefix.
func typeName(n Node) string {
	if n == nil {
		return "<nil>"
	}
	t := reflect.TypeOf(n)
	if t.Kind() == reflect.Pointer {
		return t.Elem().Name()
	}
	return t.Name()
}

func TestWalk_Traversal(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		wantTypes  []string
	}{
		{"number", "1", []string{"Root", "Expr", "Term"}},
		{"dice", "d6", []string{"Root", "Expr", "Term", "Dice"}},
		{"function", "min(1, 2)", []string{"Root", "Expr", "Term", "Func", "Args", "Expr", "Term", "Expr", "Term"}},
		{"nested expression", "1 + 2 * (3 + 4)", []string{"Root", "Expr", "Term", "OpTerm", "Term", "OpTerm", "Term", "Expr", "Term", "OpTerm", "Term"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, err := ParseString(tt.expression, false)
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}

			got := []string{}
			visit := func(ctx context.Context, n Node, err error) error {
				if err != nil {
					return err
				}
				got = append(got, typeName(n))
				return nil
			}

			if err := Walk(context.Background(), root, visit); err != nil {
				t.Fatalf("Walk() returned error: %v", err)
			}

			if !reflect.DeepEqual(got, tt.wantTypes) {
				t.Errorf("Walk() visited %v, want %v", got, tt.wantTypes)
			}
		})
	}
}

func TestResolve(t *testing.T) {
	ctx := newContextWithParams(testParams)

	t.Run("nil receivers", func(t *testing.T) {
		tests := []struct {
			name string
			node Node
			want Node
		}{
			{"root", (*Root)(nil), nil},
			{"expr", (*Expr)(nil), nil},
			{"query", (*Query)(nil), nil},
			{"args", (*Args)(nil), nil},
			{"term", (*Term)(nil), nil},
			// These return the receiver, which is a typed nil pointer.
			{"func", (*Func)(nil), (*Func)(nil)},
			{"query option", (*QueryOption)(nil), (*QueryOption)(nil)},
			{"op term", (*OpTerm)(nil), (*OpTerm)(nil)},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				got, err := tt.node.Resolve(ctx)
				if err != nil {
					t.Errorf("%T.Resolve() error = %v, want nil", tt.node, err)
				}
				if got != tt.want {
					t.Errorf("%T.Resolve() = %v, want %v", tt.node, got, tt.want)
				}
			})
		}
	})

	t.Run("parsed expression", func(t *testing.T) {
		root, err := ParseString("1 + 2 * ?{foo} + min(3, 4) + 2d6", false)
		if err != nil {
			t.Fatalf("parse error: %v", err)
		}
		got, err := root.Resolve(ctx)
		if err != nil {
			t.Fatalf("Resolve() error = %v", err)
		}
		if got != root {
			t.Errorf("Resolve() = %v, want %v", got, root)
		}
	})

	t.Run("query resolution", func(t *testing.T) {
		tests := []struct {
			name    string
			expr    string
			wantErr bool
		}{
			{"parameter", "?{foo}", false},
			{"option", "?{unset|1}", false},
			{"missing", "?{unset}", true},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				root, err := ParseString(tt.expr, false)
				if err != nil {
					t.Fatalf("parse error: %v", err)
				}
				if _, err := root.Resolve(ctx); (err != nil) != tt.wantErr {
					t.Errorf("Resolve() error = %v, wantErr %v", err, tt.wantErr)
				}
			})
		}
	})

	t.Run("leaf nodes", func(t *testing.T) {
		tests := []struct {
			name string
			node Node
		}{
			{"dice", &Dice{Count: ptr(1), Size: ptr(6)}},
			{"modifier", &Modifier{Type: "s"}},
			{"group modifier", &GroupModifier{CompareOp: ptr(">"), Value: ptr(1)}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				got, err := tt.node.Resolve(ctx)
				if err != nil || got != tt.node {
					t.Errorf("%T.Resolve() = %v, %v; want %v, nil", tt.node, got, err, tt.node)
				}
			})
		}
	})
}

func TestArgs_Evaluate(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name    string
		args    *Args
		want    float64
		wantErr error
	}{
		{"nil", nil, 0, ErrInvalidStructField},
		{"empty", &Args{}, 0, ErrInvalidStructField},
		{"single", &Args{Arg: []*Expr{{L: &Term{Number: ptr(2.5)}}}}, 2.5, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.args.Evaluate(ctx)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Evaluate() error = %v, want %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Errorf("Evaluate() = %v, want %v", got, tt.want)
			}
		})
	}
}
