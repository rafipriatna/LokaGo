package commands

import (
	"github.com/lokago/lokago/app"
	"github.com/lokago/lokago/pkg/cli"
)

func NewRoot(newApp func() *app.Application) *cli.CLI {
	c := cli.New("lokago", "LokaGo - a Go web framework")
	c.AddCobra(ServeCmd(newApp))
	c.AddCobra(ModuleListCmd(newApp))
	c.AddCobra(MakeModuleCmd())
	c.AddCobra(MakeMigrationCmd())
	c.AddCobra(MigrateCmd(newApp))
	c.AddCobra(MigrateRollbackCmd(newApp))
	c.AddCobra(MigrateStatusCmd(newApp))
	c.AddCobra(DBSeedCmd(newApp))
	return c
}
