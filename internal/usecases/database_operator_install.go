package usecases

import (
	"context"
	"fmt"
	"strings"

	"github.com/TraumTech/paas-cli/internal/entities"
)

type InstallOperatorInput struct {
	// Engine — тип СУБД, оператор которого ставится.
	Engine string
	// Context — контекст kubeconfig; пусто означает текущий.
	Context string
	// Kubeconfig — путь к файлу; пусто означает обычное разрешение.
	Kubeconfig string
	// Cluster — имя кластера на платформе. Пусто — единственный кластер
	// платформы; когда их несколько, имя обязательно.
	Cluster string
}

// InstallOperatorPlan — что команда собирается сделать в кластере.
type InstallOperatorPlan struct {
	Endpoint string
	// ClusterName — имя кластера на платформе.
	ClusterName string
	Operator    entities.DatabaseOperator
	Objects     []entities.ManifestObject
	// ServiceAccount — учётная запись платформы, которой достанется право.
	ServiceAccount string
}

type InstallOperatorConfirmFunc func(plan InstallOperatorPlan) (bool, error)

// InstallOperatorResult — итог: имя кластера для сообщения и отчёт по объектам.
type InstallOperatorResult struct {
	ClusterName string
	Report      entities.OperatorInstallReport
}

type InstallOperatorUseCase struct {
	operators DatabaseOperatorSource
	clusters  ClusterDirectory
	installer OperatorInstaller
}

func NewInstallOperator(o DatabaseOperatorSource, c ClusterDirectory, i OperatorInstaller) *InstallOperatorUseCase {
	return &InstallOperatorUseCase{operators: o, clusters: c, installer: i}
}

// Execute ставит оператор СУБД в кластер платформы доступом оператора:
// применяет манифест и выдаёт учётной записи платформы одно узкое право.
func (uc *InstallOperatorUseCase) Execute(
	ctx context.Context,
	input InstallOperatorInput,
	confirm InstallOperatorConfirmFunc,
) (*InstallOperatorResult, error) {
	if strings.TrimSpace(input.Engine) == "" {
		return nil, entities.ErrEmptyEngine
	}

	op, err := uc.operators.Operator(ctx, input.Engine)
	if err != nil {
		return nil, fmt.Errorf("get the operator from the platform: %w", err)
	}

	target, err := uc.installer.Target(input.Kubeconfig, input.Context)
	if err != nil {
		return nil, err
	}
	cluster, err := uc.platformCluster(ctx, input.Cluster)
	if err != nil {
		return nil, err
	}

	objects, err := uc.installer.Objects(op.Manifest)
	if err != nil {
		return nil, err
	}

	agreed, err := confirm(InstallOperatorPlan{
		Endpoint:       target.Endpoint,
		ClusterName:    cluster.Name,
		Operator:       *op,
		Objects:        objects,
		ServiceAccount: uc.installer.AccountName(),
	})
	if err != nil {
		return nil, err
	}
	if !agreed {
		return nil, entities.ErrCancelled
	}

	report, err := uc.installer.Install(ctx, input.Kubeconfig, input.Context, op)
	if err != nil {
		return nil, err
	}
	return &InstallOperatorResult{ClusterName: cluster.Name, Report: *report}, nil
}

// platformCluster выбирает кластер по имени: адрес из kubeconfig оператора
// платформе неизвестен, сверять его не с чем.
func (uc *InstallOperatorUseCase) platformCluster(ctx context.Context, name string) (*entities.PlatformCluster, error) {
	clusters, err := uc.clusters.ListClusters(ctx)
	if err != nil {
		return nil, fmt.Errorf("get the list of clusters: %w", err)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		if len(clusters) == 1 {
			return &clusters[0], nil
		}
		return nil, entities.ErrClusterNameRequired
	}
	for _, cluster := range clusters {
		if cluster.Name == name {
			return &cluster, nil
		}
	}
	return nil, fmt.Errorf("%w: %q", entities.ErrUnknownCluster, name)
}
