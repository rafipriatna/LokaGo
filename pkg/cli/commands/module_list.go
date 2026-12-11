package commands

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/lokago/lokago/app"
	"github.com/spf13/cobra"
)

func ModuleListCmd(newApp func() *app.Application) *cobra.Command {
	return &cobra.Command{
		Use:   "module:list",
		Short: "List registered modules",
		RunE: func(_ *cobra.Command, _ []string) error {
			a := newApp()
			if err := a.Boot(); err != nil {
				return err
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
			fmt.Fprintln(w, "NAME\tDEPENDS ON\tDESCRIPTION")
			for _, m := range a.Modules() {
				fmt.Fprintf(w, "%s\t%v\t%s\n", m.Name, m.DependsOn, m.Description)
			}
			return w.Flush()
		},
	}
}
