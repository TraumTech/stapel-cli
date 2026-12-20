package versionpublishcommandcli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/TraumTech/paas-cli/internal/usecases"
)

const (
	manifestFlag    = "manifest"
	formFlag        = "form"
	imageFlag       = "image"
	environmentFlag = "environment"
	branchFlag      = "branch"
)

// Версия принадлежит окружению (DEP-08); без флага публикуем в prod, поэтому
// пайплайны до DEP-08 продолжают работать без правок.
const defaultEnvironment = "prod"

// Манифесты по умолчанию ищутся в корне репозитория.
const (
	// Пустой путь — выбор за читателем: файл сервиса, при его отсутствии —
	// переходный protocols.toml (CLI-22).
	defaultManifestPath = ""
	defaultFormPath     = ""
)

type Command struct {
	publisher VersionPublisher
}

func New(publisher VersionPublisher) *Command {
	return &Command{publisher: publisher}
}

// CLICommand описывает подкоманду `publish` для urfave/cli. Имя сервиса берётся из
// манифеста (секция [service]); аргументом приходит только эфемерная ревизия коммита.
func (c *Command) CLICommand() *cli.Command {
	return &cli.Command{
		Name:      "publish",
		Usage:     "record a service version for a deployed commit revision (the service comes from the manifest)",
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
				Usage: "path to the service spec (DEP-02); without the file the version is published without a spec",
			},
			&cli.StringFlag{
				Name:  imageFlag,
				Usage: "image address of this version; required together with the spec",
			},
			&cli.StringFlag{
				Name:    environmentFlag,
				Aliases: []string{"e"},
				Value:   defaultEnvironment,
				Usage:   "publication environment — an environment of the organization",
			},
			&cli.StringFlag{
				Name:  branchFlag,
				Usage: "branch the version was built from (in CI — the build ref); if not specified, the platform does not know it",
			},
		},
		Action: c.run,
	}
}

func (c *Command) run(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() != 1 {
		return fmt.Errorf("<commit-revision> is required (the service name comes from the manifest)")
	}

	version, err := c.publisher.Execute(ctx, usecases.PublishVersionInput{
		CommitRevision: cmd.Args().Get(0),
		Environment:    cmd.String(environmentFlag),
		Branch:         cmd.String(branchFlag),
		ManifestPath:   cmd.String(manifestFlag),
		FormPath:       cmd.String(formFlag),
		Image:          cmd.String(imageFlag),
	})
	if err != nil {
		return err
	}

	// Идентификатор версии — на stdout отдельной строкой: его без разбора
	// подхватывает следующий шаг выкатки (`id=$(stapel versions publish …)`).
	// Человекочитаемое подтверждение уходит на stderr, чтобы не мешать автоматике.
	fmt.Fprintln(cmd.Root().Writer, version.ID)
	fmt.Fprintf(cmd.Root().ErrWriter, "✓ Version %d (%s) recorded for revision %s\n",
		version.Number, version.Environment, version.CommitRevision)
	return nil
}
