// Package buildpublishcommandcli — входной адаптер: подкоманда `builds publish`
// (DEP-18). Публикует артефакт сборки: ревизию, ветку, образ, форму со всеми
// секциями окружений и контракт. Окружение не называется — его выбирает выкатка.
package buildpublishcommandcli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/TraumTech/paas-cli/internal/usecases"
)

const (
	manifestFlag = "manifest"
	formFlag     = "form"
	imageFlag    = "image"
	branchFlag   = "branch"
)

const (
	// Пустой путь — выбор за читателем: файл сервиса, при его отсутствии
	// переходный protocols.toml (CLI-22).
	defaultManifestPath = ""
	defaultFormPath     = ""
)

type Command struct {
	publisher BuildPublisher
}

func New(publisher BuildPublisher) *Command {
	return &Command{publisher: publisher}
}

func (c *Command) CLICommand() *cli.Command {
	return &cli.Command{
		Name:      "publish",
		Usage:     "publish a branch build (service and contract come from the manifest)",
		ArgsUsage: "<commit-revision>",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    manifestFlag,
				Aliases: []string{"f"},
				Value:   defaultManifestPath,
				Usage:   "path to the manifest (default stapel.toml, then paas.toml, then protocols.toml)",
			},
			&cli.StringFlag{
				Name:  formFlag,
				Value: defaultFormPath,
				Usage: "path to the service spec (default stapel.toml, then paas.toml); without the file the build is published without a spec",
			},
			&cli.StringFlag{
				Name:  imageFlag,
				Usage: "image address of this build; required together with the spec",
			},
			&cli.StringFlag{
				Name:  branchFlag,
				Usage: "branch the artifact was built from (in CI — the build ref)",
			},
		},
		Action: c.run,
	}
}

func (c *Command) run(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() != 1 {
		return fmt.Errorf("<commit-revision> is required (the service name comes from the manifest)")
	}

	build, err := c.publisher.Execute(ctx, usecases.PublishBuildInput{
		CommitRevision: cmd.Args().Get(0),
		Branch:         cmd.String(branchFlag),
		ManifestPath:   cmd.String(manifestFlag),
		FormPath:       cmd.String(formFlag),
		Image:          cmd.String(imageFlag),
	})
	if err != nil {
		return err
	}

	// Идентификатор сборки — на stdout отдельной строкой: его подхватывает
	// следующий шаг (выкатка), как раньше подхватывал id версии.
	fmt.Fprintln(cmd.Root().Writer, build.ID)
	fmt.Fprintf(cmd.Root().ErrWriter, "✓ Build of revision %s (%s) recorded\n",
		build.CommitRevision, branchLabel(build.Branch))
	return nil
}

// branchLabel — ветка для человека; пустая означает, что её не сообщили.
func branchLabel(branch string) string {
	if branch == "" {
		return "branch not specified"
	}
	return "branch " + branch
}
