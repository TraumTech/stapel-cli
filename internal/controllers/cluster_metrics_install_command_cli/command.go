package clustermetricsinstallcommandcli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/TraumTech/paas-cli/internal/entities"
	"github.com/TraumTech/paas-cli/internal/usecases"
)

// KeyEnv — ключ приёма метрик из окружения: чтобы не оставлять его в истории
// команд и не заводить файл.
const KeyEnv = "STAPEL_METRICS_KEY"

type Command struct {
	install MetricsCollectorInstaller
}

func New(install MetricsCollectorInstaller) *Command {
	return &Command{install: install}
}

// CLICommand описывает `clusters metrics install` для urfave/cli.
func (c *Command) CLICommand() *cli.Command {
	return &cli.Command{
		Name:  "install",
		Usage: "поставить в кластер сборщик метрик сервисов вашим доступом",
		Description: "Ставит в кластер сборщик, который опрашивает порт metrics сервисов,\n" +
			"выкаченных платформой, и шлёт метрики платформе в раздел организации.\n" +
			"Сам кластер платформе для этого не открывается. Повтор обновляет сборщик\n" +
			"и ключ.",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "key-file",
				Usage: "файл с ключом приёма метрик этого кластера; иначе ключ берётся из " + KeyEnv,
			},
			&cli.StringFlag{
				Name:  "endpoint",
				Usage: "адрес приёма метрик",
				Value: entities.DefaultMetricsPushURL,
			},
			&cli.StringFlag{
				Name:  "context",
				Usage: "контекст kubeconfig; по умолчанию текущий",
			},
			&cli.StringFlag{
				Name:  "kubeconfig",
				Usage: "путь к kubeconfig; по умолчанию KUBECONFIG или ~/.kube/config",
			},
			&cli.BoolFlag{
				Name:  "shared",
				Usage: "кластер общий для нескольких организаций: метрики раскладываются по организациям по меткам подов",
			},
			&cli.BoolFlag{
				Name:  "yes",
				Usage: "не спрашивать подтверждение (для автоматизации)",
			},
		},
		Action: c.run,
	}
}

func (c *Command) run(ctx context.Context, cmd *cli.Command) error {
	out := cmd.Root().Writer
	key, err := readKey(cmd.String("key-file"))
	if err != nil {
		return err
	}

	result, err := c.install.Execute(ctx, usecases.InstallMetricsCollectorInput{
		Key:        key,
		PushURL:    cmd.String("endpoint"),
		Context:    cmd.String("context"),
		Kubeconfig: cmd.String("kubeconfig"),
		Shared:     cmd.Bool("shared"),
	}, confirmer(cmd.Bool("yes"), out, cmd.Root().Reader))
	if err != nil {
		return err
	}

	report := result.Report
	created, updated := report.Count(entities.ChangeCreated), report.Count(entities.ChangeUpdated)
	if created == 0 && updated == 0 {
		fmt.Fprintf(out, "✓ Сборщик метрик в кластере %s уже актуален — менять нечего\n", result.Endpoint)
		return nil
	}
	fmt.Fprintf(out, "✓ Сборщик метрик работает в кластере %s: создано %d, обновлено %d, без изменений %d\n",
		result.Endpoint, created, updated, report.Count(entities.ChangeUnchanged))
	return nil
}

func readKey(path string) (string, error) {
	if path == "" {
		return os.Getenv(KeyEnv), nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("прочитать файл с ключом: %w", err)
	}
	return string(raw), nil
}

// confirmer показывает, что появится в кластере, и спрашивает согласие.
func confirmer(skip bool, out io.Writer, in io.Reader) usecases.InstallMetricsCollectorConfirmFunc {
	return func(plan usecases.InstallMetricsCollectorPlan) (bool, error) {
		fmt.Fprintf(out, "Кластер: %s\n", plan.Endpoint)
		fmt.Fprintf(out, "Метрики сервисов, выкаченных платформой, будут уходить на %s\n", plan.PushURL)
		if plan.Shared {
			fmt.Fprintln(out, "Кластер общий: метрики раскладываются по организациям по меткам подов")
		}
		fmt.Fprintf(out, "Будет применено объектов: %d\n", len(plan.Objects))
		for _, obj := range plan.Objects {
			if obj.Namespace == "" {
				fmt.Fprintf(out, "  • %s %s\n", obj.Kind, obj.Name)
				continue
			}
			fmt.Fprintf(out, "  • %s %s/%s\n", obj.Kind, obj.Namespace, obj.Name)
		}
		if skip {
			return true, nil
		}
		fmt.Fprint(out, "Применить в кластере? [y/N]: ")
		answer, err := bufio.NewReader(in).ReadString('\n')
		if err != nil {
			return false, fmt.Errorf("прочитать ответ: %w", err)
		}
		answer = strings.ToLower(strings.TrimSpace(answer))
		return answer == "y" || answer == "yes" || answer == "д" || answer == "да", nil
	}
}
