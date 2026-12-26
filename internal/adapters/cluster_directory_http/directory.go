// Package clusterdirectoryhttp — выходной адаптер: подключённые кластеры
// организации.
package clusterdirectoryhttp

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/TraumTech/paas-cli/internal/adapters/platformhttp"
	"github.com/TraumTech/paas-cli/internal/entities"
	"github.com/TraumTech/paas-cli/pkg/platformapiv2"
)

type Directory struct {
	client *platformapiv2.ClientWithResponses
}

func New(baseURL string, httpClient *http.Client) (*Directory, error) {
	client, err := platformapiv2.NewClientWithResponses(baseURL, platformapiv2.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("build platform client: %w", err)
	}
	return &Directory{client: client}, nil
}

func (d *Directory) ListClusters(ctx context.Context) ([]entities.ConnectedCluster, error) {
	resp, err := d.client.ListClustersWithResponse(ctx)
	if err != nil {
		return nil, platformhttp.RequestError(err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, platformhttp.StatusError(resp.StatusCode(), resp.Status(), resp.Body)
	}
	listed := platformapiv2.Value(resp.JSON200.Clusters)
	clusters := make([]entities.ConnectedCluster, 0, len(listed))
	for _, c := range listed {
		clusters = append(clusters, FromContract(c))
	}
	return clusters, nil
}

// FromContract переводит кластер из сообщения домена доставки: перечисления
// приходят именами с префиксом, связь подтверждена, если есть её время.
func FromContract(c platformapiv2.TraumtechPaasWorkloadsV1Cluster) entities.ConnectedCluster {
	topology := strings.ToLower(strings.TrimPrefix(string(platformapiv2.Value(c.Topology)), "CLUSTER_TOPOLOGY_"))
	return entities.ConnectedCluster{
		ID:        platformapiv2.Value(c.Id),
		Name:      platformapiv2.Value(c.Name),
		Endpoint:  platformapiv2.Value(c.Endpoint),
		Connected: platformapiv2.Value(c.LastContactAt) != "",
		Topology:  entities.ClusterTopology(topology),
	}
}
