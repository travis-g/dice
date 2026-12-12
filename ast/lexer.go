package ast

import (
	"github.com/alecthomas/participle/v2/lexer"
)

// Rules that more than one state shares. A rule value can be placed in any
// number of states.
var (
	// inlineWhitespace matches spaces and tabs only. Query, Label and Comment
	// states use it so that a newline cannot continue them.
	inlineWhitespace = lexer.Rule{Name: "InlineWhitespace", Pattern: `[ \t]+`}
	whitespace       = lexer.Rule{Name: "Whitespace", Pattern: `[ \t\n\r]+`}
	eol              = lexer.Rule{Name: "EOL", Pattern: `[\n\r]+`}
	end              = lexer.Rule{Name: "End", Pattern: `$`}
)

// The lexer state machine rules. Rules are checked in the order that they
// appear within the named rule set. Rules may include other named rule sets
// using [lexer.Include]. Rules may push or pop the lexer state machine to
// change the set of active rules. Rules may return to the parent state using
// [lexer.Return].
//
// The "_" and "Numbers" states hold no tokens of their own. Root and Expr
// include them to allow whitespace and numbers between tokens. The remaining
// states match the text of a single construct: a modifier, a comparison
// value, a query, a label, or a comment.
var rules = lexer.Rules{
	"_": {
		inlineWhitespace,
		eol,
		whitespace,
		end, // end of input
	},
	"Numbers": {
		{Name: "Float", Pattern: `\d*\.\d+`},
		{Name: "Int", Pattern: `\d+`},
		{Name: "Uint", Pattern: `\d+`},
	},
	"Root": {
		{Name: "SimpleNotation", Pattern: `(?i)\d* *d(\d+|F)`, Action: lexer.Push("Modifiers")},
		lexer.Include("_"),
		{Name: "Comment", Pattern: `(//|\\|#)`, Action: lexer.Push("Comment")},
		// The two-rune operators come before the single-rune alternatives so
		// that they match whole.
		{Name: "Operator", Pattern: `\*\*|<<|>>|[-+*^%/]`},
		lexer.Include("Numbers"),
		{Name: "Expr", Pattern: `\(`, Action: lexer.Push("Expr")},
		{Name: "Comma", Pattern: `,`},
		{Name: "Query", Pattern: `\?{`, Action: lexer.Push("Query")},
		{Name: "RollGroup", Pattern: `{`, Action: lexer.Push("RollGroup")},
		// {Name: "InlineExpr", Pattern: `\[\[`, Action: lexer.Push("InlineExpr")},
		{Name: "Label", Pattern: `\[`, Action: lexer.Push("Label")},
		{Name: "Ident", Pattern: `(?i)[a-z][a-z_0-9]{2,}`},
		{Name: "Char", Pattern: `\$|[^$]+`},
	},
	"Expr": {
		{Name: "ExprEnd", Pattern: `\)`, Action: lexer.Pop()},
		lexer.Include("Root"),
	},
	"InlineExpr": {
		{Name: "InlineExprEnd", Pattern: `]]`, Action: lexer.Pop()},
		lexer.Include("Root"),
	},
	"Modifiers": {
		{Name: "Drop", Pattern: `(?i)d[lh]?`, Action: lexer.Push("ModifierCount")},
		{Name: "Keep", Pattern: `(?i)k[lh]?`, Action: lexer.Push("ModifierCount")},
		{Name: "Reroll", Pattern: `(?i)ro?`, Action: lexer.Push("Comparison")},
		{Name: "Sort", Pattern: `(?i)s[ad]?`},
		{Name: "CriticalSuccess", Pattern: `(?i)cs`, Action: lexer.Push("Comparison")},
		{Name: "CriticalFailure", Pattern: `(?i)cf`, Action: lexer.Push("Comparison")},
		{Name: "Explode", Pattern: `(?i)![!p]?`, Action: lexer.Push("Comparison")},
		{Name: "Failure", Pattern: `(?i)f`, Action: lexer.Push("Comparison")}, // TODO: GroupComparison?
		// Group modifiers may omit the leading failure marker. Only lex the
		// comparison operator here: a bare negative number is arithmetic
		// subtraction, not a comparison value.
		{Name: "ComparisonOp", Pattern: `[<>=]`, Action: lexer.Push("ModifierValue")},
		lexer.Return(),
	},
	"Comparison": {
		{Name: "ComparisonOp", Pattern: `[<>=]`, Action: lexer.Push("ModifierValue")},
		{Name: "ComparisonValue", Pattern: `-?\d+`, Action: lexer.Pop()},
		lexer.Return(),
	},
	"ModifierValue": {
		{Name: "ComparisonValue", Pattern: `-?\d+`, Action: lexer.Pop()},
		lexer.Return(),
	},
	"ModifierCount": {
		{Name: "ModifierCountValue", Pattern: `\d+`, Action: lexer.Pop()},
		lexer.Return(),
	},
	"GroupComparison": {
		{Name: "GroupComparisonOp", Pattern: `[<>=]`},
		{Name: "GroupComparisonValue", Pattern: `-?\d+`, Action: lexer.Pop()}, // Float?
	},
	"RollGroup": {
		{Name: "RollGroupEnd", Pattern: `}`, Action: lexer.Pop()},
	},
	"Query": {
		{Name: "QueryEnd", Pattern: `}`, Action: lexer.Pop()},
		inlineWhitespace,
		{Name: "QueryText", Pattern: `[^,|}]+`},
		{Name: "QueryPunctuation", Pattern: `[,|]`},
	},
	"Label": {
		{Name: "LabelEnd", Pattern: `]`, Action: lexer.Pop()},
		inlineWhitespace,
		{Name: "LabelText", Pattern: `[^\]]+`},
	},
	"Comment": {
		inlineWhitespace,
		{Name: "CommentText", Pattern: `.+`},
		lexer.Return(),
	},
}

// Lexer is the compiled lexer state machine for parsing dice roll expressions.
var Lexer = lexer.MustStateful(rules)
