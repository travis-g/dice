package dice

import (
	"context"
	"fmt"
	"math/rand/v2"
)

func ExampleNewRoller() {
	ctx := context.Background()
	roll, _ := NewRoller(&RollerProperties{
		Type: TypePolyhedron,
		Size: 6,
	})
	die := roll.(*Die)
	fmt.Println(die)
	_ = roll.FullRoll(ctx, rand.New(rand.NewPCG(1, 2)))
	fmt.Println(die)
}
