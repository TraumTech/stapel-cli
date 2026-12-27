// Package clusterdirectoryhttp — выходной адаптер: кластеры платформы.
package clusterdirectoryhttp

import (
	"context"
	"fmt"
	"net/http"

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

func (d *Directory) ListClusters(ctx context.Context) ([]entities.PlatformCluster, error) {
	resp, err := d.client.ListClustersWithResponse(ctx)
	if err != nil {
		return nil, platformhttp.RequestError(err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, platformhttp.StatusError(resp.StatusCode(), resp.Status(), resp.Body)
	}
	listed := platformapiv2.Value(resp.JSON200.Clusters)
	clusters := make([]entities.PlatformCluster, 0, len(listed))
	for _, c := range listed {
		clusters = append(clusters, FromContract(c))
	}
	return clusters, nil
}

// FromContract переводит кластер из сообщения домена доставки: связь
// подтверждена, если есть её время.
func FromContract(c platformapiv2.TraumtechPaasWorkloadsV1Cluster) entities.PlatformCluster {
	return entities.PlatformCluster{
		ID:        platformapiv2.Value(c.Id),
		Name:      platformapiv2.Value(c.Name),
		Connected: platformapiv2.Value(c.LastContactAt) != "",
	}
}
