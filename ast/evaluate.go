package ast

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// maxQueryDepth bounds recursive query resolution.
const maxQueryDepth = 32

// evaluator carries evaluation state through a trace. A nil roller leaves
// dice terms unevaluated.
type evaluator struct {
	roller Roller
	depth  int
}

// child returns the evaluator for a query value nested one level deeper.
func (ev *evaluator) child() *evaluator {
	return &evaluator{roller: ev.roller, depth: ev.depth + 1}
}

// Trace evaluates the AST rooted at a Root node and returns the full evaluation
// trace. Query values are resolved from context parameters or query options.
// A tree that contains a dice term returns [ErrContainsDice] after evaluating
// every pure subexpression.
func (r *Root) Trace(ctx context.Context) (*EvaluationTrace, error) {
	return r.trace(ctx, &evaluator{})
}

// TraceWith evaluates the AST like [Root.Trace], but rolls each dice term with
// the supplied roller. The ast package keeps traversal, precedence, queries,
// and traces; the roller supplies only the dice totals.
func (r *Root) TraceWith(ctx context.Context, roller Roller) (*EvaluationTrace, error) {
	return r.trace(ctx, &evaluator{roller: roller})
}

// EvaluateWith computes the numeric result of the AST rooted at a Root node
// like [Root.TraceWith], but returns only the value and discards the trace.
func (r *Root) EvaluateWith(ctx context.Context, roller Roller) (float64, error) {
	trace, err := r.TraceWith(ctx, roller)
	if err != nil {
		return 0, err
	}
	if trace == nil {
		return 0, nil
	}
	return trace.Value, nil
}

func (r *Root) trace(ctx context.Context, ev *evaluator) (*EvaluationTrace, error) {
	if r == nil {
		return nil, ErrInvalidStructField
	}
	if r.Expr == nil {
		return &EvaluationTrace{}, nil
	}
	return r.Expr.evaluate(ctx, ev)
}

// Evaluate computes the numeric result of the AST rooted at a Root node.
// Query values are resolved from context parameters or query options. A tree
// that contains a dice term returns [ErrContainsDice] after evaluating every
// pure subexpression.
func (r *Root) Evaluate(ctx context.Context) (float64, error) {
	trace, err := r.Trace(ctx)
	if err != nil {
		return 0, err
	}
	if trace == nil {
		return 0, nil
	}
	return trace.Value, nil
}

// ContainsDice reports whether the tree contains a dice term. Query values
// resolved from context parameters or options are checked recursively.
func (r *Root) ContainsDice(ctx context.Context) bool {
	return nodeContainsDice(ctx, r, 0)
}

func nodeContainsDice(ctx context.Context, node Node, depth int) bool {
	found := false
	_ = Walk(ctx, node, func(ctx context.Context, n Node, err error) error {
		switch n := n.(type) {
		case *Term:
			if n.Dice != nil {
				found = true
				return SkipAll
			}
		case *Query:
			if depth >= maxQueryDepth {
				return nil
			}
			value, ok := n.Value(ctx)
			if !ok {
				return nil
			}
			parsed, err := ParseString(value, false)
			if err != nil {
				return nil
			}
			if nodeContainsDice(ctx, parsed, depth+1) {
				found = true
				return SkipAll
			}
		}
		return nil
	})
	return found
}

func (r *Root) Resolve(ctx context.Context) (Node, error) {
	if r == nil {
		return nil, nil
	}
	if r.Expr != nil {
		if _, err := r.Expr.Resolve(ctx); err != nil {
			return nil, err
		}
	}
	return r, nil
}

func (e *Expr) Evaluate(ctx context.Context) (float64, error) {
	trace, err := e.evaluate(ctx, &evaluator{})
	if err != nil {
		return 0, err
	}
	if trace == nil {
		return 0, nil
	}
	return trace.Value, nil
}

func (e *Expr) evaluate(ctx context.Context, ev *evaluator) (*EvaluationTrace, error) {
	if e == nil || e.L == nil {
		return nil, ErrInvalidStructField
	}

	// Terms are combined in contiguous runs. An unevaluated dice term ends the
	// current run because its value is unknown, but every pure run is still
	// evaluated so that real math errors take precedence over ErrContainsDice.
	run := make([]exprValue, 0, len(e.R)+1)
	runOps := make([]string, 0, len(e.R))
	containsDice := false
	flush := func() (exprValue, error) {
		if len(run) == 0 {
			return exprValue{}, nil
		}
		result, err := evaluateValues(run, runOps)
		run = run[:0]
		runOps = runOps[:0]
		return result, err
	}

	first, err := e.L.evaluate(ctx, ev)
	if err != nil {
		if !errors.Is(err, ErrContainsDice) {
			return nil, err
		}
		containsDice = true
	} else {
		run = append(run, exprValue{value: first.Value, trace: first})
	}

	for _, opTerm := range e.R {
		if opTerm == nil || opTerm.Term == nil {
			return nil, ErrInvalidStructField
		}
		term, err := opTerm.Term.evaluate(ctx, ev)
		if err != nil {
			if !errors.Is(err, ErrContainsDice) {
				return nil, err
			}
			containsDice = true
			if _, err := flush(); err != nil {
				return nil, err
			}
			continue
		}
		run = append(run, exprValue{value: term.Value, trace: term})
		if len(run) > 1 {
			runOps = append(runOps, opTerm.Op)
		}
	}

	result, err := flush()
	if err != nil {
		return nil, err
	}
	if containsDice {
		return nil, ErrContainsDice
	}
	return result.trace, nil
}

func (e *Expr) Resolve(ctx context.Context) (Node, error) {
	if e == nil {
		return nil, nil
	}
	if e.L != nil {
		if _, err := e.L.Resolve(ctx); err != nil {
			return nil, err
		}
	}
	for _, opTerm := range e.R {
		if opTerm == nil {
			continue
		}
		if _, err := opTerm.Resolve(ctx); err != nil {
			return nil, err
		}
	}
	return e, nil
}

func (f *Func) Evaluate(ctx context.Context) (float64, error) {
	trace, err := f.evaluate(ctx, &evaluator{})
	if err != nil {
		return 0, err
	}
	if trace == nil {
		return 0, nil
	}
	return trace.Value, nil
}

func (f *Func) evaluate(ctx context.Context, ev *evaluator) (*EvaluationTrace, error) {
	if f == nil {
		return nil, ErrInvalidStructField
	}
	children := make([]*EvaluationTrace, 0)
	args := make([]float64, 0)
	containsDice := false
	if f.Args != nil {
		for _, arg := range f.Args.Arg {
			if arg == nil {
				return nil, ErrInvalidStructField
			}
			child, err := arg.evaluate(ctx, ev)
			if err != nil {
				if !errors.Is(err, ErrContainsDice) {
					return nil, err
				}
				containsDice = true
				continue
			}
			children = append(children, child)
			args = append(args, child.Value)
		}
	}
	if containsDice {
		return nil, ErrContainsDice
	}
	name := strings.ToLower(f.Name)
	value, err := evaluateFunction(name, args)
	if err != nil {
		return nil, err
	}
	return &EvaluationTrace{
		Expression: f.String(),
		Value:      value,
		Op:         name,
		Children:   children,
	}, nil
}

func (f *Func) Resolve(ctx context.Context) (Node, error) {
	if f == nil || f.Args == nil {
		return f, nil
	}
	return f.Args.Resolve(ctx)
}

func (q *Query) Evaluate(ctx context.Context) (float64, error) {
	trace, err := q.evaluate(ctx, &evaluator{})
	if err != nil {
		return 0, err
	}
	if trace == nil {
		return 0, nil
	}
	return trace.Value, nil
}

// Value resolves the query's raw value from context parameters or its first
// option, reporting whether a value was found. It does not evaluate the value.
func (q *Query) Value(ctx context.Context) (string, bool) {
	if q == nil {
		return "", false
	}
	if value, ok := resolveQueryParameter(ctx, q.Name); ok {
		return value, true
	}
	if len(q.Options) == 0 {
		return "", false
	}
	option := q.Options[0]
	value := strings.TrimSpace(option.OptionValue)
	if value == "" {
		value = strings.TrimSpace(option.OptionLabel)
	}
	return value, value != ""
}

func (q *Query) evaluate(ctx context.Context, ev *evaluator) (*EvaluationTrace, error) {
	if q == nil {
		return nil, ErrInvalidStructField
	}
	value, ok := q.Value(ctx)
	if !ok {
		if len(q.Options) == 0 {
			return nil, fmt.Errorf("unresolved query %q", q.Name)
		}
		return nil, fmt.Errorf("query %q has no resolvable option", q.Name)
	}
	return q.traceResolved(ctx, ev, value)
}

func (q *Query) traceResolved(ctx context.Context, ev *evaluator, expression string) (*EvaluationTrace, error) {
	if ev.depth >= maxQueryDepth {
		return nil, fmt.Errorf("query %q nested more than %d levels deep", q.Name, maxQueryDepth)
	}
	child, err := evaluateExpressionString(ctx, ev.child(), expression)
	if err != nil {
		return nil, err
	}
	return &EvaluationTrace{
		Expression: q.String(),
		Value:      child.Value,
		Op:         "?{}",
		Children:   []*EvaluationTrace{child},
	}, nil
}

func (q *Query) Resolve(ctx context.Context) (Node, error) {
	if q == nil {
		return nil, nil
	}
	if _, ok := resolveQueryParameter(ctx, q.Name); ok {
		return q, nil
	}
	if len(q.Options) == 0 {
		return q, fmt.Errorf("unresolved query %q", q.Name)
	}
	return q, nil
}

func (qo *QueryOption) Resolve(ctx context.Context) (Node, error) {
	return qo, nil
}

func (a *Args) Evaluate(ctx context.Context) (float64, error) {
	if a == nil || len(a.Arg) == 0 {
		return 0, ErrInvalidStructField
	}
	return a.Arg[0].Evaluate(ctx)
}

func (a *Args) Resolve(ctx context.Context) (Node, error) {
	if a == nil {
		return nil, nil
	}
	for _, arg := range a.Arg {
		if arg == nil {
			continue
		}
		if _, err := arg.Resolve(ctx); err != nil {
			return nil, err
		}
	}
	return a, nil
}

func (ot *OpTerm) Resolve(ctx context.Context) (Node, error) {
	if ot == nil || ot.Term == nil {
		return ot, nil
	}
	_, err := ot.Term.Resolve(ctx)
	return ot, err
}

func (t *Term) Evaluate(ctx context.Context) (float64, error) {
	trace, err := t.evaluate(ctx, &evaluator{})
	if err != nil {
		return 0, err
	}
	if trace == nil {
		return 0, nil
	}
	return trace.Value, nil
}

func (t *Term) evaluate(ctx context.Context, ev *evaluator) (*EvaluationTrace, error) {
	if t == nil {
		return nil, ErrInvalidStructField
	}
	switch {
	case t.Subexpr != nil:
		inner, err := t.Subexpr.evaluate(ctx, ev)
		if err != nil {
			return nil, err
		}
		return &EvaluationTrace{
			Expression: t.String(),
			Value:      inner.Value,
			Op:         "()",
			Children:   []*EvaluationTrace{inner},
		}, nil
	case t.Query != nil:
		return t.Query.evaluate(ctx, ev)
	case t.Number != nil:
		return &EvaluationTrace{
			Expression: t.String(),
			Value:      *t.Number,
		}, nil
	case t.Dice != nil:
		if ev.roller == nil {
			return nil, ErrContainsDice
		}
		total, rendered, err := ev.roller.Roll(ctx, t.Dice, t.Modifiers, t.GroupModifier)
		if err != nil {
			return nil, err
		}
		return &EvaluationTrace{
			Expression: t.String(),
			Value:      total,
			Rendered:   rendered,
		}, nil
	case t.Func != nil:
		return t.Func.evaluate(ctx, ev)
	default:
		return nil, ErrInvalidStructField
	}
}

func (t *Term) Resolve(ctx context.Context) (Node, error) {
	if t == nil {
		return nil, nil
	}
	if t.Subexpr != nil {
		if _, err := t.Subexpr.Resolve(ctx); err != nil {
			return nil, err
		}
	}
	if t.Query != nil {
		if _, err := t.Query.Resolve(ctx); err != nil {
			return nil, err
		}
	}
	if t.Func != nil {
		if _, err := t.Func.Resolve(ctx); err != nil {
			return nil, err
		}
	}
	return t, nil
}

func (d *Dice) Resolve(ctx context.Context) (Node, error) {
	return d, nil
}

func (m *Modifier) Resolve(ctx context.Context) (Node, error) {
	return m, nil
}

func (gm *GroupModifier) Resolve(ctx context.Context) (Node, error) {
	return gm, nil
}

// exprValue pairs an evaluated value with the trace that produced it.
type exprValue struct {
	value float64
	trace *EvaluationTrace
}

func evaluateExpressionValues(values []float64, ops []string) (float64, error) {
	vals := make([]exprValue, len(values))
	for i, value := range values {
		vals[i] = exprValue{value: value}
	}
	result, err := evaluateValues(vals, ops)
	if err != nil {
		return 0, err
	}
	return result.value, nil
}

func evaluateValues(vals []exprValue, ops []string) (exprValue, error) {
	if len(vals) == 0 {
		return exprValue{}, ErrInvalidStructField
	}
	if len(vals) != len(ops)+1 {
		return exprValue{}, ErrInvalidStructField
	}
	ops = append([]string(nil), ops...)

	// Exponentiation is right-associative.
	for i := len(ops) - 1; i >= 0; i-- {
		if opPrecedence(ops[i]) != 4 {
			continue
		}
		combined, err := evaluateOperatorAt(vals, i, ops[i])
		if err != nil {
			return exprValue{}, err
		}
		vals[i] = combined
		vals = append(vals[:i+1], vals[i+2:]...)
		ops = append(ops[:i], ops[i+1:]...)
	}

	// Multiplication, division, and modulus, then addition and subtraction,
	// then bit shifts.
	for _, precedence := range []int{3, 2, 1} {
		for i := 0; i < len(ops); {
			if opPrecedence(ops[i]) != precedence {
				i++
				continue
			}
			combined, err := evaluateOperatorAt(vals, i, ops[i])
			if err != nil {
				return exprValue{}, err
			}
			vals[i] = combined
			vals = append(vals[:i+1], vals[i+2:]...)
			ops = append(ops[:i], ops[i+1:]...)
		}
	}

	if len(vals) != 1 {
		return exprValue{}, ErrInvalidStructField
	}
	return vals[0], nil
}

func evaluateOperatorAt(vals []exprValue, i int, op string) (exprValue, error) {
	result, err := evaluateOperator(vals[i].value, op, vals[i+1].value)
	if err != nil {
		return exprValue{}, err
	}
	combined := exprValue{value: result}
	if vals[i].trace != nil && vals[i+1].trace != nil {
		left, right := vals[i].trace, vals[i+1].trace
		combined.trace = &EvaluationTrace{
			Expression: "(" + left.Expression + op + right.Expression + ")",
			Value:      result,
			Op:         op,
			Children:   []*EvaluationTrace{left, right},
		}
	}
	return combined, nil
}

func evaluateOperator(left float64, op string, right float64) (float64, error) {
	switch op {
	case "+":
		return left + right, nil
	case "-":
		return left - right, nil
	case "*":
		return left * right, nil
	case "/":
		if right == 0 {
			return 0, ErrDivisionByZero
		}
		return left / right, nil
	case "%":
		if right == 0 {
			return 0, ErrDivisionByZero
		}
		return math.Mod(left, right), nil
	case "**", "^":
		return math.Pow(left, right), nil
	case "<<":
		return float64(int64(left) << uint64(right)), nil
	case ">>":
		return float64(int64(left) >> uint64(right)), nil
	default:
		return 0, fmt.Errorf("unknown operator %q", op)
	}
}

func resolveQueryParameter(ctx context.Context, name string) (string, bool) {
	if ctx == nil {
		return "", false
	}
	if params := ctx.Value(CtxKeyParameters); params != nil {
		p, ok := params.(map[string]string)
		if !ok {
			return "", false
		}

		for k, v := range p {
			if strings.EqualFold(k, name) {
				return v, true
			}
		}
	}
	return "", false
}

func evaluateExpressionString(ctx context.Context, ev *evaluator, expression string) (*EvaluationTrace, error) {
	expression = strings.TrimSpace(expression)
	if expression == "" {
		return nil, ErrInvalidStructField
	}
	root, err := ParseString(expression, false)
	if err == nil {
		return root.trace(ctx, ev)
	}
	if value, err2 := strconv.ParseFloat(expression, 64); err2 == nil {
		return &EvaluationTrace{Expression: expression, Value: value}, nil
	}
	return nil, fmt.Errorf("unable to evaluate expression %q: %w", expression, err)
}
