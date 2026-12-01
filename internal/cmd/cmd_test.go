package cmd_test

import (
	"os"
	"path/filepath"

	"github.com/electrocucaracha/skill-tests-runner/internal/cmd"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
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

var _ = Describe("LoadConfig", func() {
	Context("when path is empty", func() {
		It("returns a zero-value ServerConfig without error", func() {
			cfg, err := cmd.LoadConfig("")

			Expect(err).NotTo(HaveOccurred())
			// jscpd:ignore-start
			Expect(cfg.Plugins.BeforeAll).To(BeEmpty())
			Expect(cfg.Plugins.BeforeEach).To(BeEmpty())
			Expect(cfg.Plugins.AfterEach).To(BeEmpty())
			Expect(cfg.Plugins.AfterAll).To(BeEmpty())
			// jscpd:ignore-end
		})
	})

	Context("when path points to a valid TOML file", func() {
		It("parses plugin paths from each lifecycle section", func() {
			dir := GinkgoT().TempDir()
			cfgPath := filepath.Join(dir, "config.toml")
			Expect(os.WriteFile(cfgPath, []byte(`
[plugins]
before_all  = ["/plugins/before_all.so"]
before_each = ["/plugins/before_each.so"]
after_each  = ["/plugins/after_each.so"]
after_all   = ["/plugins/after_all.so"]
`), 0o644)).To(Succeed())

			cfg, err := cmd.LoadConfig(cfgPath)

			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Plugins.BeforeAll).To(ConsistOf("/plugins/before_all.so"))
			Expect(cfg.Plugins.BeforeEach).To(ConsistOf("/plugins/before_each.so"))
			Expect(cfg.Plugins.AfterEach).To(ConsistOf("/plugins/after_each.so"))
			Expect(cfg.Plugins.AfterAll).To(ConsistOf("/plugins/after_all.so"))
		})

		It("returns an empty PluginConfig when the plugins section is absent", func() {
			dir := GinkgoT().TempDir()
			cfgPath := filepath.Join(dir, "config.toml")
			Expect(os.WriteFile(cfgPath, []byte(`# no plugins section`), 0o644)).To(Succeed())

			cfg, err := cmd.LoadConfig(cfgPath)

			Expect(err).NotTo(HaveOccurred())
			// jscpd:ignore-start
			Expect(cfg.Plugins.BeforeAll).To(BeEmpty())
			Expect(cfg.Plugins.BeforeEach).To(BeEmpty())
			Expect(cfg.Plugins.AfterEach).To(BeEmpty())
			Expect(cfg.Plugins.AfterAll).To(BeEmpty())
			// jscpd:ignore-end
		})
	})

	Context("when the TOML file contains invalid syntax", func() {
		It("returns an error that mentions parsing", func() {
			dir := GinkgoT().TempDir()
			cfgPath := filepath.Join(dir, "bad.toml")
			Expect(os.WriteFile(cfgPath, []byte(`[plugins`), 0o644)).To(Succeed())

			_, err := cmd.LoadConfig(cfgPath)

			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("parsing config file"))
		})
	})

	Context("when the file does not exist", func() {
		It("returns an error", func() {
			_, err := cmd.LoadConfig("/nonexistent/path/config.toml")

			Expect(err).To(HaveOccurred())
		})
	})
})
