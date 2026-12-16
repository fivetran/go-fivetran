package externalsecretsmanagers

import (
	"context"

	httputils "github.com/fivetran/go-fivetran/http_utils"
)

// ExternalSecretsManagerCreateService creates an External Secrets Manager:
// POST /v1/external-secrets-managers.
type ExternalSecretsManagerCreateService struct {
	httputils.HttpService
	esmType            *string
	name               *string
	isHybridDeployment *bool
	config             *ExternalSecretsManagerConfig
	configCustom       *map[string]interface{}
}

func (s *ExternalSecretsManagerCreateService) requestBase() externalSecretsManagerCreateRequestBase {
	return externalSecretsManagerCreateRequestBase{
		Type:               s.esmType,
		Name:               s.name,
		IsHybridDeployment: s.isHybridDeployment,
	}
}

func (s *ExternalSecretsManagerCreateService) request() (*externalSecretsManagerCreateRequest, error) {
	var config interface{}
	if s.config != nil {
		if err := s.config.validate(); err != nil {
			return nil, err
		}
		config = s.config.Request()
	}
	return &externalSecretsManagerCreateRequest{
		externalSecretsManagerCreateRequestBase: s.requestBase(),
		Config:                                  config,
	}, nil
}

func (s *ExternalSecretsManagerCreateService) requestCustom() *externalSecretsManagerCreateRequest {
	var config interface{}
	if s.configCustom != nil {
		config = s.configCustom
	}
	return &externalSecretsManagerCreateRequest{
		externalSecretsManagerCreateRequestBase: s.requestBase(),
		Config:                                  config,
	}
}

// Type is the provider type: AWS_SECRET_MANAGER, AZURE_KEY_VAULT or HASHICORP_VAULT.
func (s *ExternalSecretsManagerCreateService) Type(value string) *ExternalSecretsManagerCreateService {
	s.esmType = &value
	return s
}

// Name must be unique within the account. It cannot be changed after creation.
func (s *ExternalSecretsManagerCreateService) Name(value string) *ExternalSecretsManagerCreateService {
	s.name = &value
	return s
}

func (s *ExternalSecretsManagerCreateService) IsHybridDeployment(value bool) *ExternalSecretsManagerCreateService {
	s.isHybridDeployment = &value
	return s
}

func (s *ExternalSecretsManagerCreateService) Config(value *ExternalSecretsManagerConfig) *ExternalSecretsManagerCreateService {
	s.config = value
	return s
}

func (s *ExternalSecretsManagerCreateService) ConfigCustom(value *map[string]interface{}) *ExternalSecretsManagerCreateService {
	s.configCustom = value
	return s
}

func (s *ExternalSecretsManagerCreateService) do(ctx context.Context, userAgentSuffix *string, req, response any) error {
	return send(ctx, s.HttpService, userAgentSuffix, "POST", "/external-secrets-managers", req, nil, 201, response)
}

func (s *ExternalSecretsManagerCreateService) Do(ctx context.Context) (ExternalSecretsManagerResponse, error) {
	var response ExternalSecretsManagerResponse
	req, err := s.request()
	if err != nil {
		return response, err
	}
	err = s.do(ctx, nil, req, &response)
	return response, err
}

func (s *ExternalSecretsManagerCreateService) DoWithUserAgentSuffix(ctx context.Context, userAgentSuffix string) (ExternalSecretsManagerResponse, error) {
	var response ExternalSecretsManagerResponse
	req, err := s.request()
	if err != nil {
		return response, err
	}
	err = s.do(ctx, &userAgentSuffix, req, &response)
	return response, err
}

func (s *ExternalSecretsManagerCreateService) DoCustom(ctx context.Context) (ExternalSecretsManagerCustomResponse, error) {
	var response ExternalSecretsManagerCustomResponse
	err := s.do(ctx, nil, s.requestCustom(), &response)
	return response, err
}

func (s *ExternalSecretsManagerCreateService) DoCustomWithUserAgentSuffix(ctx context.Context, userAgentSuffix string) (ExternalSecretsManagerCustomResponse, error) {
	var response ExternalSecretsManagerCustomResponse
	err := s.do(ctx, &userAgentSuffix, s.requestCustom(), &response)
	return response, err
}
