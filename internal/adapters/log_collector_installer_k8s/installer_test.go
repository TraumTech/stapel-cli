package logcollectorinstallerk8s

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"

	"github.com/TraumTech/paas-cli/internal/entities"
)

var collector = entities.LogCollector{PushURL: entities.DefaultLogPushURL, Key: "s3cret"}

// TRA-559/AC-4: в кластер попадает сборщик со своим ключом — и ничего сверх.
func TestObjects(t *testing.T) {
	objects, err := New().Objects(collector)
	require.NoError(t, err)
	assert.Equal(t, []entities.ManifestObject{
		{Kind: "Namespace", Name: "stapel-logs"},
		{Kind: "ServiceAccount", Namespace: "stapel-logs", Name: "collector"},
		{Kind: "ClusterRole", Name: "stapel-logs-collector"},
		{Kind: "ClusterRoleBinding", Name: "stapel-logs-collector"},
		{Kind: "Secret", Namespace: "stapel-logs", Name: "collector"},
		{Kind: "ConfigMap", Namespace: "stapel-logs", Name: "collector"},
		{Kind: "DaemonSet", Namespace: "stapel-logs", Name: "collector"},
	}, objects)
}

// Ключ лежит только в секрете; его смена меняет шаблон пода — сборщик
// перекатится и подхватит новый.
func TestRenderKeyAndRollout(t *testing.T) {
	first, err := render(collector)
	require.NoError(t, err)
	assert.Contains(t, first, "key: czNjcmV0")
	assert.NotContains(t, first, "s3cret")
	assert.Contains(t, first, `value: "https://logs.stapel.sh/insert/loki/api/v1/push?_stream_fields=namespace,app,container&disable_message_parsing=1"`)
	assert.Contains(t, first, `bearer_token = sys.env("LOGS_KEY")`)

	again, err := render(collector)
	require.NoError(t, err)
	assert.Equal(t, first, again)

	rotated, err := render(entities.LogCollector{PushURL: collector.PushURL, Key: "other"})
	require.NoError(t, err)
	assert.NotEqual(t, first, rotated)
}

// TRA-604/AC-1: в общем кластере раздел организации берётся из меток пода, и
// только из них; в кластере одной организации раздел ставит приёмный шлюз.
func TestRenderShared(t *testing.T) {
	own, err := render(collector)
	require.NoError(t, err)
	assert.NotContains(t, own, "stage.tenant")

	shared, err := render(entities.LogCollector{PushURL: collector.PushURL, Key: collector.Key, Shared: true})
	require.NoError(t, err)
	assert.Contains(t, shared, "stage.tenant")
	assert.Contains(t, shared, `regex         = "\\d+:\\d+"`)
	assert.NotEqual(t, own, shared)
	_, err = New().Objects(entities.LogCollector{PushURL: collector.PushURL, Key: collector.Key, Shared: true})
	require.NoError(t, err)
}

func TestDaemonSetReady(t *testing.T) {
	ds := &appsv1.DaemonSet{}
	assert.False(t, daemonSetReady(ds), "no nodes yet")
	ds.Status = appsv1.DaemonSetStatus{DesiredNumberScheduled: 2, UpdatedNumberScheduled: 2, NumberAvailable: 1}
	assert.False(t, daemonSetReady(ds))
	ds.Status.NumberAvailable = 2
	assert.True(t, daemonSetReady(ds))
}
