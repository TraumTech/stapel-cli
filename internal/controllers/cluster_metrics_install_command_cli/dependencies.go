package clustermetricsinstallcommandcli

import (
	"context"

	"github.com/TraumTech/paas-cli/internal/usecases"
)

//go:generate go run go.uber.org/mock/mockgen@latest -destination=dependencies_mock_test.go -package=clustermetricsinstallcommandcli github.com/TraumTech/paas-cli/internal/controllers/cluster_metrics_install_command_cli MetricsCollectorInstaller

type MetricsCollectorInstaller interface {
	Execute(ctx context.Context, input usecases.InstallMetricsCollectorInput, confirm usecases.InstallMetricsCollectorConfirmFunc) (*usecases.InstallMetricsCollectorResult, error)
}
