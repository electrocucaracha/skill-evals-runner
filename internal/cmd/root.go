// Package cmd provides the CLI commands for skill-tests-runner via cobra.
package cmd

import (
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

// NewRootCmd builds and returns the root cobra command.
// The provided logger is threaded into all sub-commands.
func NewRootCmd(log *zap.Logger) *cobra.Command {
	root := &cobra.Command{
		Use:   "skill-tests-runner",
		Short: "MCP server that validates agent skills by running their evaluation suites",
		Long: `skill-tests-runner is an MCP server that reads a skill's evals/evals.json
file and issues one sampling/createMessage request to the connected MCP client
per eval entry.  SKILL.md, when present, is forwarded as the system prompt.`,
		SilenceUsage: true,
	}

	root.AddCommand(newServeCmd(log))

	return root
}
