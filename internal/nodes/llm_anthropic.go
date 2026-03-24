package nodes

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/adam-eques/flowra/internal/engine"
	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

// runAnthropic calls the Anthropic Messages API via the official Go SDK.
// Defaults to Claude Opus 4.8; set "thinking: true" to enable adaptive
// extended thinking for harder reasoning steps.
func runAnthropic(ctx context.Context, rc *engine.RunContext, cfg map[string]any) (map[string]any, error) {
	key := os.Getenv("ANTHROPIC_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("ANTHROPIC_API_KEY is not set")
	}

	prompt, err := rc.String(cfg, "prompt", "")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(prompt) == "" {
		return nil, fmt.Errorf("llm node requires a non-empty \"prompt\"")
	}
	system, err := rc.String(cfg, "system", "")
	if err != nil {
		return nil, err
	}
	model, err := rc.String(cfg, "model", string(anthropic.ModelClaudeOpus4_8))
	if err != nil {
		return nil, err
	}

	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: int64(engine.CfgInt(cfg, "max_tokens", 4096)),
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
	}
	if system != "" {
		params.System = []anthropic.TextBlockParam{{Text: system}}
	}
	if engine.CfgBool(cfg, "thinking", false) {
		params.Thinking = anthropic.ThinkingConfigParamUnion{
			OfAdaptive: &anthropic.ThinkingConfigAdaptiveParam{},
		}
	}

	client := anthropic.NewClient(option.WithAPIKey(key))
	resp, err := client.Messages.New(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("anthropic: %w", err)
	}

	var text strings.Builder
	for _, block := range resp.Content {
		if t, ok := block.AsAny().(anthropic.TextBlock); ok {
			text.WriteString(t.Text)
		}
	}

	return map[string]any{
		"text":          text.String(),
		"model":         string(resp.Model),
		"stop_reason":   string(resp.StopReason),
		"input_tokens":  resp.Usage.InputTokens,
		"output_tokens": resp.Usage.OutputTokens,
	}, nil
}
