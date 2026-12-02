package cmd_test

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v3"
)

// md036Pattern matches a line that markdownlint MD036 would flag as
// "emphasis used instead of a heading".  The rule triggers when:
//   - the entire paragraph is bold (**text**) or underscored (__text__), AND
//   - the inner text does NOT end with sentence-terminating punctuation
//     (., ?, !, ,, ;, :), AND
//   - the inner text does NOT contain an inline code span (`…`).
//
// Lines ending with punctuation or containing backticks are intentionally
// excluded because markdownlint treats them as inline emphasis, not headings.
var md036Pattern = regexp.MustCompile(
	`^\s*(\*\*[^*`+"`"+`]+[^*`+"`"+`.,?!,;:]\*\*|__[^_` + "`" + `]+[^_.,?!,;:]__)\s*$`,
)

// findMarkdownFiles walks root and returns all .md paths found under it.
func findMarkdownFiles(root string) []string {
	GinkgoHelper()

	var files []string

	entries, err := os.ReadDir(root)
	Expect(err).NotTo(HaveOccurred(), "docs directory must be readable")

	for _, e := range entries {
		full := filepath.Join(root, e.Name())
		if e.IsDir() {
			files = append(files, findMarkdownFiles(full)...)
		} else if strings.HasSuffix(e.Name(), ".md") {
			files = append(files, full)
		}
	}

	return files
}

// paragraphsOf returns the lines that form bold-only paragraphs in src.
// A bold-only paragraph is a non-empty line that matches md036Pattern and
// is preceded AND followed by a blank line (or the file boundary),
// which is exactly the condition markdownlint MD036 triggers on.
func paragraphsOf(src []byte) []string {
	scanner := bufio.NewScanner(strings.NewReader(string(src)))

	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	var violations []string

	for i, line := range lines {
		if !md036Pattern.MatchString(line) {
			continue
		}

		prevBlank := i == 0 || strings.TrimSpace(lines[i-1]) == ""
		nextBlank := i == len(lines)-1 || strings.TrimSpace(lines[i+1]) == ""

		if prevBlank && nextBlank {
			violations = append(violations, line)
		}
	}

	return violations
}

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

	// jscpd:ignore-start
	Describe("get-analysis-output guard condition", func() {
		It("only runs get-analysis-output when the AI step succeeded", func() {
			step := findStepByID(steps, "get-analysis-output")
			condition, _ := step["if"].(string)
			Expect(condition).To(ContainSubstring("steps.ai-linter-analysis.outcome == 'success'"),
				"get-analysis-output must guard on AI step success to avoid GITHUB_OUTPUT write errors when AI failed")
		})
	})
	// jscpd:ignore-end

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

	// jscpd:ignore-start
	Describe("get-analysis-output guard condition", func() {
		It("only runs get-analysis-output when the AI step succeeded", func() {
			step := findStepByID(steps, "get-analysis-output")
			condition, _ := step["if"].(string)
			Expect(condition).To(ContainSubstring("steps.ai-linter-analysis.outcome == 'success'"),
				"get-analysis-output must guard on AI step success")
		})
	})
	// jscpd:ignore-end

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

var _ = Describe("documentation markdown", func() {
	var docsDir string

	BeforeEach(func() {
		docsDir = filepath.Join(repoRoot(), "docs")
	})

	Describe("MD036 — no emphasis-as-heading", func() {
		// MD036 fires when a paragraph consists entirely of bold or italic text
		// (e.g. **Heading**) surrounded by blank lines.  Such paragraphs must be
		// converted to real ATX headings (## …) so the super-linter does not fail.

		It("docs directory contains at least one markdown file", func() {
			files := findMarkdownFiles(docsDir)
			Expect(files).NotTo(BeEmpty(), "expected at least one .md file under docs/")
		})

		It("no markdown file uses bold-only paragraphs as headings", func() {
			files := findMarkdownFiles(docsDir)

			for _, f := range files {
				data, err := os.ReadFile(f)
				Expect(err).NotTo(HaveOccurred(), "must be able to read %s", f)

				violations := paragraphsOf(data)
				Expect(violations).To(BeEmpty(),
					"MD036: %s uses emphasis as heading — convert bold-only paragraphs to ATX headings (e.g. ### …)", f)
			}
		})

		It("how-it-works.md uses a real heading for 'How errors propagate'", func() {
			// This is the specific paragraph that triggered the super-linter failure.
			// A regression here (reverting the heading back to bold) must be caught
			// before the change reaches CI.
			path := filepath.Join(docsDir, "explanations", "how-it-works.md")
			data, err := os.ReadFile(path)
			Expect(err).NotTo(HaveOccurred())

			content := string(data)
			Expect(content).To(ContainSubstring("### How errors propagate"),
				"'How errors propagate' must be an ATX heading, not bold emphasis")
			Expect(content).NotTo(ContainSubstring("**How errors propagate**"),
				"bold-emphasis heading '**How errors propagate**' must not appear — use a ### heading instead")
		})
	})
})
