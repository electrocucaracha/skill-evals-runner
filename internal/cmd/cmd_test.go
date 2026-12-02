package cmd_test

import (
	"context"
	"os"
	"path/filepath"

	"github.com/electrocucaracha/skill-tests-runner/internal/cmd"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

var _ = Describe("NewRootCmd", func() {
	var log *zap.Logger

	BeforeEach(func() {
		log = zap.NewNop()
	})

	It("sets the expected command name", func() {
		root := cmd.NewRootCmd(log)
		Expect(root.Use).To(Equal("skill-tests-runner"))
	})

	It("silences usage output on error", func() {
		root := cmd.NewRootCmd(log)
		Expect(root.SilenceUsage).To(BeTrue())
	})

	It("registers a 'serve' subcommand", func() {
		root := cmd.NewRootCmd(log)

		var names []string
		for _, c := range root.Commands() {
			names = append(names, c.Name())
		}

		Expect(names).To(ContainElement("serve"))
	})

	It("returns an error for unknown subcommands", func() {
		root := cmd.NewRootCmd(log)
		root.SetArgs([]string{"unknown-command"})
		Expect(root.Execute()).To(HaveOccurred())
	})
})

var _ = Describe("serve command", func() {
	var log *zap.Logger

	BeforeEach(func() {
		log = zap.NewNop()
	})

	Describe("newServeCmd flag registration", func() {
		It("registers a --config flag on the serve subcommand", func() {
			root := cmd.NewRootCmd(log)

			var serveCmd *cobra.Command
			for _, c := range root.Commands() {
				if c.Name() == "serve" {
					serveCmd = c
				}
			}
			Expect(serveCmd).NotTo(BeNil())
			Expect(serveCmd.Flags().Lookup("config")).NotTo(BeNil())
		})
	})

	Describe("runServer", func() {
		Context("when the config path is invalid", func() {
			It("returns a wrapped error mentioning 'loading server config'", func() {
				ctx := context.Background()
				err := cmd.RunServer(ctx, log, "/no/such/config.toml")
				Expect(err).To(HaveOccurred())
				Expect(err.Error()).To(ContainSubstring("loading server config"))
			})
		})

		Context("when the context is already cancelled", func() {
			It("starts the server and returns promptly when the context is done", func() {
				ctx, cancel := context.WithCancel(context.Background())
				cancel() // cancel immediately so server.Run returns at once

				// An already-cancelled context causes server.Run to return quickly.
				// The returned error may be nil or context-related; either is acceptable.
				// The important thing is that runServer does not block indefinitely.
				_ = cmd.RunServer(ctx, log, "")
			})
		})
	})
})
var _ = Describe("loadConfig", func() {
	Context("when path is empty", func() {
		It("returns a zero-value ServerConfig without error", func() {
			cfg, err := cmd.LoadConfig("")
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Plugins.BeforeAll).To(BeEmpty())
			Expect(cfg.Plugins.BeforeEach).To(BeEmpty())
			Expect(cfg.Plugins.AfterEach).To(BeEmpty())
			Expect(cfg.Plugins.AfterAll).To(BeEmpty())
		})
	})

	Context("when path points to a valid TOML file", func() {
		It("parses the plugin config correctly", func() {
			dir := GinkgoT().TempDir()
			cfgPath := filepath.Join(dir, "config.toml")
			content := `[plugins]
before_all = ["/plugins/before_all.so"]
after_all  = ["/plugins/after_all.so"]
`
			Expect(os.WriteFile(cfgPath, []byte(content), 0o644)).To(Succeed())

			cfg, err := cmd.LoadConfig(cfgPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Plugins.BeforeAll).To(ConsistOf("/plugins/before_all.so"))
			Expect(cfg.Plugins.AfterAll).To(ConsistOf("/plugins/after_all.so"))
			Expect(cfg.Plugins.BeforeEach).To(BeEmpty())
			Expect(cfg.Plugins.AfterEach).To(BeEmpty())
		})

		It("returns a zero-value config for an empty TOML file", func() {
			dir := GinkgoT().TempDir()
			cfgPath := filepath.Join(dir, "empty.toml")
			Expect(os.WriteFile(cfgPath, []byte(""), 0o644)).To(Succeed())

			cfg, err := cmd.LoadConfig(cfgPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Plugins.BeforeAll).To(BeEmpty())
		})
	})

	Context("when path points to a non-existent file", func() {
		It("returns a wrapped error", func() {
			_, err := cmd.LoadConfig("/no/such/file.toml")
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("parsing config file"))
		})
	})

	Context("when path points to an invalid TOML file", func() {
		It("returns a wrapped error", func() {
			dir := GinkgoT().TempDir()
			cfgPath := filepath.Join(dir, "bad.toml")
			Expect(os.WriteFile(cfgPath, []byte("not = valid toml ]["), 0o644)).To(Succeed())

			_, err := cmd.LoadConfig(cfgPath)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("parsing config file"))
		})
	})
})
