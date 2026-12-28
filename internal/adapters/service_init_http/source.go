// Package serviceinithttp — выходной адаптер команды init (TRA-586): что
// организация подключила на хостингах кода и создание сервиса поверх своего
// репозитория.
package serviceinithttp

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/TraumTech/paas-cli/internal/adapters/platformhttp"
	"github.com/TraumTech/paas-cli/internal/entities"
	"github.com/TraumTech/paas-cli/pkg/platformapi"
	"github.com/TraumTech/paas-cli/pkg/platformapiv2"
)

// Текст отказа платформы при занятом имени: 409 у создания сервиса бывает и по
// другим причинам, их платформа объясняет сама.
const nameTakenDetail = "service name already taken"

type Source struct {
	client *platformapi.ClientWithResponses
	v2     *platformapiv2.ClientWithResponses
}

func New(baseURL string, httpClient *http.Client) (*Source, error) {
	client, err := platformapi.NewClientWithResponses(baseURL, platformapi.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("build platform client: %w", err)
	}
	v2, err := platformapiv2.NewClientWithResponses(baseURL, platformapiv2.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("build platform client: %w", err)
	}
	return &Source{client: client, v2: v2}, nil
}

func (s *Source) Repositories(ctx context.Context) ([]entities.HostedRepository, error) {
	resp, err := s.v2.ListScmRepositoriesWithResponse(ctx)
	if err != nil {
		return nil, platformhttp.RequestError(err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, platformhttp.StatusError(resp.StatusCode(), resp.Status(), resp.Body)
	}
	listed := platformapiv2.Value(resp.JSON200.Repositories)
	repositories := make([]entities.HostedRepository, 0, len(listed))
	for _, r := range listed {
		repositories = append(repositories, entities.HostedRepository{
			FullName: platformapiv2.Value(r.FullName),
			URL:      platformapiv2.Value(r.RepoUrl),
			Attached: platformapiv2.Value(r.Attached),
		})
	}
	return repositories, nil
}

func (s *Source) Connections(ctx context.Context) ([]entities.HostingConnection, error) {
	resp, err := s.v2.ListScmConnectionsWithResponse(ctx)
	if err != nil {
		return nil, platformhttp.RequestError(err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, platformhttp.StatusError(resp.StatusCode(), resp.Status(), resp.Body)
	}
	listed := platformapiv2.Value(resp.JSON200.Connections)
	connections := make([]entities.HostingConnection, 0, len(listed))
	for _, c := range listed {
		connections = append(connections, entities.HostingConnection{
			Provider:     platformapiv2.Value(c.Provider),
			AccountLogin: platformapiv2.Value(c.AccountLogin),
		})
	}
	return connections, nil
}

func (s *Source) CreateFromRepository(ctx context.Context, name, repository string) (*entities.RegisteredService, error) {
	localSetup := true
	resp, err := s.client.CreateServiceWithResponse(ctx, platformapi.CreateServiceJSONRequestBody{
		Name:       name,
		Repository: &repository,
		LocalSetup: &localSetup,
	})
	if err != nil {
		return nil, platformhttp.RequestError(err)
	}
	if resp.StatusCode() == http.StatusConflict && strings.Contains(string(resp.Body), nameTakenDetail) {
		return nil, entities.ErrServiceNameTaken
	}
	if resp.StatusCode() != http.StatusCreated || resp.JSON201 == nil {
		return nil, platformhttp.StatusError(resp.StatusCode(), resp.Status(), resp.Body)
	}
	return &entities.RegisteredService{ID: resp.JSON201.Id.String(), Name: resp.JSON201.Name}, nil
}

func (s *Source) ServiceByRepository(ctx context.Context, repositoryURL string) (string, error) {
	resp, err := s.v2.ListServicesWithResponse(ctx)
	if err != nil {
		return "", platformhttp.RequestError(err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return "", platformhttp.StatusError(resp.StatusCode(), resp.Status(), resp.Body)
	}
	for _, service := range platformapiv2.Value(resp.JSON200) {
		if repoURL := platformapiv2.Value(service.RepoUrl); repoURL != "" && strings.EqualFold(repoURL, repositoryURL) {
			return platformapiv2.Value(service.Name), nil
		}
	}
	return "", nil
}
