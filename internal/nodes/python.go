package nodes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/adam-eques/flowra/internal/engine"
)

func init() {
	engine.Register("python", runPython)
}

// runPython shells out to Python for data-processing / ML glue. The step's
// input is passed as JSON on stdin; whatever the script prints to stdout is
// captured (parsed as JSON when possible). Example config:
//
//	type: python
//	config:
//	  python: python3            # interpreter (default: python on Windows, python3 elsewhere)
//	  file: ./scripts/clean.py   # OR inline `code:`
//	  input: "{{ .fetch.body }}" # optional; defaults to the whole run state
//
// Result: { output, stdout }.
func runPython(ctx context.Context, rc *engine.RunContext, cfg map[string]any) (map[string]any, error) {
	interp, err := rc.String(cfg, "python", defaultPython())
	if err != nil {
		return nil, err
	}

	var cmd *exec.Cmd
	if file, _ := rc.String(cfg, "file", ""); file != "" {
		cmd = exec.CommandContext(ctx, interp, file)
	} else if code, _ := rc.String(cfg, "code", ""); code != "" {
		cmd = exec.CommandContext(ctx, interp, "-c", code)
	} else {
		return nil, fmt.Errorf("python node requires \"file\" or \"code\"")
	}

	// Build stdin payload: an explicit "input" field, or the full run state.
	var payload any
	if rawIn, ok := cfg["input"]; ok {
		if s, ok := rawIn.(string); ok {
			rendered, err := rc.Render(s)
			if err != nil {
				return nil, err
			}
			payload = rendered
		} else {
			payload = rawIn
		}
	} else {
		payload = map[string]any{"vars": rc.Vars, "results": rc.Results}
	}
	stdin, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	cmd.Stdin = bytes.NewReader(stdin)
	cmd.Env = os.Environ()
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("python: %w: %s", err, strings.TrimSpace(stderr.String()))
	}

	raw := strings.TrimSpace(stdout.String())
	result := map[string]any{"stdout": raw}

	var parsed any
	if raw != "" && json.Unmarshal([]byte(raw), &parsed) == nil {
		result["output"] = parsed
	} else {
		result["output"] = raw
	}
	return result, nil
}

func defaultPython() string {
	if runtime.GOOS == "windows" {
		return "python"
	}
	return "python3"
}
