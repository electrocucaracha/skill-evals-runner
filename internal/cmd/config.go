package cmd

import (
	"fmt"

	"github.com/BurntSushi/toml"
	"github.com/electrocucaracha/skill-tests-runner/internal/runner"
)

// ServerConfig holds the optional server-level configuration loaded from a
// TOML file at startup.  The file path is supplied via the --config flag on
// the serve command.
type ServerConfig struct {
	// Plugins registers Go plugin shared-library paths for each lifecycle hook.
	// These plugins are loaded once when the server starts and apply to every
	// run_skill_evals call.
	Plugins runner.PluginConfig `toml:"plugins"`
}

// loadConfig reads and parses a TOML server configuration file from path.
// If path is empty, a zero-value ServerConfig is returned so the server still
// starts without any plugins configured.
func loadConfig(path string) (ServerConfig, error) {
	if path == "" {
		return ServerConfig{}, nil
	}

	var cfg ServerConfig
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return ServerConfig{}, fmt.Errorf("parsing config file: %w", err)
	}

	return cfg, nil
}
