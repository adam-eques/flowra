package engine

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestRenderResolvesStepsAndVars(t *testing.T) {
	rc := NewRunContext(map[string]any{"topic": "AI agents"})
	rc.Results["fetch"] = map[string]any{"body": "hello"}

	got, err := rc.Render("{{ .fetch.body }} about {{ .vars.topic }}")
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if want := "hello about AI agents"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRenderMissingKeyErrors(t *testing.T) {
	rc := NewRunContext(nil)
	if _, err := rc.Render("{{ .nope.field }}"); err == nil {
		t.Fatal("expected error for missing key, got nil")
	}
}

func TestCfgHelpers(t *testing.T) {
	cfg := map[string]any{"n": float64(7), "flag": true}
	if got := CfgInt(cfg, "n", 1); got != 7 {
		t.Fatalf("CfgInt: got %d, want 7", got)
	}
	if got := CfgInt(cfg, "missing", 3); got != 3 {
		t.Fatalf("CfgInt default: got %d, want 3", got)
	}
	if !CfgBool(cfg, "flag", false) {
		t.Fatal("CfgBool: got false, want true")
	}
}

func TestLoadAndRun(t *testing.T) {
	// A registered no-op-ish step ("print" is registered by the nodes package,
	// but engine tests must not import nodes — register a local one instead).
	Register("noop_test", func(ctx context.Context, rc *RunContext, cfg map[string]any) (map[string]any, error) {
		v, _ := rc.String(cfg, "value", "")
		return map[string]any{"value": v}, nil
	})

	dir := t.TempDir()
	path := filepath.Join(dir, "wf.yaml")
	yaml := `
name: test
steps:
  - id: a
    type: noop_test
    config:
      value: "{{ .vars.x }}"
`
	if err := os.WriteFile(path, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}

	wf, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	wf.Vars = map[string]any{"x": "ok"}

	rc, err := wf.Run(context.Background())
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	res := rc.Results["a"].(map[string]any)
	if res["value"] != "ok" {
		t.Fatalf("step result: got %v, want ok", res["value"])
	}
}
