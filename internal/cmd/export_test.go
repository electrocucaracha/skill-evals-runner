// Package cmd export_test.go exposes unexported symbols for use by the
// external cmd_test package during testing only.
package cmd

// LoadConfig is the exported test alias for the unexported loadConfig helper.
var LoadConfig = loadConfig
