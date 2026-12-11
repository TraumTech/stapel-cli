package usecases

import (
	"context"

	"github.com/TraumTech/paas-cli/internal/entities"
)

//go:generate go run go.uber.org/mock/mockgen@latest -destination=dependencies_metrics_collector_mock_test.go -package=usecases github.com/TraumTech/paas-cli/internal/usecases MetricsCollectorInstaller

// MetricsCollectorInstaller ставит сборщик метрик сервисов локальным доступом
// владельца кластера.
type MetricsCollectorInstaller interface {
	Target(kubeconfig, contextName string) (*ClusterTarget, error)
	// Objects — что появится в кластере; показывается до подтверждения.
	Objects(collector entities.MetricsCollector) ([]entities.ManifestObject, error)
	// Install идемпотентна: повтор приводит кластер к манифесту и ждёт, пока
	// сборщик поднимется.
	Install(ctx context.Context, kubeconfig, contextName string, collector entities.MetricsCollector) (*entities.OperatorInstallReport, error)
}
