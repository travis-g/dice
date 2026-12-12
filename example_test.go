package dice_test

import (
	"context"
	"fmt"

	"github.com/travis-g/dice"
)

// ExampleDie shows how to construct a polyhedron die and a Fudge die.
func ExampleDie() {
	die := &dice.Die{
		Size: 20,
	}
	fateDie := &dice.Die{
		Type: dice.TypeFudge,
		Size: 1,
	}
	fmt.Println(die, fateDie)
	// Output: d20 dF
}

// ExampleNewRoller creates a die through NewRoller and rolls it.
func ExampleNewRoller() {
	roll, _ := dice.NewRoller(&dice.RollerProperties{
		Type: dice.TypePolyhedron,
		Size: 6,
	})
	die := roll.(*dice.Die)
	fmt.Println(die)
	_ = roll.FullRoll(context.TODO())
	fmt.Println(die)
}
