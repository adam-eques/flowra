# Contributing to Flowra

Thanks for your interest! Flowra is young and easy to extend — contributions of all sizes are welcome.

## Getting set up

```bash
git clone https://github.com/adam-eques/flowra
cd flowra
go mod tidy
go build -o flowra .
go test ./...
```

## Ways to contribute

- **New node types** — the highest-value contribution. A node is one file in
  [`internal/nodes/`](internal/nodes/) that calls `engine.Register("name", fn)`
  in `init()`. Use [`print.go`](internal/nodes/print.go) as the simplest template.
- **Connectors** — Slack, Discord, Postgres, S3, Google Sheets, etc.
- **Examples** — real-world workflows under [`examples/`](examples/).
- **Docs** — clarity fixes, tutorials, recipes.

## Pull requests

1. Fork and branch (`git checkout -b feat/my-node`).
2. Keep changes focused; add a test where it makes sense.
3. Run `gofmt -s -w .`, `go vet ./...`, and `go test ./...` before pushing.
4. Open a PR describing the change and the motivation.

## Node contract

An executor has this signature:

```go
func(ctx context.Context, rc *engine.RunContext, cfg map[string]any) (map[string]any, error)
```

- Read string config with `rc.String(cfg, "key", "default")` so values support templating.
- Read numbers/bools with `engine.CfgInt` / `engine.CfgBool`.
- Return a map; its fields become addressable as `{{ .<stepID>.<field> }}`.

By contributing you agree your work is licensed under the project's [MIT License](LICENSE).
