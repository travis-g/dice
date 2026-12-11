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

// field extracts a field from a given interface.
func field(i interface{}, field string) interface{} {
	var val interface{}
	if data, ok := i.(map[string]interface{}); ok {
		val = data[field]
	}
	return val
}

// output prints an interface based on the desired format.
func output(c *cli.Context, i interface{}) (string, error) {
	// TODO(travis-g): output a specific field only if c.String("field")
	data, err := toMapStringInterface(i)
	if err != nil {
		return "", err
	}
	switch format := strings.ToLower(c.String("format")); format {
	case "":
		return fmt.Sprintf("%s", i), nil
	case "table":
		return toTable(data)
	case "json":
		return toJSON(data)
	case "yaml", "yml":
		return toYaml(data)
	case "gostring":
		return toGoString(i)
	case "gv", "graphviz", "dot":
		return toGraphviz(i)
	default:
		return "", fmt.Errorf("requested format %v unhandled", format)
	}
}

// outputField prints a given field from a provided interface using a provided
// context's format.
func outputField(c *cli.Context, i interface{}, field string) (string, error) {
	data, err := toMapStringInterface(i)
	if err != nil {
		return "", err
	}
	return output(c, data[field])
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
	json.Unmarshal(tmp, &out)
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

func toYaml(data map[string]interface{}) (string, error) {
	tmp, err := yaml.Marshal(data)
	if err != nil {
		return "", err
	}
	// Yaml likes a trailing newline, I don't
	return strings.TrimSpace(string(tmp)), nil
}

func toGoString(i interface{}) (string, error) {
	return i.(fmt.GoStringer).GoString(), nil
}

type graphvizer interface {
	ToGraphviz() string
}

func toGraphviz(i interface{}) (string, error) {
	var b strings.Builder
	b.WriteString("digraph structs {\nnode [shape=Mrecord];\n")
	b.WriteString(i.(graphvizer).ToGraphviz())
	b.WriteString("\n}")
	return b.String(), nil
}
