package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

func MakeModuleCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "make:module [name]",
		Short: "Scaffold a new module",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			name := strings.ToLower(strings.TrimSpace(args[0]))
			if name == "" {
				return fmt.Errorf("module name is required")
			}
			base := filepath.Join("modules", name)
			dirs := []string{"domain", "application", "infrastructure", "presentation", "contracts"}
			for _, d := range dirs {
				if err := os.MkdirAll(filepath.Join(base, d), 0o755); err != nil {
					return err
				}
			}
			moduleFile := filepath.Join(base, "module.go")
			if _, err := os.Stat(moduleFile); err == nil {
				return fmt.Errorf("%s already exists", moduleFile)
			}
			content := fmt.Sprintf(`package %s

import "github.com/lokago/lokago/pkg/module"

type Module struct{}

func (Module) Name() string        { return %q }
func (Module) Description() string { return "%s module" }
func (Module) DependsOn() []string { return nil }

var _ module.Module = Module{}
var _ module.Describer = Module{}
var _ module.Depender = Module{}
`, name, name, name)
			if err := os.WriteFile(moduleFile, []byte(content), 0o644); err != nil {
				return err
			}
			fmt.Printf("Module %s created at %s\n", name, base)
			return nil
		},
	}
}
