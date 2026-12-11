package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Command is a framework command.
type Command struct {
	Name  string
	Short string
	Run   func(args []string) error
}

// CLI is the lokago command line.
type CLI struct {
	root *cobra.Command
}

func New(name, short string) *CLI {
	root := &cobra.Command{Use: name, Short: short, SilenceUsage: true}
	return &CLI{root: root}
}

func (c *CLI) Add(cmd Command) {
	command := cmd
	cc := &cobra.Command{
		Use:   command.Name,
		Short: command.Short,
		RunE: func(_ *cobra.Command, args []string) error {
			return command.Run(args)
		},
	}
	c.root.AddCommand(cc)
}

func (c *CLI) AddCobra(cmd *cobra.Command) { c.root.AddCommand(cmd) }

func (c *CLI) Execute() {
	if err := c.root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
