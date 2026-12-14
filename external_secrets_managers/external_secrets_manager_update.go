package externalsecretsmanagers

import (
	"context"
	"fmt"

	httputils "github.com/fivetran/go-fivetran/http_utils"
)

// ExternalSecretsManagerUpdateService updates the config of an External Secrets Manager:
// PATCH /v1/external-secrets-managers/{esmId}. Only config can be updated; type, name and
// is_hybrid_deployment are fixed at creation. The API merges the config: a field that is not
// sent keeps its value, a field sent as null is removed, and an empty config is rejected.
// Send nulls with ExternalSecretsManagerConfig.Clear, or with nil values in ConfigCustom.
type ExternalSecretsManagerUpdateService struct {
	httputils.HttpService
	esmId        *string
	config       *ExternalSecretsManagerConfig
	configCustom *map[string]interface{}
}

func (s *ExternalSecretsManagerUpdateService) request() (*externalSecretsManagerUpdateRequest, error) {
	var config interface{}
	if s.config != nil {
		if err := s.config.validate(); err != nil {
			return nil, err
		}
		config = s.config.Request()
	}
	return &externalSecretsManagerUpdateRequest{Config: config}, nil
}

func (s *ExternalSecretsManagerUpdateService) requestCustom() *externalSecretsManagerUpdateRequest {
	var config interface{}
	if s.configCustom != nil {
		config = s.configCustom
	}
	return &externalSecretsManagerUpdateRequest{Config: config}
}

func (s *ExternalSecretsManagerUpdateService) EsmId(value string) *ExternalSecretsManagerUpdateService {
	s.esmId = &value
	return s
}

func (s *ExternalSecretsManagerUpdateService) Config(value *ExternalSecretsManagerConfig) *ExternalSecretsManagerUpdateService {
	s.config = value
	return s
}

func (s *ExternalSecretsManagerUpdateService) ConfigCustom(value *map[string]interface{}) *ExternalSecretsManagerUpdateService {
	s.configCustom = value
	return s
}

func (s *ExternalSecretsManagerUpdateService) do(ctx context.Context, userAgentSuffix *string, req, response any) error {
	if s.esmId == nil {
		return fmt.Errorf("missing required esmId")
	}
	url := fmt.Sprintf("/external-secrets-managers/%v", *s.esmId)
	return send(ctx, s.HttpService, userAgentSuffix, "PATCH", url, req, nil, 200, response)
}

func (s *ExternalSecretsManagerUpdateService) Do(ctx context.Context) (ExternalSecretsManagerResponse, error) {
	var response ExternalSecretsManagerResponse
	req, err := s.request()
	if err != nil {
		return response, err
	}
	err = s.do(ctx, nil, req, &response)
	return response, err
}

func (s *ExternalSecretsManagerUpdateService) DoWithUserAgentSuffix(ctx context.Context, userAgentSuffix string) (ExternalSecretsManagerResponse, error) {
	var response ExternalSecretsManagerResponse
	req, err := s.request()
	if err != nil {
		return response, err
	}
	err = s.do(ctx, &userAgentSuffix, req, &response)
	return response, err
}

func (s *ExternalSecretsManagerUpdateService) DoCustom(ctx context.Context) (ExternalSecretsManagerCustomResponse, error) {
	var response ExternalSecretsManagerCustomResponse
	err := s.do(ctx, nil, s.requestCustom(), &response)
	return response, err
}

func (s *ExternalSecretsManagerUpdateService) DoCustomWithUserAgentSuffix(ctx context.Context, userAgentSuffix string) (ExternalSecretsManagerCustomResponse, error) {
	var response ExternalSecretsManagerCustomResponse
	err := s.do(ctx, &userAgentSuffix, s.requestCustom(), &response)
	return response, err
}
