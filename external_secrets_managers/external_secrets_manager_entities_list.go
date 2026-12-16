package externalsecretsmanagers

import (
	"context"
	"fmt"

	httputils "github.com/fivetran/go-fivetran/http_utils"
)

// ExternalSecretsManagerEntitiesListService lists the connections and destinations that use
// one External Secrets Manager: GET /v1/external-secrets-managers/{esmId}/entities.
// The API returns all items in one page.
type ExternalSecretsManagerEntitiesListService struct {
	httputils.HttpService
	esmId      *string
	entityType *string
}

func (s *ExternalSecretsManagerEntitiesListService) EsmId(value string) *ExternalSecretsManagerEntitiesListService {
	s.esmId = &value
	return s
}

// Type filters by entity type: source, destination or all. The filter values are lowercase,
// while the Type of the returned entities is uppercase: SOURCE or DESTINATION.
func (s *ExternalSecretsManagerEntitiesListService) Type(value string) *ExternalSecretsManagerEntitiesListService {
	s.entityType = &value
	return s
}

func (s *ExternalSecretsManagerEntitiesListService) do(ctx context.Context, userAgentSuffix *string) (ExternalSecretsManagerEntitiesListResponse, error) {
	var response ExternalSecretsManagerEntitiesListResponse
	if s.esmId == nil {
		return response, fmt.Errorf("missing required esmId")
	}

	var queries map[string]string = nil
	if s.entityType != nil {
		queries = map[string]string{"type": *s.entityType}
	}
	url := fmt.Sprintf("/external-secrets-managers/%v/entities", *s.esmId)
	err := send(ctx, s.HttpService, userAgentSuffix, "GET", url, nil, queries, 200, &response)
	return response, err
}

func (s *ExternalSecretsManagerEntitiesListService) Do(ctx context.Context) (ExternalSecretsManagerEntitiesListResponse, error) {
	return s.do(ctx, nil)
}

func (s *ExternalSecretsManagerEntitiesListService) DoWithUserAgentSuffix(ctx context.Context, userAgentSuffix string) (ExternalSecretsManagerEntitiesListResponse, error) {
	return s.do(ctx, &userAgentSuffix)
}
