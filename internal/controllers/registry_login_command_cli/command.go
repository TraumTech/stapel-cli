// Package registrylogincommandcli — `stapel registry login`: вход CI сервиса
// в реестр образов платформы без секретов в репозитории (TRA-499).
package registrylogincommandcli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/TraumTech/paas-cli/internal/entities"
)

type RegistryLogin interface {
	Execute(ctx context.Context) (*entities.RegistryLogin, error)
}

type Command struct {
	login RegistryLogin
}

func New(l RegistryLogin) *Command {
	return &Command{login: l}
}

func (c *Command) CLICommand() *cli.Command {
	return &cli.Command{
		Name:  "login",
		Usage: "docker login to the platform image registry on behalf of the service CI; prints the image repository address of the service",
		Description: "GitHub Actions needs permissions: id-token: write. The login is valid for an hour and allows " +
			"publishing and reading only the images of its own service:\n\n" +
			"  IMAGE=$(stapel registry login)\n  docker build -t \"$IMAGE:$GITHUB_SHA\" . && docker push \"$IMAGE:$GITHUB_SHA\"",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			login, err := c.login.Execute(ctx)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.Root().Writer, login.Repository)
			return err
		},
	}
}
