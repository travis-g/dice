package ast

// contextKey is an internal custom type for request context keys.
type contextKey string

func (k contextKey) String() string {
	return "ast context value " + string(k)
}

// Context keys used during evaluation.
var (
	// CtxKeyParameters is the context key for arbitrary query parameters
	// (map[string]string) used to resolve query expressions.
	CtxKeyParameters = contextKey("parameters")

	// CtxKeyFunctions is the context key for functions to be used in the
	// request. NOTE: unimplemented.
	CtxKeyFunctions = contextKey("functions")
)
