package engine

import (
	"context"
	"fmt"
	"os"
	"time"
)

// Run executes every step in order, threading results through a shared context.
// It stops at the first error and returns the partial context for inspection.
func (w *Workflow) Run(ctx context.Context) (*RunContext, error) {
	rc := NewRunContext(w.Vars)

	fmt.Fprintf(os.Stderr, "▶ flowra: running %q (%d steps)\n", w.Name, len(w.Steps))

	for _, step := range w.Steps {
		if err := ctx.Err(); err != nil {
			return rc, err
		}

		exec, ok := registry[step.Type]
		if !ok {
			return rc, fmt.Errorf("step %q: unknown node type %q", step.ID, step.Type)
		}

		start := time.Now()
		fmt.Fprintf(os.Stderr, "  → [%s] %s …\n", step.Type, step.ID)

		res, err := exec(ctx, rc, step.Config)
		if err != nil {
			return rc, fmt.Errorf("step %q (%s): %w", step.ID, step.Type, err)
		}
		if res == nil {
			res = map[string]any{}
		}
		rc.Results[step.ID] = res

		fmt.Fprintf(os.Stderr, "  ✓ [%s] %s (%s)\n", step.Type, step.ID, time.Since(start).Round(time.Millisecond))
	}

	fmt.Fprintln(os.Stderr, "✔ flowra: done")
	return rc, nil
}
