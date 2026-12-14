package externalsecretsmanagers

import "github.com/fivetran/go-fivetran/common"

// ExternalSecretsManagerBase holds the fields returned for every External Secrets Manager.
// List items are decoded into this type, so config is not read even if the API returns it.
type ExternalSecretsManagerBase struct {
	Id                 string `json:"id"`
	Type               string `json:"type"`
	Name               string `json:"name"`
	IsHybridDeployment *bool  `json:"is_hybrid_deployment"`
	CreatedAt          string `json:"created_at"`
	UpdatedAt          string `json:"updated_at"`
}

type ExternalSecretsManagerResponse struct {
	common.CommonResponse
	Data struct {
		ExternalSecretsManagerBase
		Config ExternalSecretsManagerConfigResponse `json:"config"`
	} `json:"data"`
}

type ExternalSecretsManagerCustomResponse struct {
	common.CommonResponse
	Data struct {
		ExternalSecretsManagerBase
		Config map[string]interface{} `json:"config"`
	} `json:"data"`
}

type ExternalSecretsManagerListResponse struct {
	common.CommonResponse
	Data struct {
		Items      []ExternalSecretsManagerBase `json:"items"`
		NextCursor string                       `json:"next_cursor"`
	} `json:"data"`
}

// ExternalSecretsManagerEntity is a connection (Type SOURCE) or destination (Type DESTINATION)
// that uses an External Secrets Manager. Type is uppercase, unlike the lowercase Type filter
// of the entities list services.
type ExternalSecretsManagerEntity struct {
	Id              string `json:"id"`
	Type            string `json:"type"`
	Name            string `json:"name"`
	Enabled         *bool  `json:"enabled"`
	SecretManagerId string `json:"secret_manager_id"`
	CreatedAt       string `json:"created_at"`
}

type ExternalSecretsManagerEntitiesListResponse struct {
	common.CommonResponse
	Data struct {
		Items      []ExternalSecretsManagerEntity `json:"items"`
		NextCursor string                         `json:"next_cursor"`
	} `json:"data"`
}

type externalSecretsManagerCreateRequestBase struct {
	Type               *string `json:"type,omitempty"`
	Name               *string `json:"name,omitempty"`
	IsHybridDeployment *bool   `json:"is_hybrid_deployment,omitempty"`
}

type externalSecretsManagerCreateRequest struct {
	externalSecretsManagerCreateRequestBase
	Config any `json:"config,omitempty"`
}

type externalSecretsManagerUpdateRequest struct {
	Config any `json:"config,omitempty"`
}
