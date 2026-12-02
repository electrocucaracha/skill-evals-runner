// Package cmd export_test.go exposes unexported symbols for use by the
// external cmd_test package during testing only.
package cmd

import (
	"context"

	"go.uber.org/zap"
)

// LoadConfig is the exported test alias for the unexported loadConfig helper.
var LoadConfig = loadConfig

// RunServer is the exported test alias for the unexported runServer function.
// It allows unit tests to call runServer with a controlled context and logger
// without going through cobra command dispatch.
func RunServer(ctx context.Context, log *zap.Logger, configPath string) error {
	return runServer(ctx, log, configPath)
}
