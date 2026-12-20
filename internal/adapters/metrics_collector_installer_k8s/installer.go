// Package metricscollectorinstallerk8s — выходной адаптер: ставит в кластер
// приложений сборщик метрик сервисов доступом владельца (TRA-605).
//
// Манифест зашит в CLI: в нём нет ничего, что знает только платформа, — адрес
// приёма и ключ приходят параметрами команды.
package metricscollectorinstallerk8s

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"text/template"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/TraumTech/paas-cli/internal/adapters/kubeconfig"
	operatorinstallerk8s "github.com/TraumTech/paas-cli/internal/adapters/operator_installer_k8s"
	"github.com/TraumTech/paas-cli/internal/entities"
	"github.com/TraumTech/paas-cli/internal/usecases"
)

const (
	namespace   = "stapel-metrics"
	deployment  = "collector"
	waitTimeout = 3 * time.Minute
	pollEvery   = 2 * time.Second
)

//go:embed collector.yaml
var manifestSource string

var manifestTemplate = template.Must(template.New("collector").Parse(manifestSource))

type Installer struct {
	objects *operatorinstallerk8s.Installer
}

func New() *Installer { return &Installer{objects: operatorinstallerk8s.New()} }

var _ usecases.MetricsCollectorInstaller = (*Installer)(nil)

func (i *Installer) Target(kubeconfigPath, contextName string) (*usecases.ClusterTarget, error) {
	return i.objects.Target(kubeconfigPath, contextName)
}

func (i *Installer) Objects(collector entities.MetricsCollector) ([]entities.ManifestObject, error) {
	manifest, err := render(collector)
	if err != nil {
		return nil, err
	}
	return i.objects.Objects(manifest)
}

func (i *Installer) Install(ctx context.Context, kubeconfigPath, contextName string, collector entities.MetricsCollector) (*entities.OperatorInstallReport, error) {
	manifest, err := render(collector)
	if err != nil {
		return nil, err
	}
	report, err := i.objects.Apply(ctx, kubeconfigPath, contextName, manifest)
	var denied *operatorinstallerk8s.AccessDenied
	if errors.As(err, &denied) {
		return nil, fmt.Errorf("%w (%s): %s", entities.ErrMetricsCollectorInstallDenied, denied.Action, denied.Reason)
	}
	if err != nil {
		return nil, err
	}

	config, _, err := kubeconfig.Load(kubeconfigPath, contextName)
	if err != nil {
		return nil, err
	}
	client, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("connect to the cluster: %w", err)
	}
	if err := waitReady(ctx, client); err != nil {
		return nil, err
	}
	return report, nil
}

func render(collector entities.MetricsCollector) (string, error) {
	// Под читает ключ, адрес и задачи опроса только при старте: их смена должна
	// перекатить сборщик, поэтому отпечаток всего манифеста лежит в шаблоне пода.
	values := map[string]any{
		"PushURL":   strconv.Quote(collector.PushURL),
		"KeyBase64": base64.StdEncoding.EncodeToString([]byte(collector.Key)),
		"Checksum":  "",
		"Shared":    collector.Shared,
	}
	var unsigned bytes.Buffer
	if err := manifestTemplate.Execute(&unsigned, values); err != nil {
		return "", fmt.Errorf("build the collector manifest: %w", err)
	}
	sum := sha256.Sum256(unsigned.Bytes())
	values["Checksum"] = hex.EncodeToString(sum[:8])
	var out bytes.Buffer
	if err := manifestTemplate.Execute(&out, values); err != nil {
		return "", fmt.Errorf("build the collector manifest: %w", err)
	}
	return out.String(), nil
}

func waitReady(ctx context.Context, client kubernetes.Interface) error {
	deadline := time.Now().Add(waitTimeout)
	for {
		d, err := client.AppsV1().Deployments(namespace).Get(ctx, deployment, metav1.GetOptions{})
		if err != nil {
			return fmt.Errorf("read the collector status: %w", err)
		}
		if deploymentReady(d) {
			return nil
		}
		if time.Now().After(deadline) {
			return entities.ErrMetricsCollectorNotReady
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(pollEvery):
		}
	}
}

func deploymentReady(d *appsv1.Deployment) bool {
	return d.Status.ObservedGeneration >= d.Generation &&
		d.Status.UpdatedReplicas > 0 &&
		d.Status.UpdatedReplicas == d.Status.Replicas &&
		d.Status.AvailableReplicas == d.Status.Replicas
}
