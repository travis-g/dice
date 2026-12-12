package ast_test

import (
	"context"
	"fmt"

	"github.com/travis-g/dice/ast"
)

// ExampleParseString parses a dice expression and prints its canonical form.
func ExampleParseString() {
	root, err := ast.ParseString("2d6+3", false)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(root)
	// Output: 2d6 + 3
}

// ExampleRoot_Evaluate evaluates a parsed expression. An expression that
// contains a dice term returns [ast.ErrContainsDice]; use the
// github.com/travis-g/dice package to roll dice.
func ExampleRoot_Evaluate() {
	root, err := ast.ParseString("min(1, 2)+3", false)
	if err != nil {
		fmt.Println(err)
		return
	}
	value, err := root.Evaluate(context.Background())
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(value)
	// Output: 4
}
