package engine

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Step is a single unit of work in a workflow. Type selects a registered node
// executor; Config is passed to it verbatim (string fields support Go templates).
type Step struct {
	ID     string         `yaml:"id"`
	Type   string         `yaml:"type"`
	Config map[string]any `yaml:"config"`
}

// Workflow is a named, ordered list of steps plus initial variables.
type Workflow struct {
	Name        string         `yaml:"name"`
	Description string         `yaml:"description"`
	Vars        map[string]any `yaml:"vars"`
	Steps       []Step         `yaml:"steps"`
}

// Load reads and validates a workflow from a YAML file.
func Load(path string) (*Workflow, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read workflow: %w", err)
	}

	var wf Workflow
	if err := yaml.Unmarshal(data, &wf); err != nil {
		return nil, fmt.Errorf("parse workflow: %w", err)
	}

	if err := wf.validate(); err != nil {
		return nil, err
	}
	return &wf, nil
}

func (w *Workflow) validate() error {
	if len(w.Steps) == 0 {
		return fmt.Errorf("workflow %q has no steps", w.Name)
	}
	seen := map[string]bool{}
	for i, s := range w.Steps {
		if s.ID == "" {
			return fmt.Errorf("step %d: missing id", i)
		}
		if seen[s.ID] {
			return fmt.Errorf("duplicate step id %q", s.ID)
		}
		seen[s.ID] = true
		if s.Type == "" {
			return fmt.Errorf("step %q: missing type", s.ID)
		}
	}
	return nil
}
