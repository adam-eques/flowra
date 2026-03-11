package engine

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"text/template"
)

// Executor runs a single step. cfg is the step's raw config map; the returned
// map becomes the step's result, addressable in later templates as ".<stepID>".
type Executor func(ctx context.Context, rc *RunContext, cfg map[string]any) (map[string]any, error)

var registry = map[string]Executor{}

// Register makes a node type available to workflows. Call from a node's init().
func Register(name string, e Executor) {
	if _, dup := registry[name]; dup {
		panic("flowra: duplicate node type " + name)
	}
	registry[name] = e
}

// RunContext carries variables and accumulated step results through a run.
type RunContext struct {
	Vars    map[string]any
	Results map[string]any
}

// NewRunContext creates an empty run context seeded with vars.
func NewRunContext(vars map[string]any) *RunContext {
	if vars == nil {
		vars = map[string]any{}
	}
	return &RunContext{Vars: vars, Results: map[string]any{}}
}

func (rc *RunContext) data() map[string]any {
	d := make(map[string]any, len(rc.Results)+1)
	for k, v := range rc.Results {
		d[k] = v
	}
	d["vars"] = rc.Vars
	return d
}

// Render expands Go template syntax ({{ .stepID.field }}, {{ .vars.x }}) in s
// against the current run state. Strings without "{{" are returned unchanged.
func (rc *RunContext) Render(s string) (string, error) {
	if !strings.Contains(s, "{{") {
		return s, nil
	}
	tmpl, err := template.New("flowra").Option("missingkey=error").Parse(s)
	if err != nil {
		return "", fmt.Errorf("template parse: %w", err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, rc.data()); err != nil {
		return "", fmt.Errorf("template render: %w", err)
	}
	return buf.String(), nil
}

// String returns a rendered string config value, or def if absent.
func (rc *RunContext) String(cfg map[string]any, key, def string) (string, error) {
	v, ok := cfg[key]
	if !ok {
		return def, nil
	}
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("config %q must be a string", key)
	}
	return rc.Render(s)
}

// CfgInt reads an integer config value with a default.
func CfgInt(cfg map[string]any, key string, def int) int {
	switch n := cfg[key].(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		return def
	}
}

// CfgBool reads a boolean config value with a default.
func CfgBool(cfg map[string]any, key string, def bool) bool {
	if b, ok := cfg[key].(bool); ok {
		return b
	}
	return def
}
