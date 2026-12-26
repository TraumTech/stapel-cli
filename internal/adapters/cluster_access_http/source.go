// Package clusteraccesshttp — выходной адаптер: какие права платформа просит в
// подключаемом кластере. Список приходит от неё, а не зашит в CLI: иначе он
// устарел бы с первым изменением требований, а команда об этом не узнала бы.
package clusteraccesshttp

import (
	"context"
	"fmt"
	"net/http"

	"github.com/TraumTech/paas-cli/internal/adapters/platformhttp"
	"github.com/TraumTech/paas-cli/internal/entities"
	"github.com/TraumTech/paas-cli/pkg/platformapiv2"
)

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

func (s *Source) RequiredAccess(ctx context.Context) ([]entities.AccessRule, error) {
	resp, err := s.client.GetClusterRequiredAccessWithResponse(ctx)
	if err != nil {
		return nil, platformhttp.RequestError(err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, platformhttp.StatusError(resp.StatusCode(), resp.Status(), resp.Body)
	}

	listed := platformapiv2.Value(resp.JSON200.Rules)
	rules := make([]entities.AccessRule, 0, len(listed))
	for _, rule := range listed {
		rules = append(rules, entities.AccessRule{
			APIGroups: platformapiv2.Value(rule.ApiGroups),
			Resources: platformapiv2.Value(rule.Resources),
			Verbs:     platformapiv2.Value(rule.Verbs),
			Comment:   platformapiv2.Value(rule.Comment),
		})
	}
	return rules, nil
}
