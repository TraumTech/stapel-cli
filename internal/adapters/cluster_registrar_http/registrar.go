// Package clusterregistrarhttp — выходной адаптер: регистрация подключённого
// кластера на платформе. Токен уходит сюда один раз и обратно не возвращается.
package clusterregistrarhttp

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	clusterdirectoryhttp "github.com/TraumTech/paas-cli/internal/adapters/cluster_directory_http"
	"github.com/TraumTech/paas-cli/internal/adapters/platformhttp"
	"github.com/TraumTech/paas-cli/internal/entities"
	"github.com/TraumTech/paas-cli/pkg/platformapiv2"
)

type Registrar struct {
	client *platformapiv2.ClientWithResponses
}

func New(baseURL string, httpClient *http.Client) (*Registrar, error) {
	client, err := platformapiv2.NewClientWithResponses(baseURL, platformapiv2.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("build platform client: %w", err)
	}
	return &Registrar{client: client}, nil
}

func (r *Registrar) Register(
	ctx context.Context,
	name string,
	credential entities.ClusterCredential,
	topology entities.ClusterTopology,
) (*entities.ConnectedCluster, error) {
	declared := platformapiv2.ConnectClusterJSONBodyTopology("CLUSTER_TOPOLOGY_" + strings.ToUpper(string(topology)))
	resp, err := r.client.ConnectClusterWithResponse(ctx, platformapiv2.ConnectClusterJSONRequestBody{
		Name:          &name,
		Endpoint:      &credential.Endpoint,
		CaCertificate: &credential.CACertificate,
		Token:         &credential.Token,
		Topology:      &declared,
	})
	if err != nil {
		return nil, platformhttp.RequestError(err)
	}
	if resp.StatusCode() != http.StatusCreated || resp.JSON201 == nil {
		return nil, platformhttp.StatusError(resp.StatusCode(), resp.Status(), resp.Body)
	}

	cluster := clusterdirectoryhttp.FromContract(platformapiv2.Value(resp.JSON201.Cluster))
	return &cluster, nil
}
