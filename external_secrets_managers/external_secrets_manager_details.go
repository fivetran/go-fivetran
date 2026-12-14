package externalsecretsmanagers

import (
	"context"
	"fmt"

	httputils "github.com/fivetran/go-fivetran/http_utils"
)

// ExternalSecretsManagerDetailsService returns an External Secrets Manager:
// GET /v1/external-secrets-managers/{esmId}.
type ExternalSecretsManagerDetailsService struct {
	httputils.HttpService
	esmId *string
}

func (s *ExternalSecretsManagerDetailsService) EsmId(value string) *ExternalSecretsManagerDetailsService {
	s.esmId = &value
	return s
}

func (s *ExternalSecretsManagerDetailsService) do(ctx context.Context, userAgentSuffix *string, response any) error {
	if s.esmId == nil {
		return fmt.Errorf("missing required esmId")
	}
	url := fmt.Sprintf("/external-secrets-managers/%v", *s.esmId)
	return send(ctx, s.HttpService, userAgentSuffix, "GET", url, nil, nil, 200, response)
}

func (s *ExternalSecretsManagerDetailsService) Do(ctx context.Context) (ExternalSecretsManagerResponse, error) {
	var response ExternalSecretsManagerResponse
	err := s.do(ctx, nil, &response)
	return response, err
}

func (s *ExternalSecretsManagerDetailsService) DoWithUserAgentSuffix(ctx context.Context, userAgentSuffix string) (ExternalSecretsManagerResponse, error) {
	var response ExternalSecretsManagerResponse
	err := s.do(ctx, &userAgentSuffix, &response)
	return response, err
}

func (s *ExternalSecretsManagerDetailsService) DoCustom(ctx context.Context) (ExternalSecretsManagerCustomResponse, error) {
	var response ExternalSecretsManagerCustomResponse
	err := s.do(ctx, nil, &response)
	return response, err
}

func (s *ExternalSecretsManagerDetailsService) DoCustomWithUserAgentSuffix(ctx context.Context, userAgentSuffix string) (ExternalSecretsManagerCustomResponse, error) {
	var response ExternalSecretsManagerCustomResponse
	err := s.do(ctx, &userAgentSuffix, &response)
	return response, err
}
