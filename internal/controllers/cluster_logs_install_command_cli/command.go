package clusterlogsinstallcommandcli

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

// KeyEnv — ключ приёма логов из окружения: чтобы не оставлять его в истории
// команд и не заводить файл.
const KeyEnv = "STAPEL_LOGS_KEY"

type Command struct {
	install LogCollectorInstaller
}

func New(install LogCollectorInstaller) *Command {
	return &Command{install: install}
}

// CLICommand описывает `clusters logs install` для urfave/cli.
func (c *Command) CLICommand() *cli.Command {
	return &cli.Command{
		Name:  "install",
		Usage: "deploy a service output collector to the cluster using your access",
		Description: "Deploys a collector to the cluster that reads pod output on the nodes and sends it\n" +
			"to the platform: the “Deployments” tab shows it from there. The cluster itself is not\n" +
			"opened to the platform for this. Running again updates the collector and the key.",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "key-file",
				Usage: "file with the log ingestion key of this cluster; otherwise the key is taken from " + KeyEnv,
			},
			&cli.StringFlag{
				Name:  "endpoint",
				Usage: "log ingestion address",
				Value: entities.DefaultLogPushURL,
			},
			&cli.StringFlag{
				Name:  "context",
				Usage: "kubeconfig context; the current one by default",
			},
			&cli.StringFlag{
				Name:  "kubeconfig",
				Usage: "path to kubeconfig; KUBECONFIG or ~/.kube/config by default",
			},
			&cli.BoolFlag{
				Name:  "shared",
				Usage: "the cluster is shared by several organizations: output is split by organization using pod labels",
			},
			&cli.BoolFlag{
				Name:  "yes",
				Usage: "do not ask for confirmation (for automation)",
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

	result, err := c.install.Execute(ctx, usecases.InstallLogCollectorInput{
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
		fmt.Fprintf(out, "✓ The log collector in cluster %s is already up to date — nothing to change\n", result.Endpoint)
		return nil
	}
	fmt.Fprintf(out, "✓ The log collector is running in cluster %s: created %d, updated %d, unchanged %d\n",
		result.Endpoint, created, updated, report.Count(entities.ChangeUnchanged))
	return nil
}

func readKey(path string) (string, error) {
	if path == "" {
		return os.Getenv(KeyEnv), nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read the key file: %w", err)
	}
	return string(raw), nil
}

// confirmer показывает, что появится в кластере, и спрашивает согласие.
func confirmer(skip bool, out io.Writer, in io.Reader) usecases.InstallLogCollectorConfirmFunc {
	return func(plan usecases.InstallLogCollectorPlan) (bool, error) {
		fmt.Fprintf(out, "Cluster: %s\n", plan.Endpoint)
		if plan.Shared {
			fmt.Fprintf(out, "Output of services deployed by the platform will be sent to %s\n", plan.PushURL)
			fmt.Fprintln(out, "The cluster is shared: output is split by organization using pod labels")
		} else {
			fmt.Fprintf(out, "Pod output of all namespaces will be sent to %s\n", plan.PushURL)
		}
		fmt.Fprintf(out, "Objects to be applied: %d\n", len(plan.Objects))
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
		fmt.Fprint(out, "Apply in the cluster? [y/N]: ")
		answer, err := bufio.NewReader(in).ReadString('\n')
		if err != nil {
			return false, fmt.Errorf("read the answer: %w", err)
		}
		answer = strings.ToLower(strings.TrimSpace(answer))
		return answer == "y" || answer == "yes" || answer == "д" || answer == "да", nil
	}
}
