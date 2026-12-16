package metadata_test

import (
	"context"
	"net/http"
	"testing"

	testutils "github.com/fivetran/go-fivetran/test_utils"
	"github.com/fivetran/go-fivetran/tests/mock"
)

func TestMetadataDetailsServiceExternalSecretsKeysConfig(t *testing.T) {
	ftClient, mockClient := testutils.CreateTestClient()
	handler := mockClient.When(http.MethodGet, "/v1/metadata/connector-types/postgres").
		ThenCall(func(req *http.Request) (*http.Response, error) {
			return mock.NewResponse(req, http.StatusOK, `{
				"code": "Success",
				"data": {
					"id": "postgres",
					"name": "PostgreSQL",
					"config": {"type": "object", "properties": {"password": {"type": "string"}}},
					"external_secrets_keys_config": {
						"type": "object",
						"properties": {
							"password": {"type": "string", "description": "Secret key for password"},
							"tunnel_password": {"type": "string"}
						}
					}
				}
			}`), nil
		})

	response, err := ftClient.NewMetadataDetails().Service("postgres").Do(context.Background())

	if err != nil {
		t.Fatal(err)
	}
	testutils.AssertEqual(t, handler.Interactions, 1)
	keys := response.Data.ExternalSecretsKeysConfig
	testutils.AssertIsNotNil(t, keys)
	testutils.AssertEqual(t, len(keys.Properties), 2)
	testutils.AssertEqual(t, keys.Properties["password"].Description, "Secret key for password")
}

func TestMetadataDetailsServiceWithoutExternalSecretsKeysConfig(t *testing.T) {
	ftClient, mockClient := testutils.CreateTestClient()
	handler := mockClient.When(http.MethodGet, "/v1/metadata/connector-types/postgres").
		ThenCall(func(req *http.Request) (*http.Response, error) {
			return mock.NewResponse(req, http.StatusOK, `{"code": "Success", "data": {"id": "postgres"}}`), nil
		})

	response, err := ftClient.NewMetadataDetails().Service("postgres").Do(context.Background())

	if err != nil {
		t.Fatal(err)
	}
	testutils.AssertEqual(t, handler.Interactions, 1)
	if response.Data.ExternalSecretsKeysConfig != nil {
		t.Errorf("expected nil ExternalSecretsKeysConfig, got %+v", response.Data.ExternalSecretsKeysConfig)
	}
}
