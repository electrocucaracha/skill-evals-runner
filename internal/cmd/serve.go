package cmd

import (
	"context"

	"github.com/electrocucaracha/skill-tests-runner/internal/runner"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

func newServeCmd(log *zap.Logger) *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Start the MCP server on stdio",
		Long: `Start the skill-tests-runner MCP server.
The server communicates over stdio and exposes the run_skill_evals tool
to the connected MCP host (e.g. Claude Desktop, VS Code Copilot).`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runServer(cmd.Context(), log)
		},
	}
}

func runServer(ctx context.Context, log *zap.Logger) error {
	log.Info("starting skill-tests-runner MCP server")

	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "skill-tests-runner",
			Version: "v0.1.0",
		},
		nil,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "run_skill_evals",
			Description: "Validates an agent skill by running each entry in its " +
				"evals/evals.json file. For every eval, the tool issues a " +
				"sampling/createMessage request to the client so the connected LLM " +
				"executes the task described by the eval prompt. SKILL.md, when " +
				"present, is forwarded as the system prompt. Returns the model " +
				"responses alongside the expected outputs and assertions so the " +
				"caller can grade the results.",
		},
		runner.NewHandler(log),
	)

	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		log.Error("server stopped with error", zap.Error(err))

		return err
	}

	log.Info("server stopped")

	return nil
}
