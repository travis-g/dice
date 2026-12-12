# Dice

[![Go Reference](https://pkg.go.dev/badge/github.com/travis-g/dice.svg)][pkg.go.dev]

Dice is a Go library and CLI for dice-rolling and dice expression evaluation. Expressions use common [dice notation][dice-notation]. The source is split into three parts:

- Package `ast` parses dice notation into an abstract syntax tree (AST). It evaluates pure math, resolves query parameters, applies operator precedence, and builds evaluation traces. It never rolls dice. An expression that contains a dice term returns `ast.ErrContainsDice`.
- Package `dice` rolls dice. It implements `ast.Roller` to supply each dice term's total, and provides `EvaluateExpression` as a one-call entry point. The default entropy source is `crypto/rand`, accessed through the configurable `dice.Source`.
- Package `main` in `cmd/dice` is the CLI. It has the `ast`, `eval`, `roll`, and `repl` subcommands.

See the [package documentation][pkg.go.dev] for the full API.

## Install

You need Go 1.21 or later. To install the CLI:

```sh
go install github.com/travis-g/dice/cmd/dice@latest
```

To use the library, add it to a module:

```sh
go get github.com/travis-g/dice
```

## CLI

```sh
dice eval '2d6+3'          # [2, 1]+3 = 6
dice roll '4d6kh3'         # [5, 3, 2] => 10
dice ast '1d20+5'          # prints the parsed expression, then the result
dice repl                  # interactive mode; exit or Ctrl-D quits
```

The dice values in these examples vary between runs. Flags must come before the positional argument:

- `--format json|yaml|gostring` selects the output format. The default format is the `String` form.
- `--field name` prints one top-level field of the result.
- `--param key=value` (or `-p`) supplies a query parameter. Repeat the flag for more parameters.
- `--trace` (`ast` only) traces the parser to standard error.
- `--diagram` (`ast` only) prints the parser grammar as EBNF. Run `make ast` to render and serve the railroad diagram.

## Build

`make build` formats, tests, and builds the library and CLI. `make test` runs the test suite. See the `Makefile` for the other targets: `fmt`, `fmt-check`, `lint`, `bench`, `bench-compare`, `cover`, `clean`, `tidy`, `pkgsite`, and `ast`.

`pre-commit install` and `pre-commit install --hook-type pre-push` enable the hooks in `.pre-commit-config.yaml`. Commits run gofmt, `go vet`, `go test`, `go mod tidy`, and file hygiene checks; pushes run the benchmark comparison. Bypass with `SKIP=<hook-id>` or `git commit --no-verify`.

## Library

```go
result, err := dice.EvaluateExpression(context.Background(), "4d6kh3+2")
if err != nil {
    return err
}
fmt.Println(result) // example: [5, 4, 2]+2 = 11
```

To parse once and roll many times, call `ast.ParseString` and pass the tree to `Root.TraceWith` with a roller. Package `dice` implements `ast.Roller`. See [example_test.go](./example_test.go) for complete, runnable examples.

[dice-notation]: https://en.wikipedia.org/wiki/Dice_notation
[pkg.go.dev]: https://pkg.go.dev/github.com/travis-g/dice
