package protocolcompatibilitycommandcli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/urfave/cli/v3"

	"github.com/TraumTech/paas-cli/internal/entities"
	"github.com/TraumTech/paas-cli/internal/usecases"
)

// errBreaking — кандидат ломает потребителей. Возвращается из команды, чтобы CLI
// завершился ненулевым кодом и процесс выкатки (CI/CD) остановился до деплоя.
var errBreaking = errors.New("the candidate breaks consumers — the deployment is stopped")

type Command struct {
	checker  CompatibilityChecker
	manifest ManifestCompatibilityChecker
}

func New(checker CompatibilityChecker, manifest ManifestCompatibilityChecker) *Command {
	return &Command{checker: checker, manifest: manifest}
}

const (
	formatFlag   = "format"
	nameFlag     = "name"
	manifestFlag = "manifest"
)

// CLICommand описывает подкоманду `compatibility` для urfave/cli. Без аргументов
// проверяются все контракты манифеста против их протоколов (CLI-23); с
// аргументами — прежний точечный режим: явный сервис и файл кандидата.
func (c *Command) CLICommand() *cli.Command {
	return &cli.Command{
		Name:      "compatibility",
		Aliases:   []string{"compat"},
		Usage:     "check compatibility of candidate contracts with consumers (without publishing)",
		ArgsUsage: "[<service-id> <candidate-file>]",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  formatFlag,
				Usage: "candidate format: openapi (default) or grpc (.proto source); only with arguments",
			},
			&cli.StringFlag{
				Name:  nameFlag,
				Usage: "name (alias) of the candidate protocol; empty — the default protocol; only with arguments",
			},
			&cli.StringFlag{
				Name:    manifestFlag,
				Aliases: []string{"f"},
				Usage:   "path to the manifest (default stapel.toml, then paas.toml); only without arguments",
			},
		},
		Action: c.run,
	}
}

func (c *Command) run(ctx context.Context, cmd *cli.Command) error {
	switch cmd.Args().Len() {
	case 0:
		return c.runManifest(ctx, cmd)
	case 2:
		return c.runCandidate(ctx, cmd)
	default:
		return fmt.Errorf("specify <service-id> and the path to the candidate file, or run without arguments to check all contracts of the manifest")
	}
}

func (c *Command) runCandidate(ctx context.Context, cmd *cli.Command) error {
	// Формат проверяем до чтения файла и похода на платформу: опечатка — ошибка
	// сразу, а не молчаливая проверка не тем типом (как в publish, CLI-18).
	format, err := entities.ParseProtocolFormat(cmd.String(formatFlag))
	if err != nil {
		return err
	}

	report, err := c.checker.Execute(ctx, usecases.CheckCompatibilityInput{
		ServiceID:     cmd.Args().Get(0),
		Name:          cmd.String(nameFlag),
		Format:        format,
		CandidatePath: cmd.Args().Get(1),
	})
	if err != nil {
		return err
	}

	return render(cmd.Root().Writer, report)
}

func (c *Command) runManifest(ctx context.Context, cmd *cli.Command) error {
	report, err := c.manifest.Execute(ctx, usecases.CheckManifestCompatibilityInput{
		ManifestPath: cmd.String(manifestFlag),
	})
	if err != nil {
		return err
	}

	w := cmd.Root().Writer
	breaking := false
	for _, named := range report.Reports {
		if named.Name != "" {
			fmt.Fprintf(w, "Protocol %q:\n", named.Name)
		}
		if err := render(w, &named.Report); errors.Is(err, errBreaking) {
			// Ломающий кандидат останавливает команду, но сводки по остальным
			// протоколам всё равно печатаются — чинить их разом дешевле.
			breaking = true
		}
	}
	for _, name := range report.Orphaned {
		fmt.Fprintf(w, "Warning: protocol %q is still in the registry but is gone from the manifest.\n", name)
	}
	if breaking {
		return errBreaking
	}
	return nil
}

func render(w io.Writer, report *entities.CompatibilityReport) error {
	if len(report.Consumers) == 0 {
		fmt.Fprintln(w, "No consumers — the candidate affects nobody.")
		return nil
	}

	fmt.Fprintf(w, "Candidate compatibility with consumers (%d):\n", len(report.Consumers))
	for _, consumer := range report.Consumers {
		fmt.Fprintf(w, "• %s v%d: %s\n", consumer.ServiceName, consumer.VersionNumber, consumerStatus(consumer))
		for _, change := range consumer.Changes {
			label := "compatible"
			switch {
			case change.Breaking:
				label = "BREAKING"
			case change.Waived:
				// Изменение осталось видно, но потребитель от этого атрибута
				// отказался (PRT-27) — его оно уже не ломает.
				label = "refused"
			}
			operation := change.Operation
			if operation != "" {
				operation = " " + operation
			}
			fmt.Fprintf(w, "    [%s] %s%s — %s\n", label, change.Kind, operation, change.Description)
		}
	}

	if report.Breaking {
		return errBreaking
	}
	return nil
}

func consumerStatus(c entities.ConsumerCompatibility) string {
	switch {
	case !c.Comparable:
		return "not compared (the snapshot is not comparable with the contract)"
	case c.Breaking:
		return "BREAKS"
	case len(c.Changes) == 0:
		return "compatible, no changes"
	default:
		return "compatible"
	}
}
