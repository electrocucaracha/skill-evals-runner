package evals_test

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/electrocucaracha/skill-tests-runner/internal/evals"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// writeEvalsJSON creates a temporary skill directory with evals/evals.json
// populated from v and returns the skill root path.
func writeEvalsJSON(v any) string {
	GinkgoHelper()

	root := GinkgoT().TempDir()
	Expect(os.MkdirAll(filepath.Join(root, "evals"), 0o755)).To(Succeed())

	data, err := json.Marshal(v)
	Expect(err).NotTo(HaveOccurred())

	Expect(os.WriteFile(filepath.Join(root, "evals", "evals.json"), data, 0o644)).To(Succeed())

	return root
}

var _ = Describe("Load", func() {
	Context("when evals.json is valid", func() {
		It("parses skill name and a single eval entry", func() {
			root := writeEvalsJSON(map[string]any{
				"skill_name": "my-skill",
				"evals": []map[string]any{
					{
						"id":              1,
						"prompt":          "What does this do?",
						"expected_output": "Explains the function.",
						"files":           []string{"src/main.go"},
						"assertions":      []string{"mentions return value"},
					},
				},
			})

			f, err := evals.Load(root)
			Expect(err).NotTo(HaveOccurred())
			Expect(f.SkillName).To(Equal("my-skill"))
			Expect(f.Evals).To(HaveLen(1))

			e := f.Evals[0]
			Expect(e.ID).To(Equal(1))
			Expect(e.Prompt).To(Equal("What does this do?"))
			Expect(e.ExpectedOutput).To(Equal("Explains the function."))
			Expect(e.Files).To(ConsistOf("src/main.go"))
			Expect(e.Assertions).To(ConsistOf("mentions return value"))
		})

		It("parses multiple eval entries", func() {
			root := writeEvalsJSON(map[string]any{
				"skill_name": "multi",
				"evals": []map[string]any{
					{"id": 1, "prompt": "prompt one"},
					{"id": 2, "prompt": "prompt two"},
					{"id": 3, "prompt": "prompt three"},
				},
			})

			f, err := evals.Load(root)
			Expect(err).NotTo(HaveOccurred())
			Expect(f.Evals).To(HaveLen(3))
		})

		It("leaves optional fields empty when omitted", func() {
			root := writeEvalsJSON(map[string]any{
				"skill_name": "minimal",
				"evals":      []map[string]any{{"id": 1, "prompt": "hello"}},
			})

			f, err := evals.Load(root)
			Expect(err).NotTo(HaveOccurred())

			e := f.Evals[0]
			Expect(e.ExpectedOutput).To(BeEmpty())
			Expect(e.Files).To(BeEmpty())
			Expect(e.Assertions).To(BeEmpty())
		})
	})

	Context("when evals.json is missing", func() {
		It("returns an error", func() {
			root := GinkgoT().TempDir() // no evals/ subdirectory

			_, err := evals.Load(root)
			Expect(err).To(HaveOccurred())
		})
	})

	Context("when the evals list is empty", func() {
		It("returns an error", func() {
			root := writeEvalsJSON(map[string]any{
				"skill_name": "empty",
				"evals":      []any{},
			})

			_, err := evals.Load(root)
			Expect(err).To(HaveOccurred())
		})
	})

	Context("when evals.json contains invalid JSON", func() {
		It("returns an error", func() {
			root := GinkgoT().TempDir()
			Expect(os.MkdirAll(filepath.Join(root, "evals"), 0o755)).To(Succeed())
			Expect(os.WriteFile(
				filepath.Join(root, "evals", "evals.json"),
				[]byte(`{bad json`),
				0o644,
			)).To(Succeed())

			_, err := evals.Load(root)
			Expect(err).To(HaveOccurred())
		})
	})
})
