package authlogoutcommandcli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

type Command struct {
	logout UserLogout
}

func New(logout UserLogout) *Command {
	return &Command{logout: logout}
}

// CLICommand описывает подкоманду `logout` для urfave/cli.
func (c *Command) CLICommand() *cli.Command {
	return &cli.Command{
		Name:   "logout",
		Usage:  "sign out: end the session and delete the saved sign-in",
		Action: c.run,
	}
}

func (c *Command) run(ctx context.Context, cmd *cli.Command) error {
	result, err := c.logout.Execute(ctx)
	if err != nil {
		return err
	}
	if !result.WasLoggedIn {
		fmt.Fprintln(cmd.Root().Writer, "✓ You were not signed in — nothing to sign out of")
		return nil
	}
	fmt.Fprintln(cmd.Root().Writer, "✓ Signed out: the session is ended, the saved sign-in is deleted")
	return nil
}
