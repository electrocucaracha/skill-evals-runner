// Package evals provides types and utilities for loading skill evaluation
// definitions from the evals/evals.json format used by agentskills.io.
package evals

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Eval represents a single test case defined in an evals.json file.
// Each eval has a human-readable prompt, a description of the expected
// output, optional input files, and optional verifiable assertions.
type Eval struct {
	ID             int      `json:"id"`
	Prompt         string   `json:"prompt"`
	ExpectedOutput string   `json:"expected_output"`
	Files          []string `json:"files,omitempty"`
	Assertions     []string `json:"assertions,omitempty"`
}

// File represents the top-level structure of an evals/evals.json file.
type File struct {
	SkillName string `json:"skill_name"`
	Evals     []Eval `json:"evals"`
}

// Load reads and parses the evals/evals.json file inside skillPath.
// It returns an error if the file is missing or malformed.
func Load(skillPath string) (*File, error) {
	evalsPath := filepath.Join(skillPath, "evals", "evals.json")

	data, err := os.ReadFile(evalsPath)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", evalsPath, err)
	}

	var f File
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", evalsPath, err)
	}

	if len(f.Evals) == 0 {
		return nil, fmt.Errorf("%s: no eval entries found", evalsPath)
	}

	return &f, nil
}
