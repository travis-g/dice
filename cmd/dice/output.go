package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"gopkg.in/yaml.v2"
)

// field extracts a top-level field from a given interface.
func field(i any, name string) (any, error) {
	data, err := toMapStringInterface(i)
	if err != nil {
		return nil, err
	}
	val, ok := data[name]
	if !ok {
		return nil, fmt.Errorf("field %q not found", name)
	}
	return val, nil
}

// output formats an interface based on the desired format, optionally narrowed
// to the field named by the field flag. An empty field flag formats the whole
// value.
func output(o options, i any) (string, error) {
	if name := o.field; name != "" {
		return outputField(o, i, name)
	}
	return format(o, i)
}

// outputField formats a given field from a provided interface using a provided
// context's format.
func outputField(o options, i any, name string) (string, error) {
	val, err := field(i, name)
	if err != nil {
		return "", err
	}
	return format(o, val)
}

// format renders an interface in the desired output format.
func format(o options, i any) (string, error) {
	switch f := strings.ToLower(o.format); f {
	case "":
		return fmt.Sprintf("%v", i), nil
	case "json":
		if data, err := toMapStringInterface(i); err == nil {
			return toJSON(data)
		}
		return toJSON(i)
	case "yaml", "yml":
		if data, err := toMapStringInterface(i); err == nil {
			return toYaml(data)
		}
		return toYaml(i)
	case "gostring":
		return toGoString(i)
	default:
		return "", fmt.Errorf("requested format %q unhandled", f)
	}
}

// toMapStringInterface converts a value to a map[string]any via its JSON
// representation.
func toMapStringInterface(i any) (map[string]any, error) {
	if quick, ok := i.(map[string]any); ok {
		return quick, nil
	}
	var out map[string]any
	tmp, err := json.Marshal(i)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(tmp, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// toJSON converts a value to its JSON string representation.
func toJSON(i any) (string, error) {
	b, err := json.Marshal(i)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// toYaml converts a value to its YAML string representation, trimming the
// trailing newline YAML adds.
func toYaml(i any) (string, error) {
	tmp, err := yaml.Marshal(i)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(tmp)), nil
}

// toGoString renders a value through its fmt.GoStringer implementation.
func toGoString(i any) (string, error) {
	g, ok := i.(fmt.GoStringer)
	if !ok {
		return "", fmt.Errorf("gostring: %T does not implement fmt.GoStringer", i)
	}
	return g.GoString(), nil
}
