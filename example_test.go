package dice_test

import (
	"context"
	"fmt"

	"github.com/travis-g/dice"
)

// ExampleDie shows how to construct a polyhedron die and a Fudge die.
func ExampleDie() {
	die, _ := dice.NewDie(dice.TypePolyhedron, 20, nil)
	fateDie, _ := dice.NewDie(dice.TypeFudge, 0, nil)
	fmt.Println(die, fateDie)
	// Output: d20 dF
}

// ExampleDie_FullRoll rolls a one-sided die and prints its total.
func ExampleDie_FullRoll() {
	die, _ := dice.NewDie(dice.TypePolyhedron, 1, nil)
	_ = die.FullRoll(context.TODO())
	fmt.Println(die)
	// Output: 1
}

// ExampleGroup constructs a group of dice with NewGroup, rolls the group, and
// prints its kept dice and total.
func ExampleGroup() {
	group, _ := dice.NewGroup(3, 1, dice.TypePolyhedron, nil, nil)
	_ = group.FullRoll(context.TODO())
	fmt.Println(group)
	// Output: [1, 1, 1] => 3
}

// ExampleRollNotation parses a dice notation term into a group and rolls it.
func ExampleRollNotation() {
	group, _ := dice.RollNotation(context.TODO(), "4d1kh3")
	fmt.Println(group)
	// Output: [1, 1, 1] => 3
}
