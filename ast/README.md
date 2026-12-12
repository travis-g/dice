# ast

Package `ast` parses and evaluates dice roll expressions. It builds an
abstract syntax tree (AST) from an expression string, then evaluates the
tree.

## Quick Start

Parse an expression with `ast.ParseString`, then call `Root.Evaluate` or
`Root.Trace`. Dice terms are rolled by the `ast.DiceRoller` set in the
context under `ast.CtxKeyDiceRoller`; without one, evaluating a dice term
returns `ast.ErrNoDiceRoller`. To evaluate dice and math expressions with
roll counting, use `dice.EvaluateExpression`. See [example_test.go](./example_test.go)
for a complete, runnable example.

`root.Trace(ctx)` returns an `ast.EvaluationTrace` instead of a single
value. The trace records each evaluation step and the rolled dice groups.

See [doc.go](./doc.go) for the full package documentation: expression
syntax, modifiers, functions, query parameters, and errors.

## Grammar

Print the parser grammar as EBNF:

```sh
go run ./cmd/dice ast -diagram
```

### Grammar Diagram

```mermaid
railroad-ebnf-beta
title "Dice expression grammar"

Root = [ Expr ] [ ( "//" | "#" ) [ ? comment text ? ] ] ;
Expr = Term OpTerm* ;
OpTerm = Operator Term ;
Term = ( "(" Expr ")" | "?{" Query "}" )
     | [ "-" | "+" ] ( Int | Float )
     | ( Dice Modifier* GroupModifier* | Func ) [ "[" ? label text ? "]" ] ;
Dice = [ ? count ? ] "d" ( ? count ? | "F" ) ;
Modifier = DropKeep | Sort | Reroll | Critical | Explode ;
DropKeep = ( "d" | "k" ) [ "l" | "h" ] [ ? count ? ] ;
Sort = "s" [ "a" | "d" ] ;
Reroll = "r" [ "o" ] [ Comparison ] ;
Critical = "c" ( "s" | "f" ) [ Comparison ] ;
Explode = "!" [ "!" | "p" ] [ Comparison ] ;
GroupModifier = [ "f" ] ( "<" | ">" | "=" ) Value ;
Comparison = [ ( "<" | ">" | "=" ) ] Value ;
Value = ? integer ? ;
Func = Ident "(" [ Args ] ")" ;
Args = Expr ( "," Expr )* ;
Query = ? query text ? ( "|" ? query text ? )* ;
Operator = "**" | "+" | "-" | "*" | "/" | "%" | "^" | "<<" | ">>" ;
Int = ? unsigned integer ? ;
Float = ? decimal number ? ;
Ident = ? ASCII letter ? ? two or more letters, digits, or "_" ? ;
```

`Expr` chains `Term`s with binary operators; `Term` is a parenthesized
expression, a query, a number, or a dice roll or function call with an optional
`[label]`.

The lexer captures a whole dice expression (`SimpleNotation`) as one token,
which `Dice.Capture` then splits into its parts. The count defaults to `1` when
omitted, and `dF` (`df`) rolls Fudge dice, which are stored with `Size` 1 and
`Fudge` set. A count and the `d` may be separated by spaces.

Drop and keep take an optional count (`d`, `dl`, `dh`, `k`, `kl`, `kh`); sort
takes an optional order (`s`, `sa`, `sd`); reroll, critical success/failure,
and explode take an optional comparison. Group modifiers (for example `>3` or
`f<5`) apply to the whole roll.

`Ident` and all literal tokens are matched case-insensitively.
Comments run to end of line; label text runs to `]`; query text runs to `,`,
`|`, or `}`.
