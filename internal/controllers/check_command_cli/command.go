// Package checkcommandcli — входной адаптер: команда `check` (TRA-556).
// Проверяет файл сервиса до пуша и ничего не меняет на платформе.
package checkcommandcli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/TraumTech/paas-cli/internal/usecases"
)

const fileFlag = "file"

type Command struct {
	checker ServiceFileChecker
	// locate — файл сервиса текущего каталога, когда путь не задан.
	locate func() string
}

func New(checker ServiceFileChecker, locate func() string) *Command {
	return &Command{checker: checker, locate: locate}
}

func (c *Command) CLICommand() *cli.Command {
	return &cli.Command{
		Name:  "check",
		Usage: "check the service file before pushing: format and, when signed in, validation against the organization",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    fileFlag,
				Aliases: []string{"f"},
				Usage:   "path to the service file (default stapel.toml, then paas.toml)",
			},
		},
		Action: c.run,
	}
}

func (c *Command) run(ctx context.Context, cmd *cli.Command) error {
	path := cmd.String(fileFlag)
	if path == "" {
		path = c.locate()
	}
	result, err := c.checker.Execute(ctx, usecases.CheckServiceFileInput{Path: path})
	if err != nil {
		return err
	}
	out := cmd.Root().Writer
	if len(result.Missing) > 0 {
		message := fmt.Sprintf("%s: the format is valid, but the file refers to things missing in the organization (%d)", result.Path, len(result.Missing))
		for _, m := range result.Missing {
			message += "\n  " + m.String()
		}
		return fmt.Errorf("%s", message)
	}
	if result.PlatformSkipped {
		fmt.Fprintf(out, "✓ %s: the file is fine (service %s)\n", result.Path, result.Service)
		fmt.Fprintln(out, "  Validation against the platform skipped: not signed in. Sign in — `stapel auth login` — and the command will check that the service, domain zones and database servers or storages from the file exist in the organization.")
	} else {
		fmt.Fprintf(out, "✓ %s: the file is fine (service %s); everything it refers to exists in the organization\n", result.Path, result.Service)
	}
	for _, note := range result.Notes {
		fmt.Fprintln(out, "  Note: "+note)
	}
	return nil
}
