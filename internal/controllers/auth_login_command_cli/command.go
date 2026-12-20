package authlogincommandcli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

type Command struct {
	browser BrowserLogin
}

func New(browser BrowserLogin) *Command {
	return &Command{browser: browser}
}

// CLICommand описывает подкоманду `login` для urfave/cli.
func (c *Command) CLICommand() *cli.Command {
	return &cli.Command{
		Name:   "login",
		Usage:  "sign in with your platform account through the browser",
		Action: c.run,
	}
}

func (c *Command) run(ctx context.Context, cmd *cli.Command) error {
	result, err := c.browser.Execute(ctx)
	if err != nil {
		return err
	}
	whom := result.Email
	if whom == "" {
		whom = "the account owner"
	}
	fmt.Fprintf(cmd.Root().Writer, "✓ Signed in as %s — the sign-in is saved, commands run on your behalf\n", whom)
	return nil
}
