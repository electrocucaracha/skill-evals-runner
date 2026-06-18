// Package runner export_test.go exposes unexported symbols for use by the
// external runner_test package during testing only.
package runner

import (
	"context"

	"github.com/electrocucaracha/skill-tests-runner/internal/evals"
	"go.uber.org/zap"
)

// BuildUserMessage and ReadSkillMD are the exported test aliases for the
// unexported helpers, following the standard export_test.go pattern.
var (
	BuildUserMessage = buildUserMessage
	ReadSkillMD      = readSkillMD
	RunEval          = runEval
	LoadPlugins      = loadPlugins
)

// ExecWithSession creates a handler backed by log and calls execute directly,
// bypassing the MCP request wrapper.  This allows unit tests to inject a
// MessageCreator mock without needing a live *mcp.ServerSession.
func ExecWithSession(log *zap.Logger, plugins PluginConfig, session MessageCreator, ctx context.Context, in Input) (Output, error) {
	h := &handler{log: log, plugins: plugins}
	_, out, err := h.execute(ctx, session, in)

	return out, err
}

// Compile-time signature checks so a refactor of the unexported functions
// surfaces immediately as a test compilation error.
var _ func(evals.Eval, string) string = buildUserMessage
var _ func(string) string = readSkillMD
var _ func(context.Context, MessageCreator, evals.Eval, string, string, []BeforeEachPlugin, []AfterEachPlugin) EvalResult = runEval
var _ func(PluginConfig) (loadedPlugins, error) = loadPlugins
