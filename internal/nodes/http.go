package nodes

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/adam-eques/flowra/internal/engine"
)

func init() {
	engine.Register("http", runHTTP)
}

// runHTTP performs an HTTP request. Example config:
//
//	type: http
//	config:
//	  method: GET                # default GET
//	  url: "https://api.example.com/items/{{ .vars.id }}"
//	  headers:
//	    Authorization: "Bearer {{ .vars.token }}"
//	  body: '{"q": "{{ .vars.query }}"}'
//
// Result: { status, body }.
func runHTTP(ctx context.Context, rc *engine.RunContext, cfg map[string]any) (map[string]any, error) {
	method, err := rc.String(cfg, "method", http.MethodGet)
	if err != nil {
		return nil, err
	}
	url, err := rc.String(cfg, "url", "")
	if err != nil {
		return nil, err
	}
	if url == "" {
		return nil, fmt.Errorf("http node requires a \"url\"")
	}
	bodyStr, err := rc.String(cfg, "body", "")
	if err != nil {
		return nil, err
	}

	var bodyReader io.Reader
	if bodyStr != "" {
		bodyReader = strings.NewReader(bodyStr)
	}

	req, err := http.NewRequestWithContext(ctx, strings.ToUpper(method), url, bodyReader)
	if err != nil {
		return nil, err
	}

	if hdrs, ok := cfg["headers"].(map[string]any); ok {
		for k, v := range hdrs {
			val, err := rc.Render(fmt.Sprint(v))
			if err != nil {
				return nil, fmt.Errorf("header %q: %w", k, err)
			}
			req.Header.Set(k, val)
		}
	}

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20)) // 10 MiB cap
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"status": resp.StatusCode,
		"body":   string(raw),
	}, nil
}
