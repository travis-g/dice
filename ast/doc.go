// Package ast parses dice roll expressions and evaluates pure math.
//
// The package uses the participle library to build an abstract syntax tree
// (AST). The parser reads one expression string and returns a [Root] node.
// The evaluator walks the tree and returns a numeric result, or a full
// evaluation trace. Dice notation is parsed but never rolled; use package
// github.com/travis-g/dice to evaluate dice expressions.
//
// See https://github.com/alecthomas/participle for the parser library.
//
// # Parsing
//
// Call [ParseString] to parse an expression:
//
//	root, err := ast.ParseString("2d6+3", false)
//	if err != nil {
//		return err
//	}
//
// The second argument enables the parser trace. When it is true, the parser
// writes a trace to standard error.
//
// [Sanitize] removes leading and trailing whitespace from an expression.
// [ParseString] returns [ErrEmptyExpression] for an empty string.
//
// # Syntax
//
// A term is one of these items:
//
//   - A number: 3 or -0.5.
//   - Dice notation: d6, 2d8, or 2dF.
//   - A sub-expression: (1+2).
//   - A function call: max(1, 2).
//   - A query: ?{name} or ?{name|default}.
//
// A dice term can have one or more modifiers. For example, 2d6kh1 keeps the
// highest die. These modifiers are available:
//
//   - Drop: d, dl, dh.
//   - Keep: k, kl, kh.
//   - Reroll: r, ro.
//   - Critical success: cs.
//   - Critical failure: cf.
//   - Sort: s, sa, sd.
//   - Explode: !, !!, !p.
//
// A modifier can have a comparison operator and a value, such as r<2 or cs=6.
// A group modifier compares the dice total, such as f<19.
//
// A term can have a label in brackets: 2d8[fire]. A root can have a comment
// after // or #.
//
// These operators are available, from highest to lowest precedence:
//
//  1. ** and ^ (exponentiation)
//  2. *, /, and % (multiplication, division, and modulus)
//  3. + and - (addition and subtraction)
//  4. << and >> (bit shifts)
//
// Exponentiation is right-associative. The other operators are
// left-associative.
//
// These functions are available. Function names are case-insensitive:
//
//   - abs(x), ceil(x), floor(x), round(x)
//   - min(x, ...), max(x, ...)
//
// # Evaluation
//
// Call [Root.Evaluate] to get a result as a float64:
//
//	value, err := root.Evaluate(context.Background())
//
// The evaluator does not roll dice. It resolves each query from the context,
// then from the query options. To supply query values, set a map[string]string
// under [CtxKeyParameters]. The evaluator compares query names without case
// sensitivity. A query with no parameter and no options returns an error. A
// query with options uses the value of the first option.
//
// An expression that contains a dice term returns [ErrContainsDice] after
// evaluating every pure subexpression. Use the github.com/travis-g/dice
// package to roll dice.
//
// Call [Root.TraceWith] with a [Roller] to roll dice during evaluation.
// The roller receives each dice term and returns its total and rendered
// result. The ast package still resolves queries, applies precedence, and
// builds the trace. Call [Root.EvaluateWith] with a [Roller] to get only the
// numeric value.
//
// # Traces
//
// Call [Root.Trace] to get an [EvaluationTrace]. A trace is a tree that
// mirrors the order of operations. Each node records the source expression,
// the result, the operation, and the child nodes.
//
// [EvaluationTrace.String] renders the trace as an expression.
//
// # Walking
//
// [Walk] calls a [WalkFunc] for each [Node] in the tree. The walk starts at
// the root and continues depth-first. Return [SkipNode] to skip the children
// of a node. Return [SkipAll] to stop the walk.
//
// [Node.Resolve] fetches required data, such as query parameters, before
// evaluation.
//
// # Errors
//
// The package returns these sentinel errors:
//
//   - [ErrEmptyExpression] for an empty input string.
//   - [ErrDivisionByZero] for division or modulus by zero.
//   - [ErrInvalidArgCount] and [ErrNotEnoughArgs] for a function call with
//     the wrong number of arguments.
//   - [ErrInvalidStructField] for a malformed AST.
//   - [ErrContainsDice] for an expression that contains a dice term.
//
// # Linting
//
// The parser ignores whitespace. Different whitespace in an expression must
// give the same AST. These two expressions must give the same AST:
//
//	" 3 d6 [foo] //  bar"
//	"3d6[foo]#bar"
//
// The String methods preserve whitespace in labels. Do not lint when you
// print an expression.
package ast
