package nodes

import (
	"context"

	"github.com/adam-eques/flowra/internal/engine"
)

func init() {
	engine.Register("transform", runTransform)
}

// runTransform renders a template against the run state and stores it. Use it
// to reshape data between steps. Example config:
//
//	type: transform
//	config:
//	  template: "Subject: {{ .classify.text }} — {{ .vars.topic }}"
//
// Result: { output }.
func runTransform(ctx context.Context, rc *engine.RunContext, cfg map[string]any) (map[string]any, error) {
	out, err := rc.String(cfg, "template", "")
	if err != nil {
		return nil, err
	}
	return map[string]any{"output": out}, nil
}
