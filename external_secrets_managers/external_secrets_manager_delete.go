package externalsecretsmanagers

import (
	"context"
	"fmt"

	"github.com/fivetran/go-fivetran/common"
	httputils "github.com/fivetran/go-fivetran/http_utils"
)

// ExternalSecretsManagerDeleteService deletes an External Secrets Manager:
// DELETE /v1/external-secrets-managers/{esmId}. The API returns 400 while the instance is
// still used by a connection or destination; ExternalSecretsManagerEntitiesListService lists them.
type ExternalSecretsManagerDeleteService struct {
	httputils.HttpService
	esmId *string
}

func (s *ExternalSecretsManagerDeleteService) EsmId(value string) *ExternalSecretsManagerDeleteService {
	s.esmId = &value
	return s
}

func (s *ExternalSecretsManagerDeleteService) do(ctx context.Context, userAgentSuffix *string) (common.CommonResponse, error) {
	var response common.CommonResponse
	if s.esmId == nil {
		return response, fmt.Errorf("missing required esmId")
	}
	url := fmt.Sprintf("/external-secrets-managers/%v", *s.esmId)
	err := send(ctx, s.HttpService, userAgentSuffix, "DELETE", url, nil, nil, 200, &response)
	return response, err
}

func (s *ExternalSecretsManagerDeleteService) Do(ctx context.Context) (common.CommonResponse, error) {
	return s.do(ctx, nil)
}

func (s *ExternalSecretsManagerDeleteService) DoWithUserAgentSuffix(ctx context.Context, userAgentSuffix string) (common.CommonResponse, error) {
	return s.do(ctx, &userAgentSuffix)
}
