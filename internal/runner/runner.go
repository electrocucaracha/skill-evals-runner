// Package runner provides the MCP tool handler that executes skill evaluations
// by issuing sampling/createMessage requests to the connected MCP client for
// each entry in the skill's evals/evals.json file.
package runner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"plugin"
	"strings"

	"github.com/electrocucaracha/skill-tests-runner/internal/evals"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/zap"
)

// BeforeAllPlugin is executed once before any eval in the suite runs.
// The plugin receives the skill name for context.
// Returning a non-nil error aborts the entire suite.
type BeforeAllPlugin interface {
	BeforeAll(ctx context.Context, skillName string) error
}

// BeforeEachPlugin is executed before every individual eval's sampling request.
// It may mutate params (e.g. inject metadata or adjust model preferences).
// Returning a non-nil error aborts that eval and skips AfterEachPlugin hooks.
type BeforeEachPlugin interface {
	BeforeEach(ctx context.Context, eval evals.Eval, params *mcp.CreateMessageParams) error
}

// AfterEachPlugin is executed after every individual eval's sampling request,
// regardless of whether the model call succeeded.  result.Error is already
// populated when the call failed.  Returning a non-nil error overwrites
// result.Error.
type AfterEachPlugin interface {
	AfterEach(ctx context.Context, eval evals.Eval, result *EvalResult) error
}

// AfterAllPlugin is executed once after all evals in the suite have run.
// It receives a pointer to the aggregated Output so it may annotate results.
// Returning a non-nil error is propagated to the caller.
type AfterAllPlugin interface {
	AfterAll(ctx context.Context, out *Output) error
}

// PluginConfig groups the four plugin lifecycle lists.  Each entry is an
// absolute or relative path to a compiled Go plugin .so file that exports a
// package-level "Plugin" symbol implementing the corresponding interface.
type PluginConfig struct {
	// BeforeAll plugins run once before the first eval executes.
	BeforeAll []string `json:"before_all,omitempty" jsonschema:"Paths to .so plugins invoked once before all evals"`
	// BeforeEach plugins run before every eval's sampling request.
	BeforeEach []string `json:"before_each,omitempty" jsonschema:"Paths to .so plugins invoked before each eval"`
	// AfterEach plugins run after every eval's sampling request.
	AfterEach []string `json:"after_each,omitempty" jsonschema:"Paths to .so plugins invoked after each eval"`
	// AfterAll plugins run once after the last eval completes.
	AfterAll []string `json:"after_all,omitempty" jsonschema:"Paths to .so plugins invoked once after all evals"`
}

// Input holds the parameters accepted by the run_skill_evals tool.
type Input struct {
	// SkillPath is the absolute or relative path to the skill directory.
	// The directory must contain an evals/evals.json file and, optionally,
	// a SKILL.md that is used as the system prompt during sampling.
	SkillPath string `json:"skill_path" jsonschema:"The path to the skill directory containing evals/evals.json"`

	// Plugins optionally configures Go plugin hooks for the four lifecycle
	// phases: BeforeAll, BeforeEach, AfterEach, and AfterAll.
	Plugins PluginConfig `json:"plugins,omitempty" jsonschema:"Optional plugin hooks for the four eval lifecycle phases"`
}

// EvalResult holds the outcome of a single eval run.
type EvalResult struct {
	ID             int      `json:"id"`
	Prompt         string   `json:"prompt"`
	ExpectedOutput string   `json:"expected_output,omitempty"`
	Assertions     []string `json:"assertions,omitempty"`
	Response       string   `json:"response,omitempty"`
	Model          string   `json:"model,omitempty"`
	StopReason     string   `json:"stop_reason,omitempty"`
	Error          string   `json:"error,omitempty"`
}

// Output holds the aggregated results of all eval runs for a skill.
type Output struct {
	SkillName string       `json:"skill_name"`
	Results   []EvalResult `json:"results"`
	Total     int          `json:"total"`
	Succeeded int          `json:"succeeded"`
	Failed    int          `json:"failed"`
}

// MessageCreator abstracts the single method of *mcp.ServerSession that is used
// during eval execution.  Exposing it as an interface makes the sampling step
// replaceable with a test double without requiring a live MCP transport.
type MessageCreator interface {
	CreateMessage(context.Context, *mcp.CreateMessageParams) (*mcp.CreateMessageResult, error)
}

// handler wraps a zap logger and implements the run_skill_evals MCP tool.
type handler struct {
	log *zap.Logger
}

// NewHandler returns an MCP tool handler function that uses log for structured
// logging.  Pass the result directly to mcp.AddTool.
func NewHandler(log *zap.Logger) func(context.Context, *mcp.CallToolRequest, Input) (*mcp.CallToolResult, Output, error) {
	h := &handler{log: log}

	return h.runSkillEvals
}

// runSkillEvals is the MCP tool handler.  It extracts the session from the
// request and delegates to execute so the core logic can be tested independently.
func (h *handler) runSkillEvals(ctx context.Context, req *mcp.CallToolRequest, in Input) (
	*mcp.CallToolResult,
	Output,
	error,
) {
	return h.execute(ctx, req.Session, in)
}

// execute contains the core logic for run_skill_evals and accepts a
// MessageCreator so it can be driven by a test double.
func (h *handler) execute(ctx context.Context, session MessageCreator, in Input) (
	*mcp.CallToolResult,
	Output,
	error,
) {
	skillPath, err := filepath.Abs(in.SkillPath)
	if err != nil {
		return nil, Output{}, fmt.Errorf("resolving skill path: %w", err)
	}

	plugs, err := loadPlugins(in.Plugins)
	if err != nil {
		return nil, Output{}, fmt.Errorf("loading plugins: %w", err)
	}

	h.log.Info("loading evals", zap.String("skill_path", skillPath))

	evalsFile, err := evals.Load(skillPath)
	if err != nil {
		return nil, Output{}, fmt.Errorf("loading evals: %w", err)
	}

	h.log.Info("running evals",
		zap.String("skill", evalsFile.SkillName),
		zap.Int("count", len(evalsFile.Evals)),
	)

	for _, p := range plugs.beforeAll {
		if err := p.BeforeAll(ctx, evalsFile.SkillName); err != nil {
			return nil, Output{}, fmt.Errorf("plugin BeforeAll: %w", err)
		}
	}

	systemPrompt := readSkillMD(skillPath)

	results := make([]EvalResult, 0, len(evalsFile.Evals))
	succeeded, failed := 0, 0

	for _, eval := range evalsFile.Evals {
		result := runEval(ctx, session, eval, systemPrompt, skillPath, plugs.beforeEach, plugs.afterEach)
		if result.Error != "" {
			failed++
			h.log.Warn("eval failed",
				zap.Int("id", eval.ID),
				zap.String("error", result.Error),
			)
		} else {
			succeeded++
			h.log.Info("eval passed",
				zap.Int("id", eval.ID),
				zap.String("model", result.Model),
				zap.String("stop_reason", result.StopReason),
			)
		}
		results = append(results, result)
	}

	h.log.Info("evals complete",
		zap.String("skill", evalsFile.SkillName),
		zap.Int("total", len(results)),
		zap.Int("succeeded", succeeded),
		zap.Int("failed", failed),
	)

	out := Output{
		SkillName: evalsFile.SkillName,
		Results:   results,
		Total:     len(results),
		Succeeded: succeeded,
		Failed:    failed,
	}

	for _, p := range plugs.afterAll {
		if err := p.AfterAll(ctx, &out); err != nil {
			return nil, out, fmt.Errorf("plugin AfterAll: %w", err)
		}
	}

	return nil, out, nil
}

// readSkillMD returns the contents of SKILL.md from skillPath.
// If the file does not exist or cannot be read, an empty string is returned
// and sampling proceeds without a system prompt.
func readSkillMD(skillPath string) string {
	data, err := os.ReadFile(filepath.Join(skillPath, "SKILL.md"))
	if err != nil {
		return ""
	}
	return string(data)
}

// loadedPlugins holds the four lifecycle slices produced by loadPlugins.
type loadedPlugins struct {
	beforeAll  []BeforeAllPlugin
	beforeEach []BeforeEachPlugin
	afterEach  []AfterEachPlugin
	afterAll   []AfterAllPlugin
}

// loadPluginGroup opens each .so path in paths, asserts the exported "Plugin"
// symbol to T, and returns the typed slice.  typeName is used only in error messages.
func loadPluginGroup[T any](paths []string, typeName string) ([]T, error) {
	result := make([]T, 0, len(paths))

	for _, p := range paths {
		plug, err := plugin.Open(p)
		if err != nil {
			return nil, fmt.Errorf("opening plugin %s: %w", p, err)
		}

		sym, err := plug.Lookup("Plugin")
		if err != nil {
			return nil, fmt.Errorf("plugin %s: missing exported 'Plugin' symbol: %w", p, err)
		}

		ep, ok := sym.(T)
		if !ok {
			return nil, fmt.Errorf("plugin %s: 'Plugin' symbol does not implement %s", p, typeName)
		}

		result = append(result, ep)
	}

	return result, nil
}

// loadPlugins loads all four plugin lifecycle groups from cfg.
// Groups with no paths produce a nil slice and are silently skipped.
func loadPlugins(cfg PluginConfig) (loadedPlugins, error) {
	var plugs loadedPlugins
	var err error

	if plugs.beforeAll, err = loadPluginGroup[BeforeAllPlugin](cfg.BeforeAll, "BeforeAllPlugin"); err != nil {
		return loadedPlugins{}, err
	}

	if plugs.beforeEach, err = loadPluginGroup[BeforeEachPlugin](cfg.BeforeEach, "BeforeEachPlugin"); err != nil {
		return loadedPlugins{}, err
	}

	if plugs.afterEach, err = loadPluginGroup[AfterEachPlugin](cfg.AfterEach, "AfterEachPlugin"); err != nil {
		return loadedPlugins{}, err
	}

	if plugs.afterAll, err = loadPluginGroup[AfterAllPlugin](cfg.AfterAll, "AfterAllPlugin"); err != nil {
		return loadedPlugins{}, err
	}

	return plugs, nil
}

// runEval issues one sampling/createMessage request for the given eval and
// returns the result. Any sampling error is captured in EvalResult.Error so
// that a single failure does not abort the remaining evals.
func runEval(
	ctx context.Context,
	session MessageCreator,
	eval evals.Eval,
	systemPrompt, skillPath string,
	beforeEach []BeforeEachPlugin,
	afterEach []AfterEachPlugin,
) EvalResult {
	result := EvalResult{
		ID:             eval.ID,
		Prompt:         eval.Prompt,
		ExpectedOutput: eval.ExpectedOutput,
		Assertions:     eval.Assertions,
	}

	params := &mcp.CreateMessageParams{
		MaxTokens:    4096,
		SystemPrompt: systemPrompt,
		Messages: []*mcp.SamplingMessage{
			{
				Role:    mcp.Role("user"),
				Content: &mcp.TextContent{Text: buildUserMessage(eval, skillPath)},
			},
		},
		ModelPreferences: &mcp.ModelPreferences{
			IntelligencePriority: 0.8,
			SpeedPriority:        0.5,
			CostPriority:         0.3,
		},
	}

	for _, p := range beforeEach {
		if err := p.BeforeEach(ctx, eval, params); err != nil {
			result.Error = fmt.Sprintf("plugin BeforeEach: %s", err)
			return result
		}
	}

	resp, err := session.CreateMessage(ctx, params)
	if err != nil {
		result.Error = err.Error()
	} else {
		result.Model = resp.Model
		result.StopReason = resp.StopReason

		if tc, ok := resp.Content.(*mcp.TextContent); ok {
			result.Response = tc.Text
		}
	}

	for _, p := range afterEach {
		if err := p.AfterEach(ctx, eval, &result); err != nil {
			result.Error = fmt.Sprintf("plugin AfterEach: %s", err)
		}
	}

	return result
}

// buildUserMessage composes the user-facing text for a sampling request.
// It combines the eval prompt with any input file paths so the model knows
// which files to work with. Expected output and assertions are intentionally
// omitted to avoid contaminating the test run.
func buildUserMessage(eval evals.Eval, skillPath string) string {
	if len(eval.Files) == 0 {
		return eval.Prompt
	}

	var sb strings.Builder
	sb.WriteString(eval.Prompt)
	sb.WriteString("\n\nInput files:\n")

	for _, f := range eval.Files {
		fmt.Fprintf(&sb, "- %s\n", filepath.Join(skillPath, f))
	}

	return sb.String()
}
