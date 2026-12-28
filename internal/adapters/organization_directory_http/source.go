// Package organizationdirectoryhttp — выходной адаптер: организации, где
// пользователь участник (TRA-588). Ходит клиентом без заголовка организации:
// перечень должен отвечать и тогда, когда сохранённый выбор устарел.
package organizationdirectoryhttp

import (
	"context"
	"fmt"
	"net/http"

	"github.com/TraumTech/paas-cli/internal/adapters/platformhttp"
	"github.com/TraumTech/paas-cli/internal/entities"
	"github.com/TraumTech/paas-cli/pkg/platformapiv2"
)

const noUser = "00000000-0000-0000-0000-000000000000"

type Source struct {
	client *platformapiv2.ClientWithResponses
}

func New(baseURL string, httpClient *http.Client) (*Source, error) {
	client, err := platformapiv2.NewClientWithResponses(baseURL, platformapiv2.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("build platform client: %w", err)
	}
	return &Source{client: client}, nil
}

func (s *Source) Organizations(ctx context.Context) ([]entities.Organization, error) {
	resp, err := s.client.ListOrganizationsWithResponse(ctx)
	if err != nil {
		return nil, platformhttp.RequestError(err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, platformhttp.StatusError(resp.StatusCode(), resp.Status(), resp.Body)
	}
	listed := platformapiv2.Value(resp.JSON200.Organizations)
	organizations := make([]entities.Organization, 0, len(listed))
	for _, o := range listed {
		owner := platformapiv2.Value(o.PersonalUserId)
		organizations = append(organizations, entities.Organization{
			ID:   platformapiv2.Value(o.Id),
			Name: platformapiv2.Value(o.Name),
			// Личная организация несёт своего владельца; у остальных его нет.
			Personal: owner != "" && owner != noUser,
		})
	}
	return organizations, nil
}
