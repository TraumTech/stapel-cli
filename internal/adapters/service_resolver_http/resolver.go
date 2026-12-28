package serviceresolverhttp

import (
	"context"
	"fmt"
	"net/http"

	"github.com/TraumTech/paas-cli/internal/adapters/platformhttp"
	"github.com/TraumTech/paas-cli/pkg/platformapiv2"
)

// Resolver находит id сервисов платформы по именам через список сервисов
// организации: манифест адресует продьюсеров по имени, а платформа — по id.
// Один запрос на весь манифест, отбор по имени — на стороне CLI.
type Resolver struct {
	client *platformapiv2.ClientWithResponses
}

func New(baseURL string, httpClient *http.Client) (*Resolver, error) {
	client, err := platformapiv2.NewClientWithResponses(baseURL, platformapiv2.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("build platform client: %w", err)
	}
	return &Resolver{client: client}, nil
}

func (r *Resolver) ResolveIDs(ctx context.Context, names []string) (map[string]string, error) {
	resp, err := r.client.ListServicesWithResponse(ctx)
	if err != nil {
		return nil, platformhttp.RequestError(err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, fmt.Errorf("the platform responded %s", resp.Status())
	}
	wanted := make(map[string]struct{}, len(names))
	for _, name := range names {
		wanted[name] = struct{}{}
	}
	ids := make(map[string]string, len(names))
	for _, svc := range platformapiv2.Value(resp.JSON200) {
		name := platformapiv2.Value(svc.Name)
		if _, ok := wanted[name]; !ok {
			continue
		}
		ids[name] = platformapiv2.Value(svc.Id)
	}
	return ids, nil
}
