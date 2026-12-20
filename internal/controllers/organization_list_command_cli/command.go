package organizationlistcommandcli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/TraumTech/paas-cli/internal/entities"
)

type Command struct {
	lister OrganizationLister
}

func New(lister OrganizationLister) *Command {
	return &Command{lister: lister}
}

func (c *Command) CLICommand() *cli.Command {
	return &cli.Command{
		Name:   "list",
		Usage:  "show your organizations and the one the commands will run in",
		Action: c.run,
	}
}

func (c *Command) run(ctx context.Context, cmd *cli.Command) error {
	result, err := c.lister.Execute(ctx)
	if err != nil {
		return err
	}
	out := cmd.Root().Writer
	for _, o := range result.Organizations {
		mark, note := " ", ""
		if result.Selected != nil && result.Selected.ID == o.ID {
			mark = "*"
		}
		if o.Personal {
			note = " (personal)"
		}
		fmt.Fprintf(out, "%s %s%s\n", mark, o.Name, note)
	}
	switch {
	case result.Selected == nil:
		fmt.Fprintf(out, "\n! The chosen organization %s is not among yours — commands will not work in it. Choose again: `stapel org use <name>`\n", result.Scope.ID)
	case result.Scope.Source == entities.OrganizationFromEnv:
		fmt.Fprintln(out, "\n* set by the STAPEL_ORGANIZATION_ID variable — it wins over `stapel org use`")
	}
	return nil
}
