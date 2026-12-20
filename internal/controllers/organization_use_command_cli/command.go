package organizationusecommandcli

import (
	"context"
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/TraumTech/paas-cli/internal/usecases"
)

const personalFlag = "personal"

type Command struct {
	chooser OrganizationChooser
}

func New(chooser OrganizationChooser) *Command {
	return &Command{chooser: chooser}
}

func (c *Command) CLICommand() *cli.Command {
	return &cli.Command{
		Name:      "use",
		Usage:     "choose the organization for subsequent commands",
		ArgsUsage: "<name>",
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: personalFlag, Usage: "return to the personal organization"},
		},
		Action: c.run,
	}
}

func (c *Command) run(ctx context.Context, cmd *cli.Command) error {
	// Имя из нескольких слов можно не брать в кавычки.
	name := strings.Join(cmd.Args().Slice(), " ")
	personal := cmd.Bool(personalFlag)
	if (name == "") == !personal {
		return fmt.Errorf("specify the organization name or --%s (list: `stapel org list`)", personalFlag)
	}
	result, err := c.chooser.Execute(ctx, usecases.UseOrganizationInput{Name: name, Personal: personal})
	if err != nil {
		return err
	}
	out := cmd.Root().Writer
	fmt.Fprintf(out, "✓ Commands will run in organization %s\n", result.Organization.Name)
	if result.Overridden {
		fmt.Fprintln(out, "! The STAPEL_ORGANIZATION_ID variable is set — while it is, commands follow it, not this choice")
	}
	return nil
}
