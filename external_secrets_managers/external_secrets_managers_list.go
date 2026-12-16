package externalsecretsmanagers

import (
	"context"
	"fmt"

	httputils "github.com/fivetran/go-fivetran/http_utils"
)

// ExternalSecretsManagersListService lists the External Secrets Managers in the account:
// GET /v1/external-secrets-managers. Items may be returned without config.
type ExternalSecretsManagersListService struct {
	httputils.HttpService
	limit  *int
	cursor *string
}

// Limit is the page size. The API accepts 1 to 1000; the default is 100.
func (s *ExternalSecretsManagersListService) Limit(value int) *ExternalSecretsManagersListService {
	s.limit = &value
	return s
}

func (s *ExternalSecretsManagersListService) Cursor(value string) *ExternalSecretsManagersListService {
	s.cursor = &value
	return s
}

func (s *ExternalSecretsManagersListService) do(ctx context.Context, userAgentSuffix *string) (ExternalSecretsManagerListResponse, error) {
	var response ExternalSecretsManagerListResponse

	var queries map[string]string = nil
	if s.cursor != nil || s.limit != nil {
		queries = make(map[string]string)
		if s.cursor != nil {
			queries["cursor"] = *s.cursor
		}
		if s.limit != nil {
			queries["limit"] = fmt.Sprintf("%v", *s.limit)
		}
	}
	err := send(ctx, s.HttpService, userAgentSuffix, "GET", "/external-secrets-managers", nil, queries, 200, &response)
	return response, err
}

func (s *ExternalSecretsManagersListService) Do(ctx context.Context) (ExternalSecretsManagerListResponse, error) {
	return s.do(ctx, nil)
}

func (s *ExternalSecretsManagersListService) DoWithUserAgentSuffix(ctx context.Context, userAgentSuffix string) (ExternalSecretsManagerListResponse, error) {
	return s.do(ctx, &userAgentSuffix)
}
