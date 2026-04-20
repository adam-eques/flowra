// Command flowra runs AI-native automation workflows defined in YAML.
//
// Flowra is a code-first, self-hostable workflow automation engine: define a
// pipeline of steps (LLM calls, HTTP requests, data transforms, Python nodes)
// as a single YAML file and run it as one binary — an open-source, developer-first
// alternative to n8n/Zapier/Make for AI workflows.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/adam-eques/flowra/internal/engine"

	// Side-effect import: registers all built-in node types with the engine.
	_ "github.com/adam-eques/flowra/internal/nodes"
)

// Version is the released version, overridable at build time with
// -ldflags "-X main.Version=...".
var Version = "0.1.0"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "flowra: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		usage()
		return nil
	}

	switch args[0] {
	case "run":
		return cmdRun(args[1:])
	case "version", "--version", "-v":
		fmt.Printf("flowra %s\n", Version)
		return nil
	case "help", "--help", "-h":
		usage()
		return nil
	default:
		usage()
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func cmdRun(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: flowra run <workflow.yaml> [--set key=value ...]")
	}

	path := args[0]
	overrides := map[string]any{}
	for _, a := range args[1:] {
		if a == "--set" {
			continue
		}
		a = strings.TrimPrefix(a, "--set=")
		if k, v, ok := strings.Cut(a, "="); ok {
			overrides[k] = v
		}
	}

	wf, err := engine.Load(path)
	if err != nil {
		return err
	}
	for k, v := range overrides {
		if wf.Vars == nil {
			wf.Vars = map[string]any{}
		}
		wf.Vars[k] = v
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	_, err = wf.Run(ctx)
	return err
}

func usage() {
	fmt.Print(`flowra — AI-native workflow automation engine

Usage:
  flowra run <workflow.yaml> [--set key=value ...]   Run a workflow
  flowra version                                     Print version
  flowra help                                        Show this help

Environment:
  ANTHROPIC_API_KEY   API key for Anthropic Claude llm nodes
  OPENAI_API_KEY      API key for OpenAI llm nodes

Docs: https://github.com/adam-eques/flowra
`)
}
