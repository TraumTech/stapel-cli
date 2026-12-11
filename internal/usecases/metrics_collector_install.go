package usecases

import (
	"context"
	"strings"

	"github.com/TraumTech/paas-cli/internal/entities"
)

type InstallMetricsCollectorInput struct {
	// Key — ключ приёма метрик этого кластера; его выдаёт платформа.
	Key string
	// PushURL — адрес приёма; пусто означает адрес платформы.
	PushURL string
	// Context — контекст kubeconfig; пусто означает текущий.
	Context string
	// Kubeconfig — путь к файлу; пусто означает обычное разрешение.
	Kubeconfig string
	// Shared — кластер общий для нескольких организаций.
	Shared bool
}

// InstallMetricsCollectorPlan — что команда собирается сделать в кластере.
type InstallMetricsCollectorPlan struct {
	Endpoint string
	PushURL  string
	Shared   bool
	Objects  []entities.ManifestObject
}

type InstallMetricsCollectorConfirmFunc func(plan InstallMetricsCollectorPlan) (bool, error)

type InstallMetricsCollectorResult struct {
	Endpoint string
	Report   entities.OperatorInstallReport
}

type InstallMetricsCollectorUseCase struct {
	installer MetricsCollectorInstaller
}

func NewInstallMetricsCollector(i MetricsCollectorInstaller) *InstallMetricsCollectorUseCase {
	return &InstallMetricsCollectorUseCase{installer: i}
}

// Execute ставит в кластер сборщик, который шлёт метрики сервисов платформе
// (TRA-605). Платформа в кластер за метриками не ходит: без сборщика метрик
// сервисов этого кластера у неё нет.
func (uc *InstallMetricsCollectorUseCase) Execute(
	ctx context.Context,
	input InstallMetricsCollectorInput,
	confirm InstallMetricsCollectorConfirmFunc,
) (*InstallMetricsCollectorResult, error) {
	collector := entities.MetricsCollector{
		Key:     strings.TrimSpace(input.Key),
		PushURL: strings.TrimSpace(input.PushURL),
		Shared:  input.Shared,
	}
	if collector.Key == "" {
		return nil, entities.ErrEmptyMetricsKey
	}
	if collector.PushURL == "" {
		collector.PushURL = entities.DefaultMetricsPushURL
	}

	target, err := uc.installer.Target(input.Kubeconfig, input.Context)
	if err != nil {
		return nil, err
	}
	objects, err := uc.installer.Objects(collector)
	if err != nil {
		return nil, err
	}

	agreed, err := confirm(InstallMetricsCollectorPlan{Endpoint: target.Endpoint, PushURL: collector.PushURL, Shared: collector.Shared, Objects: objects})
	if err != nil {
		return nil, err
	}
	if !agreed {
		return nil, entities.ErrCancelled
	}

	report, err := uc.installer.Install(ctx, input.Kubeconfig, input.Context, collector)
	if err != nil {
		return nil, err
	}
	return &InstallMetricsCollectorResult{Endpoint: target.Endpoint, Report: *report}, nil
}
