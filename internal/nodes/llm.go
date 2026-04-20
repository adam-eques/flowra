package nodes

import (
	"context"
	"fmt"

	"github.com/adam-eques/flowra/internal/engine"
)

func init() {
	engine.Register("llm", runLLM)
}

// runLLM dispatches an llm step to the configured provider. The result map
// always contains "text"; LLM-backed fields like token usage are added per
// provider. Example config:
//
//	type: llm
//	config:
//	  provider: anthropic        # anthropic (default) | openai
//	  model: claude-opus-4-8
//	  system: "You are a precise classifier."
//	  prompt: "Classify: {{ .fetch.body }}"
//	  max_tokens: 1024
//	  thinking: false            # anthropic only: adaptive extended thinking
func runLLM(ctx context.Context, rc *engine.RunContext, cfg map[string]any) (map[string]any, error) {
	provider, err := rc.String(cfg, "provider", "anthropic")
	if err != nil {
		return nil, err
	}

	switch provider {
	case "anthropic", "claude":
		return runAnthropic(ctx, rc, cfg)
	case "openai":
		return runOpenAI(ctx, rc, cfg)
	default:
		return nil, fmt.Errorf("unknown llm provider %q (use \"anthropic\" or \"openai\")", provider)
	}
}
