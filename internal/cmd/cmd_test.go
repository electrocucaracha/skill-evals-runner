package cmd_test

import (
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
