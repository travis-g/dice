package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/chzyer/readline"
	"github.com/travis-g/dice"
	"github.com/travis-g/dice/ast"
	"github.com/travis-g/dice/math"
)

// withContext returns a request context derived from ctx, ensuring a maximum
// roll value and roll counter are present and including any parameters
// supplied as flags.
func (o options) withContext(ctx context.Context) context.Context {
	ctx = dice.NewContextFromContext(ctx)
	if len(o.params) > 0 {
		params := make(map[string]string, len(o.params))
		for k, v := range o.params {
			params[k] = v
		}
		ctx = context.WithValue(ctx, dice.CtxKeyParameters, params)
	}
	return ctx
}

// astCommand parses the first argument it is provided as an ast.Root and
// prints it, followed by its evaluation result, using the configured output
// format. With the diagram flag set, it instead prints the parser's extended
// Backus–Naur form (EBNF) grammar, which can be used to visualize the
// grammar.
func astCommand(o options) error {
	if o.diagram {
		out, err := format(o, ast.Parser.String())
		if err != nil {
			return err
		}
		fmt.Println(out)
		return nil
	}

	ctx := o.withContext(context.Background())

	expr, err := ast.ParseString(o.arg(0), o.trace)
	if err != nil {
		return err
	}

	out, err := output(o, expr)
	if err != nil {
		return err
	}
	fmt.Println(out)

	result, err := expr.Evaluate(ctx)
	if err != nil {
		return err
	}

	out, err = output(o, result)
	if err != nil {
		return err
	}
	fmt.Println(out)
	return nil
}

// evalCommand evaluates the first argument it is provided as a dice expression
// and prints the result or returns any errors during evaluation.
func evalCommand(o options) error {
	ctx := o.withContext(context.Background())

	eval := o.arg(0)
	exp, err := math.EvaluateExpression(ctx, eval)
	if err != nil {
		return err
	}
	out, err := output(o, exp)
	if err != nil {
		return err
	}
	fmt.Println(out)
	return nil
}

// rollCommand is a command that will create a Dice from the first argument
// passed and roll it, printing the result.
func rollCommand(o options) error {
	ctx := o.withContext(context.Background())

	roll := o.arg(0)
	props, err := dice.ParseNotation(ctx, roll)
	if err != nil {
		return err
	}
	group, err := dice.NewRollerGroup(&props)
	if err != nil {
		return err
	}
	err = group.FullRoll(ctx)
	if err != nil {
		return err
	}
	out, err := output(o, group)
	if err != nil {
		return err
	}
	fmt.Println(out)
	return nil
}

const replPrompt = "dice> "

// replCompleter completes the current input from previously entered lines.
type replCompleter struct {
	prev []string
}

var _ readline.AutoCompleter = (*replCompleter)(nil)

// Do implements readline.AutoCompleter, returning the suffixes of previous
// lines that extend the current input.
func (c *replCompleter) Do(line []rune, pos int) ([][]rune, int) {
	cur := string(line[:pos])
	if cur == "" {
		return nil, 0
	}

	var candidates [][]rune
	seen := make(map[string]struct{})
	for _, prev := range c.prev {
		if prev == cur || !strings.HasPrefix(prev, cur) {
			continue
		}
		if _, dup := seen[prev]; dup {
			continue
		}
		seen[prev] = struct{}{}
		candidates = append(candidates, []rune(prev[len(cur):]))
	}
	return candidates, utf8.RuneCountInString(cur)
}

// add records a line for future completion.
func (c *replCompleter) add(line string) {
	if n := len(c.prev); n > 0 && c.prev[n-1] == line {
		return
	}
	c.prev = append(c.prev, line)
	if len(c.prev) > 100 {
		c.prev = c.prev[1:]
	}
}

// replCommand is a command that will initiate a dice REPL.
func replCommand(o options) error {
	// Check if data was piped through Stdin, or if the REPL is interactive
	in, err := os.Stdin.Stat()
	if err != nil {
		return err
	}
	interactive := (in.Mode() & os.ModeCharDevice) != 0
	if !interactive {
		return replScanner(o)
	}

	completer := &replCompleter{}
	rl, err := readline.NewEx(&readline.Config{
		Prompt:          replPrompt,
		AutoComplete:    completer,
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	})
	if err != nil {
		return err
	}
	defer rl.Close()

	for {
		line, err := rl.Readline()
		if err == readline.ErrInterrupt {
			continue // Ctrl-C clears the current line
		}
		if err == io.EOF {
			break // Ctrl-D exits
		}
		if err != nil {
			return err
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if line == "exit" {
			break
		}

		completer.add(line)

		out, err := evalLine(o, line)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		fmt.Println(out)
	}
	return nil
}

// replScanner reads dice expressions line-by-line from a non-interactive
// stdin, such as piped input.
func replScanner(o options) error {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "exit" {
			return nil
		}
		if line == "" {
			continue
		}
		out, err := evalLine(o, line)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		fmt.Println(out)
	}
	return scanner.Err()
}

// evalLine evaluates one line of input and formats the result.
func evalLine(o options, line string) (string, error) {
	ctx := o.withContext(context.Background())

	exp, err := math.EvaluateExpression(ctx, line)
	if err != nil {
		return "", err
	}
	return output(o, exp)
}
