package protocolsourcehttp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"github.com/TraumTech/paas-cli/internal/adapters/platformhttp"
	"github.com/TraumTech/paas-cli/internal/entities"
	"github.com/TraumTech/paas-cli/pkg/platformapi"
	"github.com/TraumTech/paas-cli/pkg/platformapiv2"
)

// Source тянет опубликованный протокол сервиса из API платформы через
// сгенерированные из контрактов клиенты. Имя сервиса (для раскладки на диске)
// берётся из карточки сервиса второй версии API, сам контракт — из
// GET /services/{id}/protocol. Сужение до методов выполняет платформа (CLI-09):
// methods уходят параметром запроса, CLI получает уже частичный контракт.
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
		return nil, fmt.Errorf("build platform v2 client: %w", err)
	}
	return &Source{client: client, v2: v2}, nil
}

func (s *Source) FetchProtocol(ctx context.Context, serviceID string, methods, attributes []string) (*entities.Protocol, bool, bool, error) {
	id, err := uuid.Parse(serviceID)
	if err != nil {
		return nil, false, false, fmt.Errorf("invalid service id %q: %w", serviceID, err)
	}

	svc, err := s.v2.GetServiceWithResponse(ctx, id.String())
	if err != nil {
		return nil, false, false, platformhttp.RequestError(err)
	}
	switch svc.StatusCode() {
	case http.StatusOK:
	case http.StatusNotFound:
		return nil, false, false, entities.ErrServiceNotFound
	default:
		return nil, false, false, fmt.Errorf("the platform responded %s", svc.Status())
	}
	if svc.JSON200 == nil {
		return nil, false, false, fmt.Errorf("the platform did not return the service name")
	}
	serviceName := platformapiv2.Value(svc.JSON200.Name)
	if serviceName == "" {
		return nil, false, false, fmt.Errorf("the platform did not return the service name")
	}

	params := &platformapi.GetProtocolParams{}
	if len(methods) > 0 {
		params.Methods = &methods
	}
	if len(attributes) > 0 {
		params.Attributes = &attributes
	}
	proto, err := s.client.GetProtocolWithResponse(ctx, id, params)
	if err != nil {
		return nil, false, false, platformhttp.RequestError(err)
	}
	switch proto.StatusCode() {
	case http.StatusOK:
	case http.StatusBadRequest:
		// Платформа отклонила сужение (метод или атрибут не найден в контракте) —
		// доносим её сообщение, а не молча неполный срез.
		if p := proto.ApplicationproblemJSONDefault; p != nil && p.Detail != nil && *p.Detail != "" {
			return nil, false, false, fmt.Errorf("the platform rejected the contract request: %s", *p.Detail)
		}
		return nil, false, false, fmt.Errorf("the platform responded %s", proto.Status())
	case http.StatusNotFound:
		return nil, false, false, entities.ErrServiceNotFound
	default:
		return nil, false, false, fmt.Errorf("the platform responded %s", proto.Status())
	}
	view := proto.JSON200
	if view == nil || !view.Published {
		return nil, false, false, entities.ErrProtocolNotPublished
	}

	// Неизвестный CLI формат — честная ошибка, а не контракт, разложенный как
	// попало: старый бинарь не должен молча портить раскладку нового формата.
	formatName := ""
	if view.Format != nil {
		formatName = *view.Format
	}
	format, err := entities.ParseProtocolFormat(formatName)
	if err != nil {
		return nil, false, false, err
	}

	// Документ приходит в родном для формата виде: OpenAPI — JSON-объектом в
	// document, gRPC — .proto-исходником в document_text (PRT-17).
	var document []byte
	if format == entities.ProtocolFormatGRPC {
		if view.DocumentText != nil {
			document = []byte(*view.DocumentText)
		}
	} else {
		if document, err = json.Marshal(view.Document); err != nil {
			return nil, false, false, fmt.Errorf("serializing the contract: %w", err)
		}
	}

	protocol := &entities.Protocol{
		ServiceID:   serviceID,
		ServiceName: serviceName,
		Format:      format,
		Document:    document,
	}
	if view.VersionNumber != nil {
		protocol.VersionNumber = int(*view.VersionNumber)
	}
	narrowingSkipped := view.NarrowingSkipped != nil && *view.NarrowingSkipped
	attributeNarrowingSkipped := view.AttributeNarrowingSkipped != nil && *view.AttributeNarrowingSkipped
	return protocol, narrowingSkipped, attributeNarrowingSkipped, nil
}
