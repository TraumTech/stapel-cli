package usecases

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/TraumTech/paas-cli/internal/entities"
)

// TRA-605/AC-3: сборщик ставится с ключом кластера и адресом платформы.
func TestInstallMetricsCollector(t *testing.T) {
	ctrl := gomock.NewController(t)
	installer := NewMockMetricsCollectorInstaller(ctrl)
	collector := entities.MetricsCollector{Key: "k", PushURL: entities.DefaultMetricsPushURL, Shared: true}
	objects := []entities.ManifestObject{{Kind: "Deployment", Namespace: "stapel-metrics", Name: "collector"}}
	report := &entities.OperatorInstallReport{Changes: []entities.ObjectChange{{ManifestObject: objects[0], Change: entities.ChangeCreated}}}

	installer.EXPECT().Target("cfg", "apps").Return(&ClusterTarget{Endpoint: "https://apps:6443"}, nil)
	installer.EXPECT().Objects(collector).Return(objects, nil)
	installer.EXPECT().Install(gomock.Any(), "cfg", "apps", collector).Return(report, nil)

	var shown InstallMetricsCollectorPlan
	result, err := NewInstallMetricsCollector(installer).Execute(context.Background(),
		InstallMetricsCollectorInput{Key: " k\n", Context: "apps", Kubeconfig: "cfg", Shared: true},
		func(plan InstallMetricsCollectorPlan) (bool, error) { shown = plan; return true, nil })
	require.NoError(t, err)
	require.Equal(t, "https://apps:6443", result.Endpoint)
	require.Equal(t, *report, result.Report)
	require.Equal(t, InstallMetricsCollectorPlan{Endpoint: "https://apps:6443", PushURL: entities.DefaultMetricsPushURL, Shared: true, Objects: objects}, shown)
}

func TestInstallMetricsCollectorRequiresKey(t *testing.T) {
	installer := NewMockMetricsCollectorInstaller(gomock.NewController(t))
	_, err := NewInstallMetricsCollector(installer).Execute(context.Background(), InstallMetricsCollectorInput{Key: "  "},
		func(InstallMetricsCollectorPlan) (bool, error) { return true, nil })
	require.ErrorIs(t, err, entities.ErrEmptyMetricsKey)
}

// Отказ на подтверждении ничего не меняет в кластере.
func TestInstallMetricsCollectorCancelled(t *testing.T) {
	installer := NewMockMetricsCollectorInstaller(gomock.NewController(t))
	installer.EXPECT().Target("", "").Return(&ClusterTarget{Endpoint: "https://apps:6443"}, nil)
	installer.EXPECT().Objects(gomock.Any()).Return(nil, nil)

	_, err := NewInstallMetricsCollector(installer).Execute(context.Background(), InstallMetricsCollectorInput{Key: "k"},
		func(InstallMetricsCollectorPlan) (bool, error) { return false, nil })
	require.ErrorIs(t, err, entities.ErrCancelled)
}
