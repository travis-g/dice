package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/ryanuber/columnize"
	"github.com/urfave/cli"
	"gopkg.in/yaml.v2"
)

// field extracts a top-level field from a given interface.
func field(i interface{}, name string) (interface{}, error) {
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

// output prints an interface based on the desired format, optionally narrowed
// to the field named by the field flag. An empty field flag prints the whole
// value.
func output(c *cli.Context, i interface{}) (string, error) {
	if name := c.String("field"); name != "" {
		return outputField(c, i, name)
	}
	return format(c, i)
}

// outputField prints a given field from a provided interface using a provided
// context's format.
func outputField(c *cli.Context, i interface{}, name string) (string, error) {
	val, err := field(i, name)
	if err != nil {
		return "", err
	}
	return format(c, val)
}

// format prints an interface based on the desired output format.
func format(c *cli.Context, i interface{}) (string, error) {
	switch f := strings.ToLower(c.String("format")); f {
	case "":
		return fmt.Sprintf("%v", i), nil
	case "table":
		if data, err := toMapStringInterface(i); err == nil {
			return toTable(data)
		}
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
	case "gv", "graphviz", "dot":
		return toGraphviz(i)
	default:
		return "", fmt.Errorf("requested format %v unhandled", f)
	}
}

const (
	// thematic separator
	delim = `🎲`
)

// generic `interface{}` to `map[string]interface{}` converter.
func toMapStringInterface(i interface{}) (map[string]interface{}, error) {
	if quick, ok := i.(map[string]interface{}); ok {
		return quick, nil
	}
	var out map[string]interface{}
	tmp, err := json.Marshal(i)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(tmp, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// generic `interface{}` to JSON string function
func toJSON(i interface{}) (string, error) {
	b, err := json.Marshal(i)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func toTable(data map[string]interface{}) (string, error) {
	props := make([]string, 0, len(data)+1)
	if len(data) > 0 {
		keys := make([]string, 0, len(data))
		for k := range data {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for _, k := range keys {
			v := data[k]

			props = append(props, fmt.Sprintf("%s %s %v", k, delim, v))
		}
	}
	str := columnOutput(props, &columnize.Config{
		Delim: delim,
	})
	return str, nil
}

func columnOutput(list []string, c *columnize.Config) string {
	if len(list) == 0 {
		return ""
	}

	if c == nil {
		c = &columnize.Config{}
	}
	if c.Glue == "" {
		c.Glue = "    "
	}
	if c.Empty == "" {
		c.Empty = "n/a"
	}

	return columnize.Format(list, c)
}

func toYaml(i interface{}) (string, error) {
	tmp, err := yaml.Marshal(i)
	if err != nil {
		return "", err
	}
	// Yaml likes a trailing newline, I don't
	return strings.TrimSpace(string(tmp)), nil
}

func toGoString(i interface{}) (string, error) {
	g, ok := i.(fmt.GoStringer)
	if !ok {
		return "", fmt.Errorf("%T does not implement fmt.GoStringer", i)
	}
	return g.GoString(), nil
}

type graphvizer interface {
	ToGraphviz() string
}

func toGraphviz(i interface{}) (string, error) {
	g, ok := i.(graphvizer)
	if !ok {
		return "", fmt.Errorf("%T does not implement ToGraphviz", i)
	}
	var b strings.Builder
	b.WriteString("digraph structs {\nnode [shape=Mrecord];\n")
	b.WriteString(g.ToGraphviz())
	b.WriteString("\n}")
	return b.String(), nil
}
