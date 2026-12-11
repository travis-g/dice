package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"time"

	"github.com/travis-g/dice"
	"github.com/travis-g/dice/math"
	"github.com/urfave/cli"
)

// evalCommand will evaluate the first argument it is provided as a
// math.DiceExpression and print the result or return any errors during
// evaluation.
func evalCommand(c *cli.Context) error {
	ctx := dice.NewContextFromContext(context.Background())

	eval := c.Args().Get(0)
	exp, err := math.EvaluateExpression(ctx, eval)
	if err != nil {
		return err
	}
	out, err := output(c, exp)
	if err != nil {
		return err
	}
	fmt.Println(out)
	return nil
}

// rollCommand is a command that will create a Dice from the first argument
// passed and roll it, printing the result.
func rollCommand(c *cli.Context) error {
	ctx := dice.NewContextFromContext(context.Background())

	roll := c.Args().Get(0)
	props, err := dice.ParseNotation(ctx, roll)
	if err != nil {
		return err
	}
	group, _ := dice.NewRollerGroup(&props)
	err = group.FullRoll(ctx)
	if err != nil {
		return err
	}
	out, err := output(c, group)
	if err != nil {
		return err
	}
	fmt.Println(out)
	return nil
}

const replPrompt = ">>> "

// replCommand is a command that will initiate a dice REPL.
func replCommand(c *cli.Context) error {
	scanner := bufio.NewScanner(os.Stdin)

	// Check if data was piped through Stdin, or if the REPL is interactive
	in, _ := os.Stdin.Stat()
	interactive := ((in.Mode() & os.ModeCharDevice) != 0)

	// Begin the REPL:
	for {
		// context for each interation
		ctx := dice.NewContextFromContext(context.Background())
		if interactive {
			fmt.Fprint(os.Stderr, replPrompt)
		}
		scanned := scanner.Scan()
		if !scanned {
			return nil
		}

		line := scanner.Text()
		if line != "quit" {
			ctx, cancel := context.WithTimeout(ctx, time.Second*5)
			exp, err := math.EvaluateExpression(ctx, line)
			cancel()
			if exp == nil {
				err = math.ErrNilExpression
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				continue
			}
			out, err := output(c, exp)
			if err != nil {
				return err
			}
			fmt.Println(out)
		} else {
			return nil
		}
	}
}
