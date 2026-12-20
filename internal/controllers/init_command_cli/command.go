// Package initcommandcli — входной адаптер: команда `init` (TRA-586).
// Подключает готовый репозиторий с Dockerfile к платформе из терминала.
package initcommandcli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/TraumTech/paas-cli/internal/usecases"
)

const (
	nameFlag = "name"
	portFlag = "port"
	yesFlag  = "yes"
)

type Command struct {
	initializer ServiceInitializer
}

func New(initializer ServiceInitializer) *Command {
	return &Command{initializer: initializer}
}

func (c *Command) CLICommand() *cli.Command {
	return &cli.Command{
		Name:  "init",
		Usage: "connect an existing repository with a Dockerfile to the platform",
		Description: "Creates a service on top of the repository in the current directory and puts the service file\n" +
			"stapel.toml and a build pipeline into the working copy. Existing files are not changed;\n" +
			"committing and pushing is up to you.",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  nameFlag,
				Usage: "service name on the platform; the repository name by default",
			},
			&cli.IntFlag{
				Name:  portFlag,
				Usage: "port the service listens on; EXPOSE from the Dockerfile by default, otherwise 8080",
			},
			&cli.BoolFlag{
				Name:  yesFlag,
				Usage: "do not ask for confirmation (for automation)",
			},
		},
		Action: c.run,
	}
}

func (c *Command) run(ctx context.Context, cmd *cli.Command) error {
	out := cmd.Root().Writer
	result, err := c.initializer.Execute(ctx, usecases.InitServiceInput{
		Dir:        ".",
		Name:       strings.TrimSpace(cmd.String(nameFlag)),
		ListenPort: int(cmd.Int(portFlag)),
	}, confirmer(cmd.Bool(yesFlag), out, cmd.Root().Reader))
	if err != nil {
		return err
	}
	if result.AlreadyConnected {
		if result.Service.Name != "" {
			fmt.Fprintf(out, "Repository %s is already connected: service %s. Nothing was changed.\n", result.Plan.Repository, result.Service.Name)
		} else {
			fmt.Fprintf(out, "Repository %s is already connected to a service of the organization. Nothing was changed.\n", result.Plan.Repository)
		}
		return nil
	}

	fmt.Fprintf(out, "✓ Service %s created: %s\n", result.Service.Name, result.Service.URL())
	var paths []string
	for _, file := range result.Plan.Files {
		fmt.Fprintf(out, "✓ Created %s\n", file.Path)
		paths = append(paths, file.Path)
	}
	if len(paths) > 0 {
		fmt.Fprintln(out, "Next — commit and push what was created; the pipeline will build the image and publish the build on the platform:")
		fmt.Fprintf(out, "  git add %s && git commit -m \"Connect to Stapel\" && git push\n", strings.Join(paths, " "))
	}
	if result.Plan.PipelineKept {
		fmt.Fprintln(out, "The build pipeline was not created — you already have one. Add an image build and `stapel builds publish` to it: https://docs.stapel.sh")
	}
	return nil
}

// confirmer показывает, что появится на платформе и в рабочей копии, и
// спрашивает согласие (AC-1).
func confirmer(skip bool, out io.Writer, in io.Reader) usecases.InitServiceConfirmFunc {
	return func(plan usecases.InitServicePlan) (bool, error) {
		fmt.Fprintf(out, "Repository: %s\n", plan.Repository)
		fmt.Fprintln(out, "Will be created:")
		fmt.Fprintf(out, "  • service %s on the platform\n", plan.Service)
		for _, file := range plan.Files {
			fmt.Fprintf(out, "  • %s — %s\n", file.Path, file.Purpose)
		}
		if plan.ListenPort != 0 {
			origin := "set with the --port flag"
			switch {
			case plan.PortFromDockerfile:
				origin = "from EXPOSE in the Dockerfile"
			case plan.ListenPort == 8080:
				origin = "default: the Dockerfile has no EXPOSE and --port is not set"
			}
			fmt.Fprintf(out, "Service port: %d (%s)\n", plan.ListenPort, origin)
		}
		for _, path := range plan.Kept {
			fmt.Fprintf(out, "Already exists and is not changed: %s\n", path)
		}
		if skip {
			return true, nil
		}
		fmt.Fprint(out, "Create? [y/N]: ")
		answer, err := bufio.NewReader(in).ReadString('\n')
		if err != nil && answer == "" {
			return false, fmt.Errorf("read the answer: %w", err)
		}
		answer = strings.ToLower(strings.TrimSpace(answer))
		return answer == "y" || answer == "yes" || answer == "д" || answer == "да", nil
	}
}
