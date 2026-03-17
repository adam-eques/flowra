package nodes

import (
	"context"
	"fmt"

	"github.com/adam-eques/flowra/internal/engine"
)

func init() {
	engine.Register("print", runPrint)
}

// runPrint writes a rendered message to stdout. Example config:
//
//	type: print
//	config:
//	  message: "{{ .summarize.text }}"
//
// Result: { message }.
func runPrint(ctx context.Context, rc *engine.RunContext, cfg map[string]any) (map[string]any, error) {
	msg, err := rc.String(cfg, "message", "")
	if err != nil {
		return nil, err
	}
	fmt.Println(msg)
	return map[string]any{"message": msg}, nil
}
