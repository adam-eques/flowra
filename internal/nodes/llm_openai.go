package nodes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/adam-eques/flowra/internal/engine"
)

// runOpenAI calls the OpenAI Chat Completions API over plain HTTP. Kept in its
// own file and provider so it never mixes transports with the Anthropic SDK path.
func runOpenAI(ctx context.Context, rc *engine.RunContext, cfg map[string]any) (map[string]any, error) {
	key := os.Getenv("OPENAI_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY is not set")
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
	model, err := rc.String(cfg, "model", "gpt-4o")
	if err != nil {
		return nil, err
	}

	type message struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	msgs := make([]message, 0, 2)
	if system != "" {
		msgs = append(msgs, message{Role: "system", Content: system})
	}
	msgs = append(msgs, message{Role: "user", Content: prompt})

	body, err := json.Marshal(map[string]any{
		"model":      model,
		"messages":   msgs,
		"max_tokens": engine.CfgInt(cfg, "max_tokens", 4096),
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://api.openai.com/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)

	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("openai: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("openai: status %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var parsed struct {
		Model   string `json:"model"`
		Choices []struct {
			Message      message `json:"message"`
			FinishReason string  `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("openai: decode response: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("openai: empty response")
	}

	c := parsed.Choices[0]
	return map[string]any{
		"text":          c.Message.Content,
		"model":         parsed.Model,
		"stop_reason":   c.FinishReason,
		"input_tokens":  parsed.Usage.PromptTokens,
		"output_tokens": parsed.Usage.CompletionTokens,
	}, nil
}
