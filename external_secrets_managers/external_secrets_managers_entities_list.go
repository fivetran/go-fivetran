package externalsecretsmanagers

import (
	"context"

	httputils "github.com/fivetran/go-fivetran/http_utils"
)

// ExternalSecretsManagersEntitiesListService lists the connections and destinations that use
// any External Secrets Manager in the account: GET /v1/external-secrets-managers-entities.
// The API returns all items in one page.
type ExternalSecretsManagersEntitiesListService struct {
	httputils.HttpService
	esmId      *string
	entityType *string
}

// EsmId filters by External Secrets Manager.
func (s *ExternalSecretsManagersEntitiesListService) EsmId(value string) *ExternalSecretsManagersEntitiesListService {
	s.esmId = &value
	return s
}

// Type filters by entity type: source, destination or all. The filter values are lowercase,
// while the Type of the returned entities is uppercase: SOURCE or DESTINATION.
func (s *ExternalSecretsManagersEntitiesListService) Type(value string) *ExternalSecretsManagersEntitiesListService {
	s.entityType = &value
	return s
}

func (s *ExternalSecretsManagersEntitiesListService) do(ctx context.Context, userAgentSuffix *string) (ExternalSecretsManagerEntitiesListResponse, error) {
	var response ExternalSecretsManagerEntitiesListResponse

	var queries map[string]string = nil
	if s.esmId != nil || s.entityType != nil {
		queries = make(map[string]string)
		if s.esmId != nil {
			queries["esm_id"] = *s.esmId
		}
		if s.entityType != nil {
			queries["type"] = *s.entityType
		}
	}
	err := send(ctx, s.HttpService, userAgentSuffix, "GET", "/external-secrets-managers-entities", nil, queries, 200, &response)
	return response, err
}

func (s *ExternalSecretsManagersEntitiesListService) Do(ctx context.Context) (ExternalSecretsManagerEntitiesListResponse, error) {
	return s.do(ctx, nil)
}

func (s *ExternalSecretsManagersEntitiesListService) DoWithUserAgentSuffix(ctx context.Context, userAgentSuffix string) (ExternalSecretsManagerEntitiesListResponse, error) {
	return s.do(ctx, &userAgentSuffix)
}
