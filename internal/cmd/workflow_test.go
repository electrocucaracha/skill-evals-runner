package cmd_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v3"
)

// repoRoot returns the repository root by walking up from the test file's
// location.  It is resolved at test-run time so the suite works regardless of
// where the binary is executed from.
func repoRoot() string {
	_, file, _, ok := runtime.Caller(0)
	Expect(ok).To(BeTrue(), "runtime.Caller should succeed")

	// internal/cmd/workflow_test.go → go up two directories
	return filepath.Join(filepath.Dir(file), "..", "..")
}

// loadWorkflow reads and unmarshals a GitHub Actions workflow YAML file.
// The path is relative to the repository root.
// It also returns the raw bytes so callers can inspect inline comments that
// the YAML decoder strips.
func loadWorkflow(relPath string) (map[string]any, []byte) {
	GinkgoHelper()

	data, err := os.ReadFile(filepath.Join(repoRoot(), relPath))
	Expect(err).NotTo(HaveOccurred(), "workflow file must be readable: %s", relPath)

	var doc map[string]any
	Expect(yaml.Unmarshal(data, &doc)).To(Succeed(), "workflow file must be valid YAML: %s", relPath)

	return doc, data
}

// stepsFor returns the slice of step maps for a named job in the workflow doc.
func stepsFor(workflow map[string]any, jobName string) []map[string]any {
	GinkgoHelper()

	jobs, ok := workflow["jobs"].(map[string]any)
	Expect(ok).To(BeTrue(), "workflow must have a 'jobs' key")

	job, ok := jobs[jobName].(map[string]any)
	Expect(ok).To(BeTrue(), "job %q must exist", jobName)

	raw, ok := job["steps"].([]any)
	Expect(ok).To(BeTrue(), "job %q must have steps", jobName)

	steps := make([]map[string]any, 0, len(raw))
	for _, s := range raw {
		step, ok := s.(map[string]any)
		Expect(ok).To(BeTrue(), "each step must be a map")
		steps = append(steps, step)
	}

	return steps
}

// findStepByID returns the step map whose "id" field equals id, or fails the
// test if no such step exists.
func findStepByID(steps []map[string]any, id string) map[string]any {
	GinkgoHelper()

	for _, s := range steps {
		if s["id"] == id {
			return s
		}
	}
	Fail("step with id=" + id + " not found")

	return nil
}

// findStepByUsePrefix returns the first step whose "uses" value has the given
// prefix, or fails the test.
func findStepByUsePrefix(steps []map[string]any, prefix string) map[string]any {
	GinkgoHelper()

	for _, s := range steps {
		uses, _ := s["uses"].(string)
		if strings.HasPrefix(uses, prefix) {
			return s
		}
	}
	Fail("no step with uses prefix " + prefix + " found")

	return nil
}

// --- Tests ------------------------------------------------------------------

var _ = Describe("linter workflow", func() {
	var (
		steps []map[string]any
		raw   []byte
	)

	BeforeEach(func() {
		var workflow map[string]any
		workflow, raw = loadWorkflow(".github/workflows/linter.yml")
		steps = stepsFor(workflow, "check-super-linter")
	})

	Describe("super-linter action version", func() {
		It("uses super-linter/super-linter at v9 or later", func() {
			// The pinning convention appends a comment with the version tag after
			// the commit SHA, e.g.:
			//   uses: super-linter/super-linter@<sha> # 9.0.0
			// YAML parsers strip comments, so we scan the raw file bytes instead.
			content := string(raw)
			Expect(content).To(MatchRegexp(`super-linter/super-linter@[0-9a-f]+ # 9\.`),
				"super-linter must be pinned to a v9.x release; found a different version in the workflow file")
		})
	})

	Describe("git-diff-action error resilience", func() {
		It("sets continue-on-error on the git-diff step so a missing HEAD^ does not abort error reporting", func() {
			step := findStepByUsePrefix(steps, "GrantBirki/git-diff-action@")
			Expect(step["continue-on-error"]).To(BeTrue(),
				"git-diff-action must have continue-on-error: true so a shallow-clone failure cannot mask linter errors")
		})
	})

	Describe("ai-inference error resilience", func() {
		It("sets continue-on-error on the AI analysis step so a model error does not abort issue creation", func() {
			step := findStepByID(steps, "ai-linter-analysis")
			Expect(step["continue-on-error"]).To(BeTrue(),
				"ai-inference step must have continue-on-error: true so token-limit errors do not block the issue reporter")
		})
	})

	Describe("get-analysis-output guard condition", func() {
		It("only runs get-analysis-output when the AI step succeeded", func() {
			step := findStepByID(steps, "get-analysis-output")
			condition, _ := step["if"].(string)
			Expect(condition).To(ContainSubstring("steps.ai-linter-analysis.outcome == 'success'"),
				"get-analysis-output must guard on AI step success to avoid GITHUB_OUTPUT write errors when AI failed")
		})
	})

	Describe("failed-build-issue-action", func() {
		It("uses drivendataorg fork which is maintained on Node.js 24", func() {
			step := findStepByUsePrefix(steps, "drivendataorg/failed-build-issue-action@")
			Expect(step["uses"]).NotTo(BeNil(), "must use drivendataorg/failed-build-issue-action, not the deprecated jayqi fork")
		})

		It("does not reference the deprecated jayqi fork", func() {
			for _, s := range steps {
				uses, _ := s["uses"].(string)
				Expect(uses).NotTo(HavePrefix("jayqi/failed-build-issue-action"),
					"jayqi/failed-build-issue-action is deprecated and runs on Node.js 20 which is EOL on GitHub Actions")
			}
		})
	})
})

var _ = Describe("verifiers workflow", func() {
	var (
		steps []map[string]any
	)

	BeforeEach(func() {
		workflow, _ := loadWorkflow(".github/workflows/verifiers.yml")
		steps = stepsFor(workflow, "check-golangci")
	})

	Describe("ai-inference error resilience", func() {
		It("sets continue-on-error on the AI analysis step", func() {
			step := findStepByID(steps, "ai-linter-analysis")
			Expect(step["continue-on-error"]).To(BeTrue(),
				"ai-inference step must have continue-on-error: true")
		})
	})

	Describe("get-analysis-output guard condition", func() {
		It("only runs get-analysis-output when the AI step succeeded", func() {
			step := findStepByID(steps, "get-analysis-output")
			condition, _ := step["if"].(string)
			Expect(condition).To(ContainSubstring("steps.ai-linter-analysis.outcome == 'success'"),
				"get-analysis-output must guard on AI step success")
		})
	})

	Describe("failed-build-issue-action", func() {
		It("uses drivendataorg fork in check-golangci job", func() {
			step := findStepByUsePrefix(steps, "drivendataorg/failed-build-issue-action@")
			Expect(step["uses"]).NotTo(BeNil(), "must use drivendataorg/failed-build-issue-action")
		})

		It("does not reference the deprecated jayqi fork", func() {
			for _, s := range steps {
				uses, _ := s["uses"].(string)
				Expect(uses).NotTo(HavePrefix("jayqi/failed-build-issue-action"),
					"jayqi/failed-build-issue-action is deprecated")
			}
		})
	})
})
