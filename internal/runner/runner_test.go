package runner_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/electrocucaracha/skill-tests-runner/internal/evals"
	"github.com/electrocucaracha/skill-tests-runner/internal/runner"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/zap"
)

// mockSession is a test double for runner.MessageCreator.
type mockSession struct {
	result *mcp.CreateMessageResult
	err    error
}

func (m *mockSession) CreateMessage(_ context.Context, _ *mcp.CreateMessageParams) (*mcp.CreateMessageResult, error) {
	return m.result, m.err
}

// mockBeforeEachPlugin is a test double for runner.BeforeEachPlugin.
type mockBeforeEachPlugin struct {
	err error
}

func (m *mockBeforeEachPlugin) BeforeEach(_ context.Context, _ evals.Eval, _ *mcp.CreateMessageParams) error {
	return m.err
}

// mockAfterEachPlugin is a test double for runner.AfterEachPlugin.
type mockAfterEachPlugin struct {
	err error
}

func (m *mockAfterEachPlugin) AfterEach(_ context.Context, _ evals.Eval, _ *runner.EvalResult) error {
	return m.err
}

// writeEvalsJSON writes a minimal evals.json into dir/evals/evals.json.
func writeEvalsJSON(dir string, content any) {
	evalsDir := filepath.Join(dir, "evals")
	Expect(os.MkdirAll(evalsDir, 0o755)).To(Succeed())

	data, err := json.Marshal(content)
	Expect(err).NotTo(HaveOccurred())
	Expect(os.WriteFile(filepath.Join(evalsDir, "evals.json"), data, 0o644)).To(Succeed())
}

var _ = Describe("buildUserMessage", func() {
	Context("when the eval has no files", func() {
		It("returns the prompt unchanged", func() {
			eval := evals.Eval{ID: 1, Prompt: "What does this do?"}

			Expect(runner.BuildUserMessage(eval, "/some/skill")).To(Equal(eval.Prompt))
		})

		It("returns the prompt unchanged for an empty files slice", func() {
			eval := evals.Eval{ID: 1, Prompt: "Explain this.", Files: []string{}}

			Expect(runner.BuildUserMessage(eval, "/skill")).To(Equal(eval.Prompt))
		})
	})

	Context("when the eval has files", func() {
		It("appends an Input files section with resolved paths", func() {
			eval := evals.Eval{
				ID:     1,
				Prompt: "Review the code.",
				Files:  []string{"src/main.go", "src/util.go"},
			}
			skillPath := "/skills/my-skill"

			msg := runner.BuildUserMessage(eval, skillPath)

			Expect(msg).To(HavePrefix(eval.Prompt))
			Expect(msg).To(ContainSubstring("Input files:"))
			Expect(msg).To(ContainSubstring(filepath.Join(skillPath, "src/main.go")))
			Expect(msg).To(ContainSubstring(filepath.Join(skillPath, "src/util.go")))
		})

		It("includes every file on its own bullet line", func() {
			eval := evals.Eval{
				ID:     1,
				Prompt: "Review.",
				Files:  []string{"a.go", "b.go", "c.go"},
			}

			msg := runner.BuildUserMessage(eval, "/skill")

			bulletLines := 0
			for _, l := range strings.Split(msg, "\n") {
				if strings.HasPrefix(l, "- ") {
					bulletLines++
				}
			}
			Expect(bulletLines).To(Equal(3))
		})
	})
})

var _ = Describe("readSkillMD", func() {
	DescribeTable("reading SKILL.md",
		func(content string, writeFile bool) {
			root := GinkgoT().TempDir()

			if writeFile {
				Expect(os.WriteFile(
					filepath.Join(root, "SKILL.md"),
					[]byte(content),
					0o644,
				)).To(Succeed())
			}

			Expect(runner.ReadSkillMD(root)).To(Equal(content))
		},
		Entry("returns contents when SKILL.md is present",
			"# My Skill\nDoes something useful.", true),
		Entry("returns empty string when SKILL.md is absent",
			"", false),
		Entry("returns empty string when SKILL.md is empty",
			"", true),
	)
})

var _ = Describe("Output", func() {
	DescribeTable("aggregate counts",
		func(results []runner.EvalResult, wantTotal, wantSucceeded, wantFailed int) {
			succeeded, failed := 0, 0
			for _, r := range results {
				if r.Error != "" {
					failed++
				} else {
					succeeded++
				}
			}

			out := runner.Output{
				SkillName: "test-skill",
				Results:   results,
				Total:     len(results),
				Succeeded: succeeded,
				Failed:    failed,
			}

			Expect(out.Total).To(Equal(wantTotal))
			Expect(out.Succeeded).To(Equal(wantSucceeded))
			Expect(out.Failed).To(Equal(wantFailed))
		},
		Entry("mixed results — 2 succeeded, 1 failed",
			[]runner.EvalResult{
				{ID: 1, Response: "ok"},
				{ID: 2, Error: "sampling failed"},
				{ID: 3, Response: "ok"},
			}, 3, 2, 1),
		Entry("all succeeded",
			[]runner.EvalResult{
				{ID: 1, Response: "ok"},
				{ID: 2, Response: "ok"},
			}, 2, 2, 0),
		Entry("all failed",
			[]runner.EvalResult{
				{ID: 1, Error: "err one"},
				{ID: 2, Error: "err two"},
			}, 2, 0, 2),
	)
})

var _ = Describe("NewHandler", func() {
	It("returns a non-nil handler function", func() {
		Expect(runner.NewHandler(zap.NewNop(), runner.PluginConfig{})).NotTo(BeNil())
	})
})

var _ = Describe("ExecWithSession", func() {
	var (
		log      *zap.Logger
		ctx      context.Context
		skillDir string
	)

	BeforeEach(func() {
		log = zap.NewNop()
		ctx = context.Background()
		skillDir = GinkgoT().TempDir()
	})

	Context("when the skill path does not contain evals", func() {
		It("returns an error when evals.json is missing", func() {
			_, err := runner.ExecWithSession(log, runner.PluginConfig{}, nil, ctx, runner.Input{SkillPath: skillDir})
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("loading evals"))
		})
	})

	Context("when the session returns a successful response", func() {
		It("records the model, stop reason, and text response", func() {
			writeEvalsJSON(skillDir, map[string]any{
				"skill_name": "my-skill",
				"evals": []any{
					map[string]any{"id": 1, "prompt": "What is Go?", "expected_output": "a compiled language"},
				},
			})

			// jscpd:ignore-start
			sess := &mockSession{
				result: &mcp.CreateMessageResult{
					Model:      "claude-3-5-sonnet",
					StopReason: "endTurn",
					Content:    &mcp.TextContent{Text: "Go is a compiled language."},
				},
			}

			out, err := runner.ExecWithSession(log, runner.PluginConfig{}, sess, ctx, runner.Input{SkillPath: skillDir})

			Expect(err).NotTo(HaveOccurred())
			Expect(out.Total).To(Equal(1))
			Expect(out.Succeeded).To(Equal(1))
			Expect(out.Failed).To(Equal(0))
			Expect(out.Results[0].Model).To(Equal("claude-3-5-sonnet"))
			Expect(out.Results[0].StopReason).To(Equal("endTurn"))
			Expect(out.Results[0].Response).To(Equal("Go is a compiled language."))
			Expect(out.Results[0].Error).To(BeEmpty())
			// jscpd:ignore-end
		})
	})

	Context("when the session returns an error", func() {
		It("records the error and counts the eval as failed", func() {
			writeEvalsJSON(skillDir, map[string]any{
				"skill_name": "my-skill",
				"evals": []any{
					map[string]any{"id": 1, "prompt": "What is Go?"},
				},
			})

			sess := &mockSession{err: errors.New("sampling unavailable")}

			// jscpd:ignore-start
			out, err := runner.ExecWithSession(log, runner.PluginConfig{}, sess, ctx, runner.Input{SkillPath: skillDir})

			Expect(err).NotTo(HaveOccurred())
			Expect(out.Total).To(Equal(1))
			Expect(out.Succeeded).To(Equal(0))
			Expect(out.Failed).To(Equal(1))
			// jscpd:ignore-end
			Expect(out.Results[0].Error).To(ContainSubstring("sampling unavailable"))
		})
	})

	Context("when the response content is not TextContent", func() {
		It("leaves the response field empty", func() {
			writeEvalsJSON(skillDir, map[string]any{
				"skill_name": "my-skill",
				"evals": []any{
					map[string]any{"id": 1, "prompt": "Summarise"},
				},
			})

			// jscpd:ignore-start
			sess := &mockSession{
				result: &mcp.CreateMessageResult{
					Model:      "claude-3-5-sonnet",
					StopReason: "endTurn",
					Content:    &mcp.ImageContent{Data: []byte("base64data"), MIMEType: "image/png"},
				},
			}

			out, err := runner.ExecWithSession(log, runner.PluginConfig{}, sess, ctx, runner.Input{SkillPath: skillDir})

			Expect(err).NotTo(HaveOccurred())
			Expect(out.Results[0].Response).To(BeEmpty())
			Expect(out.Results[0].Error).To(BeEmpty())
			// jscpd:ignore-end
		})
	})
})

var _ = Describe("LoadPlugins", func() {
	Context("when plugin paths are empty", func() {
		It("succeeds and returns no error", func() {
			_, err := runner.LoadPlugins(runner.PluginConfig{})
			Expect(err).NotTo(HaveOccurred())
		})
	})

	// jscpd:ignore-start
	Context("when a before_all plugin path does not exist", func() {
		It("returns an error containing the plugin path", func() {
			cfg := runner.PluginConfig{BeforeAll: []string{"/no/such/plugin.so"}}
			_, err := runner.LoadPlugins(cfg)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("/no/such/plugin.so"))
		})
	})

	Context("when a before_each plugin path does not exist", func() {
		It("returns an error containing the plugin path", func() {
			cfg := runner.PluginConfig{BeforeEach: []string{"/no/such/plugin.so"}}
			_, err := runner.LoadPlugins(cfg)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("/no/such/plugin.so"))
		})
	})

	Context("when an after_each plugin path does not exist", func() {
		It("returns an error containing the plugin path", func() {
			cfg := runner.PluginConfig{AfterEach: []string{"/no/such/plugin.so"}}
			_, err := runner.LoadPlugins(cfg)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("/no/such/plugin.so"))
		})
	})

	Context("when an after_all plugin path does not exist", func() {
		It("returns an error containing the plugin path", func() {
			cfg := runner.PluginConfig{AfterAll: []string{"/no/such/plugin.so"}}
			_, err := runner.LoadPlugins(cfg)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("/no/such/plugin.so"))
		})
	})
	// jscpd:ignore-end
})

var _ = Describe("RunEval", func() {
	var ctx context.Context

	BeforeEach(func() {
		ctx = context.Background()
	})

	Context("when the session returns a text response", func() {
		It("populates Model, StopReason, and Response", func() {
			eval := evals.Eval{ID: 42, Prompt: "Hello", ExpectedOutput: "Hi", Assertions: []string{"greet"}}
			sess := &mockSession{
				result: &mcp.CreateMessageResult{
					Model:      "gpt-4o",
					StopReason: "stop",
					Content:    &mcp.TextContent{Text: "Hi there"},
				},
			}

			result := runner.RunEval(ctx, sess, eval, "system prompt", "/skill", nil, nil)

			Expect(result.ID).To(Equal(42))
			Expect(result.Prompt).To(Equal("Hello"))
			Expect(result.ExpectedOutput).To(Equal("Hi"))
			Expect(result.Assertions).To(ConsistOf("greet"))
			Expect(result.Model).To(Equal("gpt-4o"))
			Expect(result.StopReason).To(Equal("stop"))
			Expect(result.Response).To(Equal("Hi there"))
			Expect(result.Error).To(BeEmpty())
		})
	})

	Context("when the session returns an error", func() {
		It("sets the Error field and leaves Response empty", func() {
			eval := evals.Eval{ID: 1, Prompt: "ping"}
			sess := &mockSession{err: errors.New("connection refused")}

			result := runner.RunEval(ctx, sess, eval, "", "/skill", nil, nil)

			Expect(result.Error).To(ContainSubstring("connection refused"))
			Expect(result.Response).To(BeEmpty())
		})
	})

	Context("when the response content is not TextContent", func() {
		It("leaves Response empty without error", func() {
			eval := evals.Eval{ID: 1, Prompt: "draw something"}
			sess := &mockSession{
				result: &mcp.CreateMessageResult{
					Model:   "dall-e",
					Content: &mcp.ImageContent{Data: []byte("img"), MIMEType: "image/png"},
				},
			}

			result := runner.RunEval(ctx, sess, eval, "", "/skill", nil, nil)

			Expect(result.Response).To(BeEmpty())
			Expect(result.Error).To(BeEmpty())
		})
	})

	Context("when a BeforeEach plugin returns an error", func() {
		It("sets Error to the plugin error and skips the sampling request", func() {
			eval := evals.Eval{ID: 5, Prompt: "do something"}
			sess := &mockSession{
				result: &mcp.CreateMessageResult{
					Model:      "gpt-4o",
					StopReason: "stop",
					Content:    &mcp.TextContent{Text: "result"},
				},
			}
			plug := &mockBeforeEachPlugin{err: errors.New("before-each failed")}

			result := runner.RunEval(ctx, sess, eval, "", "/skill", []runner.BeforeEachPlugin{plug}, nil)

			Expect(result.Error).To(ContainSubstring("plugin BeforeEach"))
			Expect(result.Error).To(ContainSubstring("before-each failed"))
			// Sampling must have been skipped: Response is empty.
			Expect(result.Response).To(BeEmpty())
		})
	})

	Context("when an AfterEach plugin returns an error", func() {
		It("overwrites the result.Error with the plugin error", func() {
			eval := evals.Eval{ID: 6, Prompt: "another task"}
			sess := &mockSession{
				result: &mcp.CreateMessageResult{
					Model:      "gpt-4o",
					StopReason: "stop",
					Content:    &mcp.TextContent{Text: "some response"},
				},
			}
			plug := &mockAfterEachPlugin{err: errors.New("after-each failed")}

			result := runner.RunEval(ctx, sess, eval, "", "/skill", nil, []runner.AfterEachPlugin{plug})

			Expect(result.Error).To(ContainSubstring("plugin AfterEach"))
			Expect(result.Error).To(ContainSubstring("after-each failed"))
		})
	})

	Context("when a BeforeEach plugin succeeds", func() {
		It("proceeds to sampling and returns the model response", func() {
			eval := evals.Eval{ID: 7, Prompt: "translate this"}
			sess := &mockSession{
				result: &mcp.CreateMessageResult{
					Model:      "claude-3",
					StopReason: "endTurn",
					Content:    &mcp.TextContent{Text: "translated text"},
				},
			}
			plug := &mockBeforeEachPlugin{err: nil}

			result := runner.RunEval(ctx, sess, eval, "sys", "/skill", []runner.BeforeEachPlugin{plug}, nil)

			Expect(result.Error).To(BeEmpty())
			Expect(result.Response).To(Equal("translated text"))
			Expect(result.Model).To(Equal("claude-3"))
		})
	})
})
