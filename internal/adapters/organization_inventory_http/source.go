// Package organizationinventoryhttp — выходной адаптер: что заведено в
// организации (доменные зоны, СУБД и хранилища) для сверки файла сервиса
// (TRA-556). Только чтение.
package organizationinventoryhttp

import (
	"context"
	"fmt"
	"net/http"

	"github.com/TraumTech/paas-cli/internal/adapters/platformhttp"
	"github.com/TraumTech/paas-cli/internal/entities"
	"github.com/TraumTech/paas-cli/pkg/platformapiv2"
)

type Source struct {
	v2 *platformapiv2.ClientWithResponses
}

func New(baseURL string, httpClient *http.Client) (*Source, error) {
	v2, err := platformapiv2.NewClientWithResponses(baseURL, platformapiv2.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("build platform client: %w", err)
	}
	return &Source{v2: v2}, nil
}

func (s *Source) Inventory(ctx context.Context) (*entities.Inventory, error) {
	inventory := &entities.Inventory{}

	zones, err := s.v2.ListDomainZonesWithResponse(ctx)
	if err != nil {
		return nil, platformhttp.RequestError(err)
	}
	if zones.StatusCode() != http.StatusOK || zones.JSON200 == nil {
		return nil, platformhttp.StatusError(zones.StatusCode(), zones.Status(), zones.Body)
	}
	for _, z := range platformapiv2.Value(zones.JSON200.Zones) {
		inventory.Zones = append(inventory.Zones, platformapiv2.Value(z.Slug))
	}

	servers, err := s.v2.ListDatabaseServersWithResponse(ctx)
	if err != nil {
		return nil, platformhttp.RequestError(err)
	}
	if servers.StatusCode() != http.StatusOK || servers.JSON200 == nil {
		return nil, platformhttp.StatusError(servers.StatusCode(), servers.Status(), servers.Body)
	}
	for _, server := range platformapiv2.Value(servers.JSON200.Servers) {
		inventory.Servers = append(inventory.Servers, platformapiv2.Value(server.Name))
	}
	return inventory, nil
}
