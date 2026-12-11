/*
Package main defines a CLI for the package.
*/
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/travis-g/dice"
)

func init() {
	dice.MaxRolls = 10000
}

const (
	appName    = "dice"
	appVersion = "0.0.1"
)

// command is a subcommand of the CLI.
type command struct {
	name  string
	alias string
	usage string
	run   func(options) error
}

// commands lists the subcommands of the CLI.
var commands = []command{
	{name: "ast", usage: "parse and debug a dice expression", run: astCommand},
	{name: "eval", alias: "e", usage: "evaluate a dice expression", run: evalCommand},
	{name: "repl", usage: "enter a REPL mode", run: replCommand},
	{name: "roll", alias: "r", usage: "roll plain dice groups", run: rollCommand},
}

// options holds the parsed flags and positional arguments of a command.
type options struct {
	format  string
	field   string
	params  keyValueFlag
	trace   bool
	diagram bool
	args    []string
}

// keyValueFlag is a repeatable key=value flag used to supply arbitrary
// parameters to a request's context ([dice.CtxKeyParameters]).
type keyValueFlag map[string]string

var _ flag.Value = (*keyValueFlag)(nil)

// String implements flag.Value.
func (kv *keyValueFlag) String() string {
	return fmt.Sprintf("%v", map[string]string(*kv))
}

// Set implements flag.Value, adding a key=value pair to the map.
func (kv *keyValueFlag) Set(value string) error {
	parts := strings.SplitN(value, "=", 2)
	if len(parts) != 2 {
		return errors.New("expected key=value")
	}

	key := strings.TrimSpace(parts[0])
	val := strings.TrimSpace(parts[1])

	if key == "" {
		return errors.New("empty key")
	}

	if *kv == nil {
		*kv = make(keyValueFlag)
	}

	(*kv)[key] = val
	return nil
}

// arg returns the i-th positional argument, or the empty string if it is not
// present.
func (o options) arg(i int) string {
	if i >= len(o.args) {
		return ""
	}
	return o.args[i]
}

// names returns the command name and its alias, if it has one.
func (c command) names() string {
	if c.alias == "" {
		return c.name
	}
	return c.name + ", " + c.alias
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

// run dispatches the CLI arguments to a command.
func run(args []string) error {
	if len(args) == 0 {
		printUsage(os.Stdout)
		return nil
	}

	switch args[0] {
	case "-h", "--help":
		printUsage(os.Stdout)
		return nil
	case "-v", "--version":
		fmt.Fprintf(os.Stdout, "%s version %s\n", appName, appVersion)
		return nil
	}

	cmd := findCommand(args[0])
	if cmd == nil {
		return fmt.Errorf("unknown command %q", args[0])
	}

	opts, err := parseOptions(*cmd, args[1:])
	if err == flag.ErrHelp {
		return nil
	}
	if err != nil {
		return err
	}
	return cmd.run(opts)
}

// findCommand returns the command with the given name or alias, or nil.
func findCommand(name string) *command {
	for i := range commands {
		if commands[i].name == name || commands[i].alias == name {
			return &commands[i]
		}
	}
	return nil
}

// parseOptions parses the flags of cmd from args. As with the flag package,
// parsing stops at the first positional argument.
func parseOptions(cmd command, args []string) (options, error) {
	var opts options

	fs := flag.NewFlagSet(cmd.name, flag.ContinueOnError)
	fs.SetOutput(os.Stdout)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: %s %s [options] [arguments]\n", appName, cmd.name)
		fs.PrintDefaults()
	}
	fs.StringVar(&opts.format, "format", "", "output format")
	fs.StringVar(&opts.field, "field", "", "output specific field")
	fs.Var(&opts.params, "param", "key=value parameter pair (repeatable)")
	fs.Var(&opts.params, "p", "shorthand for --param")
	fs.BoolVar(&opts.trace, "trace", false, "trace the parser to stderr")
	fs.BoolVar(&opts.diagram, "diagram", false, "output parser diagram code")
	if err := fs.Parse(args); err != nil {
		return opts, err
	}
	opts.args = fs.Args()
	return opts, nil
}

// printUsage prints the top-level usage.
func printUsage(w io.Writer) {
	fmt.Fprintf(w, "Usage: %s <command> [options] [arguments]\n\n", appName)
	fmt.Fprintln(w, "Commands:")
	for _, cmd := range commands {
		fmt.Fprintf(w, "  %-10s %s\n", cmd.names(), cmd.usage)
	}
	fmt.Fprintf(w, "\nRun '%s <command> -h' for command options.\n", appName)
}
