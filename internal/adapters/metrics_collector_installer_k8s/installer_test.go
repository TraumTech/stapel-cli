package metricscollectorinstallerk8s

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"

	"github.com/TraumTech/paas-cli/internal/entities"
)

var collector = entities.MetricsCollector{PushURL: entities.DefaultMetricsPushURL, Key: "s3cret"}

// TRA-605/AC-3: в кластер попадает сборщик со своим ключом — и ничего сверх.
func TestObjects(t *testing.T) {
	objects, err := New().Objects(collector)
	require.NoError(t, err)
	assert.Equal(t, []entities.ManifestObject{
		{Kind: "Namespace", Name: "stapel-metrics"},
		{Kind: "ServiceAccount", Namespace: "stapel-metrics", Name: "collector"},
		{Kind: "ClusterRole", Name: "stapel-metrics-collector"},
		{Kind: "ClusterRoleBinding", Name: "stapel-metrics-collector"},
		{Kind: "Secret", Namespace: "stapel-metrics", Name: "collector"},
		{Kind: "ConfigMap", Namespace: "stapel-metrics", Name: "collector"},
		{Kind: "Deployment", Namespace: "stapel-metrics", Name: "collector"},
	}, objects)
}

// Ключ лежит только в секрете; его смена меняет шаблон пода — сборщик
// перекатится и подхватит новый.
func TestRenderKeyAndRollout(t *testing.T) {
	first, err := render(collector)
	require.NoError(t, err)
	assert.Contains(t, first, "key: czNjcmV0")
	assert.NotContains(t, first, "s3cret")
	assert.Contains(t, first, `value: "https://metrics.stapel.sh/api/v1/write"`)
	assert.Contains(t, first, `stapel.sh/system: "true"`)

	again, err := render(collector)
	require.NoError(t, err)
	assert.Equal(t, first, again)

	rotated, err := render(entities.MetricsCollector{PushURL: collector.PushURL, Key: "other"})
	require.NoError(t, err)
	assert.NotEqual(t, first, rotated)
}

// В общем кластере раздел организации берётся из меток пода, и только из них:
// под без меток не опрашивается. В кластере одной организации раздел выбирает
// платформа по ключу, меток раздела у серий нет.
func TestRenderShared(t *testing.T) {
	own, err := render(collector)
	require.NoError(t, err)
	assert.NotContains(t, own, "vm_account_id")

	shared, err := render(entities.MetricsCollector{PushURL: collector.PushURL, Key: collector.Key, Shared: true})
	require.NoError(t, err)
	assert.Contains(t, shared, "target_label: vm_account_id")
	assert.Contains(t, shared, "target_label: vm_project_id")
	assert.Contains(t, shared, `regex: \d+;\d+`)
	_, err = New().Objects(entities.MetricsCollector{PushURL: collector.PushURL, Key: collector.Key, Shared: true})
	require.NoError(t, err)
}

// TRA-605/AC-6: потребление подов собирается с kubelet; в общем кластере из
// ответа ноды остаются только namespace организации, чей раздел у цели.
func TestRenderPodConsumption(t *testing.T) {
	own, err := render(collector)
	require.NoError(t, err)
	assert.Contains(t, own, "metrics_path: /metrics/cadvisor")
	assert.Contains(t, own, "- role: node")
	assert.NotContains(t, own, "keep_if_equal")

	shared, err := render(entities.MetricsCollector{PushURL: collector.PushURL, Key: collector.Key, Shared: true})
	require.NoError(t, err)
	assert.Contains(t, shared, "metrics_path: /metrics/cadvisor")
	assert.NotContains(t, shared, "- role: node")
	assert.Contains(t, shared, "action: keep_if_equal")
	assert.Contains(t, shared, "target_label: stapel_organization_namespaces")
}

func TestDeploymentReady(t *testing.T) {
	d := &appsv1.Deployment{}
	assert.False(t, deploymentReady(d), "подов ещё нет")
	d.Status = appsv1.DeploymentStatus{Replicas: 1, UpdatedReplicas: 1}
	assert.False(t, deploymentReady(d))
	d.Status.AvailableReplicas = 1
	assert.True(t, deploymentReady(d))
}

// TRA-612/AC-1: поды СУБД платформы опрашиваются на порту metrics; в общем
// кластере — только с метками раздела, и занятое место на их томах остаётся
// из ответа kubelet лишь по namespace организации.
func TestRenderPostgres(t *testing.T) {
	own, err := render(collector)
	require.NoError(t, err)
	assert.Contains(t, own, "job_name: stapel-postgres")
	assert.Contains(t, own, "source_labels: [__meta_kubernetes_pod_label_cnpg_io_cluster]")
	assert.Contains(t, own, "job_name: stapel-volumes")
	assert.Contains(t, own, "regex: kubelet_volume_stats_(used|capacity|available)_bytes")

	shared, err := render(entities.MetricsCollector{PushURL: collector.PushURL, Key: collector.Key, Shared: true})
	require.NoError(t, err)
	assert.Equal(t, 4, strings.Count(shared, "target_label: vm_account_id\n")-strings.Count(shared, "stapel-services"))
	assert.Equal(t, 2, strings.Count(shared, "action: keep_if_equal"))
	assert.Contains(t, shared, `regex: '[od]([0-9a-f]{12})-.+'`)
}

// Сервис без SDK: по каждому работающему поду сервиса сборщик отдаёт серию up
// с сервисом и окружением из меток пода.
func TestRenderWorkloads(t *testing.T) {
	own, err := render(collector)
	require.NoError(t, err)
	assert.Contains(t, own, "job_name: stapel-workloads")
	assert.Contains(t, own, "source_labels: [__meta_kubernetes_pod_label_stapel_sh_environment]\n            target_label: environment")
	assert.Contains(t, own, "replacement: 127.0.0.1:8429")
}

// Сборщик читает задачи опроса при старте: новая версия манифеста меняет
// шаблон пода, и повтор установки перекатывает сборщик.
func TestRenderRolloutOnManifestChange(t *testing.T) {
	checksum := regexp.MustCompile(`stapel.sh/settings: (\S+)`)
	own, err := render(collector)
	require.NoError(t, err)
	shared, err := render(entities.MetricsCollector{PushURL: collector.PushURL, Key: collector.Key, Shared: true})
	require.NoError(t, err)
	require.Len(t, checksum.FindStringSubmatch(own), 2)
	assert.Len(t, checksum.FindStringSubmatch(own)[1], 16)
	assert.NotEqual(t, checksum.FindStringSubmatch(own)[1], checksum.FindStringSubmatch(shared)[1])
}
