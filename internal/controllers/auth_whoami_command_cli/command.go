package authwhoamicommandcli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/TraumTech/paas-cli/internal/entities"
	"github.com/TraumTech/paas-cli/internal/usecases"
)

type Command struct {
	whoami CurrentUser
}

func New(whoami CurrentUser) *Command {
	return &Command{whoami: whoami}
}

// CLICommand описывает подкоманду `whoami` для urfave/cli.
func (c *Command) CLICommand() *cli.Command {
	return &cli.Command{
		Name:   "whoami",
		Usage:  "show who is signed in",
		Action: c.run,
	}
}

func (c *Command) run(ctx context.Context, cmd *cli.Command) error {
	result, err := c.whoami.Execute(ctx)
	if err != nil {
		return err
	}
	out := cmd.Root().Writer
	if result.Email == "" && result.UserID != "" {
		fmt.Fprintf(out, "✓ Signed in as user %s\n", result.UserID)
	} else {
		fmt.Fprintf(out, "✓ Signed in as %s\n", result.Email)
	}
	if !result.OrganizationKnown {
		fmt.Fprintf(out, "! Organization %s: it is not among yours — commands will not work in it. Choose again: `stapel org use <name>`\n", result.OrganizationScope.ID)
		return nil
	}
	fmt.Fprintf(out, "  Organization: %s%s\n", result.Organization.Name, organizationNote(result))
	return nil
}

func organizationNote(result *usecases.WhoAmIResult) string {
	switch result.OrganizationScope.Source {
	case entities.OrganizationFromEnv:
		return " (variable STAPEL_ORGANIZATION_ID)"
	case entities.OrganizationSaved:
		return " (chosen with `stapel org use`)"
	}
	if result.Organization.Personal {
		return " (personal)"
	}
	return ""
}
