package clusterconnectcommandcli

import (
	"bufio"
	"context"
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/TraumTech/paas-cli/internal/entities"
	"github.com/TraumTech/paas-cli/internal/usecases"
)

type Command struct {
	connect ClusterConnector
}

func New(connect ClusterConnector) *Command {
	return &Command{connect: connect}
}

// CLICommand описывает `clusters connect` для urfave/cli.
func (c *Command) CLICommand() *cli.Command {
	return &cli.Command{
		Name:      "connect",
		Usage:     "connect a cluster from kubeconfig to the platform",
		ArgsUsage: "",
		Description: "Creates a service account for the platform in the cluster using your own access and\n" +
			"registers the cluster. Your personal access is not passed to the platform.",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "name",
				Usage:    "cluster name on the platform (kebab-case)",
				Required: true,
			},
			&cli.StringFlag{
				Name:  "context",
				Usage: "kubeconfig context; the current one by default",
			},
			&cli.StringFlag{
				Name:  "kubeconfig",
				Usage: "path to kubeconfig; KUBECONFIG or ~/.kube/config by default",
			},
			&cli.StringFlag{
				Name:  "topology",
				Usage: "cluster topology: zonal or regional; by default suggested from node zones",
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
	name := strings.TrimSpace(cmd.String("name"))
	if name == "" {
		return entities.ErrEmptyClusterName
	}

	out := cmd.Root().Writer
	confirm := c.confirmer(cmd.Bool("yes"), out, cmd.Root().Reader)

	cluster, existing, err := c.connect.Execute(ctx, usecases.ConnectClusterInput{
		Name:       name,
		Context:    cmd.String("context"),
		Kubeconfig: cmd.String("kubeconfig"),
		Topology:   entities.ClusterTopology(strings.TrimSpace(cmd.String("topology"))),
	}, confirm)
	if err != nil {
		return err
	}
	if existing != nil {
		// Повтор ничего не меняет — ни в кластере, ни на платформе; заявленная
		// топология остаётся, а расхождение с нодами владелец увидит.
		fmt.Fprintf(out, "Cluster %s is already connected (%s), topology: %s\n",
			existing.Cluster.Name, existing.Cluster.Endpoint, existing.Cluster.Topology)
		if existing.Proposed != existing.Cluster.Topology {
			fmt.Fprintf(out, "  by node labels it is now %s (%s) — the declaration is not changed\n",
				existing.Proposed, zonesLine(existing.Zones))
		}
		return nil
	}

	fmt.Fprintf(out, "✓ Cluster %s connected (%s), topology: %s\n", cluster.Name, cluster.Endpoint, cluster.Topology)
	if !cluster.Connected {
		// Домен подтверждает связь при подключении, поэтому сюда попасть трудно;
		// но молчать о неподтверждённой связи нельзя — на неё будут ссылаться
		// окружения.
		fmt.Fprintln(out, "  the connection is not verified yet — check the list of clusters")
	}
	return nil
}

// confirmer показывает, что именно появится в чужом кластере, и спрашивает
// согласие: молча менять чужой кластер нельзя, даже своей же командой.
func (c *Command) confirmer(skip bool, out interface{ Write([]byte) (int, error) }, in interface{ Read([]byte) (int, error) }) usecases.ConfirmFunc {
	return func(plan usecases.ConnectClusterPlan) (bool, error) {
		fmt.Fprintf(out, "Cluster: %s\n", plan.Endpoint)
		fmt.Fprintf(out, "Service account %s and a role with these permissions will be created:\n", plan.ServiceAccount)
		for _, rule := range plan.Rules {
			groups := strings.Join(rule.APIGroups, ", ")
			if strings.TrimSpace(groups) == "" {
				groups = "core"
			}
			fmt.Fprintf(out, "  • %s: %s → %s\n",
				groups, strings.Join(rule.Resources, ", "), strings.Join(rule.Verbs, ", "))
			if rule.Comment != "" {
				fmt.Fprintf(out, "    %s\n", rule.Comment)
			}
		}

		origin := "suggested from node zones"
		if plan.TopologyDeclared {
			origin = "set by the owner"
		}
		fmt.Fprintf(out, "Topology: %s — %s (%s)\n", plan.Topology, origin, zonesLine(plan.Zones))
		for _, warning := range plan.Warnings {
			fmt.Fprintf(out, "  ! %s\n", warning)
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

func zonesLine(zones []string) string {
	if len(zones) == 0 {
		return "node zones are not labelled"
	}
	return "zones: " + strings.Join(zones, ", ")
}
