package externalsecretsmanagers_test

import (
	"context"
	"net/http"
	"testing"

	fivetran "github.com/fivetran/go-fivetran"
	"github.com/fivetran/go-fivetran/common"
	esm "github.com/fivetran/go-fivetran/external_secrets_managers"
	testutils "github.com/fivetran/go-fivetran/test_utils"
	"github.com/fivetran/go-fivetran/tests/mock"
)

const (
	esmId           = "lucky_tiger"
	esmPath         = "/v1/external-secrets-managers"
	esmItemPath     = "/v1/external-secrets-managers/lucky_tiger"
	esmEntitiesPath = "/v1/external-secrets-managers/lucky_tiger/entities"
	esmAllEntities  = "/v1/external-secrets-managers-entities"
	esmUASuffix     = "fivetran_external_secrets_manager"
)

func prepareAwsResponse(message string) string {
	return `{
		"code": "Success",
		"message": "` + message + `",
		"data": {
			"id": "lucky_tiger",
			"type": "AWS_SECRET_MANAGER",
			"name": "My AWS Secrets Manager",
			"is_hybrid_deployment": false,
			"created_at": "2024-01-01T00:00:00.000000Z",
			"updated_at": "2024-06-01T00:00:00.000000Z",
			"config": {
				"role_arn": "arn:aws:iam::123456789012:role/FivetranRole",
				"external_id": "fivetran_external_id",
				"fake_field": "unmapped-value"
			}
		}
	}`
}

func prepareVaultResponse() string {
	return `{
		"code": "Success",
		"data": {
			"id": "lucky_tiger",
			"type": "HASHICORP_VAULT",
			"name": "My Vault",
			"is_hybrid_deployment": true,
			"created_at": "2024-01-01T00:00:00.000000Z",
			"updated_at": null,
			"config": {
				"vault_address": "https://vault.example.com:8200",
				"vault_auth_method": "KUBERNETES_JWT_OIDC",
				"vault_role": "fivetran",
				"vault_path": "secret/data/fivetran",
				"mount": "kubernetes",
				"namespace": "admin"
			}
		}
	}`
}

func prepareEntitiesResponse() string {
	return `{
		"code": "Success",
		"data": {
			"items": [
				{
					"id": "connection_id",
					"type": "SOURCE",
					"name": "my_schema",
					"enabled": true,
					"secret_manager_id": "lucky_tiger",
					"created_at": "2024-01-01T00:00:00.000000Z"
				},
				{
					"id": "destination_id",
					"type": "DESTINATION",
					"name": "my_group",
					"enabled": false,
					"secret_manager_id": "lucky_tiger",
					"created_at": "2024-02-01T00:00:00.000000Z"
				}
			],
			"next_cursor": null
		}
	}`
}

func newTestClient() (*fivetran.Client, *mock.HttpClient) {
	ftClient, mockClient := testutils.CreateTestClient()
	ftClient.CustomUserAgent("terraform-provider-fivetran/1.9.37")
	return ftClient, mockClient
}

func suffixCases() map[string]*string {
	suffix := esmUASuffix
	return map[string]*string{"WithoutUserAgentSuffix": nil, "WithUserAgentSuffix": &suffix}
}

// withUserAgent wraps a handler with a User-Agent check: the suffix is expected
// at the end when it is set, and the client's own User-Agent otherwise.
func withUserAgent(t *testing.T, suffix *string, next mock.HandlerFunc) mock.HandlerFunc {
	return func(req *http.Request) (*http.Response, error) {
		expected := fivetran.DefaultUserAgent + " terraform-provider-fivetran/1.9.37"
		if suffix != nil {
			expected += " " + *suffix
		}
		testutils.AssertEqual(t, req.Header.Get("User-Agent"), expected)
		return next(req)
	}
}

func assertSingleInteraction(t *testing.T, mockClient *mock.HttpClient, handler *mock.Handler) {
	interactions := mockClient.Interactions()
	testutils.AssertEqual(t, len(interactions), 1)
	testutils.AssertEqual(t, interactions[0].Handler, handler)
	testutils.AssertEqual(t, handler.Interactions, 1)
}

func assertAwsBase(t *testing.T, data esm.ExternalSecretsManagerBase) {
	testutils.AssertEqual(t, data.Id, esmId)
	testutils.AssertEqual(t, data.Type, "AWS_SECRET_MANAGER")
	testutils.AssertEqual(t, data.Name, "My AWS Secrets Manager")
	testutils.AssertEqual(t, *data.IsHybridDeployment, false)
	testutils.AssertEqual(t, data.CreatedAt, "2024-01-01T00:00:00.000000Z")
	testutils.AssertEqual(t, data.UpdatedAt, "2024-06-01T00:00:00.000000Z")
}

func assertAwsResponse(t *testing.T, response esm.ExternalSecretsManagerResponse) {
	testutils.AssertEqual(t, response.Code, "Success")
	assertAwsBase(t, response.Data.ExternalSecretsManagerBase)
	testutils.AssertEqual(t, response.Data.Config.RoleArn, "arn:aws:iam::123456789012:role/FivetranRole")
	testutils.AssertEqual(t, response.Data.Config.ExternalId, "fivetran_external_id")
}

func assertAwsCustomResponse(t *testing.T, response esm.ExternalSecretsManagerCustomResponse) {
	testutils.AssertEqual(t, response.Code, "Success")
	assertAwsBase(t, response.Data.ExternalSecretsManagerBase)
	testutils.AssertKey(t, "role_arn", response.Data.Config, "arn:aws:iam::123456789012:role/FivetranRole")
	testutils.AssertKey(t, "external_id", response.Data.Config, "fivetran_external_id")
	testutils.AssertKey(t, "fake_field", response.Data.Config, "unmapped-value")
}

func TestExternalSecretsManagerCreateService(t *testing.T) {
	for name, suffix := range suffixCases() {
		t.Run(name, func(t *testing.T) {
			ftClient, mockClient := newTestClient()
			handler := mockClient.When(http.MethodPost, esmPath).ThenCall(withUserAgent(t, suffix,
				func(req *http.Request) (*http.Response, error) {
					body := testutils.RequestBodyToJson(t, req)
					testutils.AssertKey(t, "type", body, "AWS_SECRET_MANAGER")
					testutils.AssertKey(t, "name", body, "My AWS Secrets Manager")
					testutils.AssertKey(t, "is_hybrid_deployment", body, false)
					config := body["config"].(map[string]interface{})
					testutils.AssertEqual(t, len(config), 1)
					testutils.AssertKey(t, "role_arn", config, "arn:aws:iam::123456789012:role/FivetranRole")
					return mock.NewResponse(req, http.StatusCreated, prepareAwsResponse("External Secrets Manager has been created")), nil
				}))

			svc := ftClient.NewExternalSecretsManagerCreate().
				Type("AWS_SECRET_MANAGER").
				Name("My AWS Secrets Manager").
				IsHybridDeployment(false).
				Config((&esm.ExternalSecretsManagerConfig{}).RoleArn("arn:aws:iam::123456789012:role/FivetranRole"))

			var response esm.ExternalSecretsManagerResponse
			var err error
			if suffix == nil {
				response, err = svc.Do(context.Background())
			} else {
				response, err = svc.DoWithUserAgentSuffix(context.Background(), *suffix)
			}

			if err != nil {
				t.Fatal(err)
			}
			assertSingleInteraction(t, mockClient, handler)
			assertAwsResponse(t, response)
		})
	}
}

func TestExternalSecretsManagerCreateServiceVault(t *testing.T) {
	ftClient, mockClient := newTestClient()
	handler := mockClient.When(http.MethodPost, esmPath).ThenCall(
		func(req *http.Request) (*http.Response, error) {
			body := testutils.RequestBodyToJson(t, req)
			testutils.AssertKey(t, "type", body, "HASHICORP_VAULT")
			testutils.AssertKey(t, "is_hybrid_deployment", body, true)
			config := body["config"].(map[string]interface{})
			testutils.AssertEqual(t, len(config), 6)
			testutils.AssertKey(t, "vault_address", config, "https://vault.example.com:8200")
			testutils.AssertKey(t, "vault_auth_method", config, "KUBERNETES_JWT_OIDC")
			testutils.AssertKey(t, "vault_role", config, "fivetran")
			testutils.AssertKey(t, "vault_path", config, "secret/data/fivetran")
			testutils.AssertKey(t, "mount", config, "kubernetes")
			testutils.AssertKey(t, "namespace", config, "admin")
			return mock.NewResponse(req, http.StatusCreated, prepareVaultResponse()), nil
		})

	response, err := ftClient.NewExternalSecretsManagerCreate().
		Type("HASHICORP_VAULT").
		Name("My Vault").
		IsHybridDeployment(true).
		Config((&esm.ExternalSecretsManagerConfig{}).
			VaultAddress("https://vault.example.com:8200").
			VaultAuthMethod("KUBERNETES_JWT_OIDC").
			VaultRole("fivetran").
			VaultPath("secret/data/fivetran").
			Mount("kubernetes").
			Namespace("admin")).
		Do(context.Background())

	if err != nil {
		t.Fatal(err)
	}
	assertSingleInteraction(t, mockClient, handler)
	testutils.AssertEqual(t, response.Data.Type, "HASHICORP_VAULT")
	testutils.AssertEqual(t, *response.Data.IsHybridDeployment, true)
	testutils.AssertEqual(t, response.Data.UpdatedAt, "")
	testutils.AssertEqual(t, response.Data.Config.VaultAddress, "https://vault.example.com:8200")
	testutils.AssertEqual(t, response.Data.Config.VaultAuthMethod, "KUBERNETES_JWT_OIDC")
	testutils.AssertEqual(t, response.Data.Config.VaultRole, "fivetran")
	testutils.AssertEqual(t, response.Data.Config.VaultPath, "secret/data/fivetran")
	testutils.AssertEqual(t, response.Data.Config.Mount, "kubernetes")
	testutils.AssertEqual(t, response.Data.Config.Namespace, "admin")
}

func TestExternalSecretsManagerCreateServiceCustom(t *testing.T) {
	for name, suffix := range suffixCases() {
		t.Run(name, func(t *testing.T) {
			ftClient, mockClient := newTestClient()
			handler := mockClient.When(http.MethodPost, esmPath).ThenCall(withUserAgent(t, suffix,
				func(req *http.Request) (*http.Response, error) {
					body := testutils.RequestBodyToJson(t, req)
					testutils.AssertKey(t, "type", body, "AZURE_KEY_VAULT")
					testutils.AssertHasNoKey(t, body, "is_hybrid_deployment")
					config := body["config"].(map[string]interface{})
					testutils.AssertKey(t, "vault_url", config, "https://my-vault.vault.azure.net")
					testutils.AssertKey(t, "tenant_id", config, "tenant_id")
					testutils.AssertKey(t, "fake_field", config, "unmapped-value")
					return mock.NewResponse(req, http.StatusCreated, prepareAwsResponse("")), nil
				}))

			svc := ftClient.NewExternalSecretsManagerCreate().
				Type("AZURE_KEY_VAULT").
				Name("My Azure Key Vault").
				ConfigCustom(&map[string]interface{}{
					"vault_url":  "https://my-vault.vault.azure.net",
					"tenant_id":  "tenant_id",
					"fake_field": "unmapped-value",
				})

			var response esm.ExternalSecretsManagerCustomResponse
			var err error
			if suffix == nil {
				response, err = svc.DoCustom(context.Background())
			} else {
				response, err = svc.DoCustomWithUserAgentSuffix(context.Background(), *suffix)
			}

			if err != nil {
				t.Fatal(err)
			}
			assertSingleInteraction(t, mockClient, handler)
			assertAwsCustomResponse(t, response)
		})
	}
}

func TestExternalSecretsManagerDetailsService(t *testing.T) {
	for name, suffix := range suffixCases() {
		t.Run(name, func(t *testing.T) {
			ftClient, mockClient := newTestClient()
			handler := mockClient.When(http.MethodGet, esmItemPath).ThenCall(withUserAgent(t, suffix,
				func(req *http.Request) (*http.Response, error) {
					return mock.NewResponse(req, http.StatusOK, prepareAwsResponse("")), nil
				}))

			svc := ftClient.NewExternalSecretsManagerDetails().EsmId(esmId)

			var response esm.ExternalSecretsManagerResponse
			var err error
			if suffix == nil {
				response, err = svc.Do(context.Background())
			} else {
				response, err = svc.DoWithUserAgentSuffix(context.Background(), *suffix)
			}

			if err != nil {
				t.Fatal(err)
			}
			assertSingleInteraction(t, mockClient, handler)
			assertAwsResponse(t, response)
		})
	}
}

func TestExternalSecretsManagerDetailsServiceCustom(t *testing.T) {
	for name, suffix := range suffixCases() {
		t.Run(name, func(t *testing.T) {
			ftClient, mockClient := newTestClient()
			handler := mockClient.When(http.MethodGet, esmItemPath).ThenCall(withUserAgent(t, suffix,
				func(req *http.Request) (*http.Response, error) {
					return mock.NewResponse(req, http.StatusOK, prepareAwsResponse("")), nil
				}))

			svc := ftClient.NewExternalSecretsManagerDetails().EsmId(esmId)

			var response esm.ExternalSecretsManagerCustomResponse
			var err error
			if suffix == nil {
				response, err = svc.DoCustom(context.Background())
			} else {
				response, err = svc.DoCustomWithUserAgentSuffix(context.Background(), *suffix)
			}

			if err != nil {
				t.Fatal(err)
			}
			assertSingleInteraction(t, mockClient, handler)
			assertAwsCustomResponse(t, response)
		})
	}
}

func TestExternalSecretsManagerUpdateService(t *testing.T) {
	for name, suffix := range suffixCases() {
		t.Run(name, func(t *testing.T) {
			ftClient, mockClient := newTestClient()
			handler := mockClient.When(http.MethodPatch, esmItemPath).ThenCall(withUserAgent(t, suffix,
				func(req *http.Request) (*http.Response, error) {
					body := testutils.RequestBodyToJson(t, req)
					testutils.AssertEqual(t, len(body), 1)
					config := body["config"].(map[string]interface{})
					testutils.AssertEqual(t, len(config), 1)
					testutils.AssertKey(t, "role_arn", config, "arn:aws:iam::123456789012:role/FivetranRole")
					return mock.NewResponse(req, http.StatusOK, prepareAwsResponse("")), nil
				}))

			svc := ftClient.NewExternalSecretsManagerUpdate().
				EsmId(esmId).
				Config((&esm.ExternalSecretsManagerConfig{}).RoleArn("arn:aws:iam::123456789012:role/FivetranRole"))

			var response esm.ExternalSecretsManagerResponse
			var err error
			if suffix == nil {
				response, err = svc.Do(context.Background())
			} else {
				response, err = svc.DoWithUserAgentSuffix(context.Background(), *suffix)
			}

			if err != nil {
				t.Fatal(err)
			}
			assertSingleInteraction(t, mockClient, handler)
			assertAwsResponse(t, response)
		})
	}
}

func TestExternalSecretsManagerUpdateServiceCustom(t *testing.T) {
	for name, suffix := range suffixCases() {
		t.Run(name, func(t *testing.T) {
			ftClient, mockClient := newTestClient()
			handler := mockClient.When(http.MethodPatch, esmItemPath).ThenCall(withUserAgent(t, suffix,
				func(req *http.Request) (*http.Response, error) {
					body := testutils.RequestBodyToJson(t, req)
					config := body["config"].(map[string]interface{})
					testutils.AssertKey(t, "fake_field", config, "unmapped-value")
					return mock.NewResponse(req, http.StatusOK, prepareAwsResponse("")), nil
				}))

			svc := ftClient.NewExternalSecretsManagerUpdate().
				EsmId(esmId).
				ConfigCustom(&map[string]interface{}{"fake_field": "unmapped-value"})

			var response esm.ExternalSecretsManagerCustomResponse
			var err error
			if suffix == nil {
				response, err = svc.DoCustom(context.Background())
			} else {
				response, err = svc.DoCustomWithUserAgentSuffix(context.Background(), *suffix)
			}

			if err != nil {
				t.Fatal(err)
			}
			assertSingleInteraction(t, mockClient, handler)
			assertAwsCustomResponse(t, response)
		})
	}
}

func TestExternalSecretsManagerDeleteService(t *testing.T) {
	for name, suffix := range suffixCases() {
		t.Run(name, func(t *testing.T) {
			ftClient, mockClient := newTestClient()
			handler := mockClient.When(http.MethodDelete, esmItemPath).ThenCall(withUserAgent(t, suffix,
				func(req *http.Request) (*http.Response, error) {
					return mock.NewResponse(req, http.StatusOK, `{
						"code": "Success",
						"message": "External Secrets Manager 'lucky_tiger' has been deleted."
					}`), nil
				}))

			svc := ftClient.NewExternalSecretsManagerDelete().EsmId(esmId)

			var response common.CommonResponse
			var err error
			if suffix == nil {
				response, err = svc.Do(context.Background())
			} else {
				response, err = svc.DoWithUserAgentSuffix(context.Background(), *suffix)
			}

			if err != nil {
				t.Fatal(err)
			}
			assertSingleInteraction(t, mockClient, handler)
			testutils.AssertEqual(t, response.Code, "Success")
			testutils.AssertEqual(t, response.Message, "External Secrets Manager 'lucky_tiger' has been deleted.")
		})
	}
}

func TestExternalSecretsManagerDeleteServiceInUse(t *testing.T) {
	ftClient, mockClient := newTestClient()
	handler := mockClient.When(http.MethodDelete, esmItemPath).ThenCall(
		func(req *http.Request) (*http.Response, error) {
			return mock.NewResponse(req, http.StatusBadRequest, `{
				"code": "BadRequest",
				"message": "Failed to delete External Secrets Manager with 'lucky_tiger' id, because it is used by 1 connection(s) and 0 destination(s)."
			}`), nil
		})

	response, err := ftClient.NewExternalSecretsManagerDelete().EsmId(esmId).Do(context.Background())

	if err == nil {
		t.Fatal("expected an error for an External Secrets Manager in use")
	}
	assertSingleInteraction(t, mockClient, handler)
	testutils.AssertEqual(t, response.Code, "BadRequest")
}

func TestExternalSecretsManagersListService(t *testing.T) {
	for name, suffix := range suffixCases() {
		t.Run(name, func(t *testing.T) {
			ftClient, mockClient := newTestClient()
			handler := mockClient.When(http.MethodGet, esmPath).ThenCall(withUserAgent(t, suffix,
				func(req *http.Request) (*http.Response, error) {
					testutils.AssertEqual(t, req.URL.Query().Get("cursor"), "cursor_value")
					testutils.AssertEqual(t, req.URL.Query().Get("limit"), "100")
					return mock.NewResponse(req, http.StatusOK, `{
						"code": "Success",
						"data": {
							"items": [
								{
									"id": "lucky_tiger",
									"type": "AWS_SECRET_MANAGER",
									"name": "My AWS Secrets Manager",
									"is_hybrid_deployment": false,
									"created_at": "2024-01-01T00:00:00.000000Z",
									"updated_at": "2024-06-01T00:00:00.000000Z"
								}
							],
							"next_cursor": "eyJza2lwIjoyfQ"
						}
					}`), nil
				}))

			svc := ftClient.NewExternalSecretsManagersList().Cursor("cursor_value").Limit(100)

			var response esm.ExternalSecretsManagerListResponse
			var err error
			if suffix == nil {
				response, err = svc.Do(context.Background())
			} else {
				response, err = svc.DoWithUserAgentSuffix(context.Background(), *suffix)
			}

			if err != nil {
				t.Fatal(err)
			}
			assertSingleInteraction(t, mockClient, handler)
			testutils.AssertEqual(t, response.Code, "Success")
			testutils.AssertHasLength(t, response.Data.Items, 1)
			assertAwsBase(t, response.Data.Items[0])
			testutils.AssertEqual(t, response.Data.NextCursor, "eyJza2lwIjoyfQ")
		})
	}
}

func assertEntitiesResponse(t *testing.T, response esm.ExternalSecretsManagerEntitiesListResponse) {
	testutils.AssertEqual(t, response.Code, "Success")
	testutils.AssertHasLength(t, response.Data.Items, 2)

	source := response.Data.Items[0]
	testutils.AssertEqual(t, source.Id, "connection_id")
	testutils.AssertEqual(t, source.Type, "SOURCE")
	testutils.AssertEqual(t, source.Name, "my_schema")
	testutils.AssertEqual(t, *source.Enabled, true)
	testutils.AssertEqual(t, source.SecretManagerId, esmId)
	testutils.AssertEqual(t, source.CreatedAt, "2024-01-01T00:00:00.000000Z")

	destination := response.Data.Items[1]
	testutils.AssertEqual(t, destination.Id, "destination_id")
	testutils.AssertEqual(t, destination.Type, "DESTINATION")
	testutils.AssertEqual(t, *destination.Enabled, false)

	testutils.AssertEqual(t, response.Data.NextCursor, "")
}

func TestExternalSecretsManagerEntitiesListService(t *testing.T) {
	for name, suffix := range suffixCases() {
		t.Run(name, func(t *testing.T) {
			ftClient, mockClient := newTestClient()
			handler := mockClient.When(http.MethodGet, esmEntitiesPath).ThenCall(withUserAgent(t, suffix,
				func(req *http.Request) (*http.Response, error) {
					testutils.AssertEqual(t, req.URL.Query().Get("type"), "all")
					return mock.NewResponse(req, http.StatusOK, prepareEntitiesResponse()), nil
				}))

			svc := ftClient.NewExternalSecretsManagerEntitiesList().EsmId(esmId).Type("all")

			var response esm.ExternalSecretsManagerEntitiesListResponse
			var err error
			if suffix == nil {
				response, err = svc.Do(context.Background())
			} else {
				response, err = svc.DoWithUserAgentSuffix(context.Background(), *suffix)
			}

			if err != nil {
				t.Fatal(err)
			}
			assertSingleInteraction(t, mockClient, handler)
			assertEntitiesResponse(t, response)
		})
	}
}

func TestExternalSecretsManagersEntitiesListService(t *testing.T) {
	for name, suffix := range suffixCases() {
		t.Run(name, func(t *testing.T) {
			ftClient, mockClient := newTestClient()
			handler := mockClient.When(http.MethodGet, esmAllEntities).ThenCall(withUserAgent(t, suffix,
				func(req *http.Request) (*http.Response, error) {
					testutils.AssertEqual(t, req.URL.Query().Get("esm_id"), esmId)
					testutils.AssertEqual(t, req.URL.Query().Get("type"), "source")
					return mock.NewResponse(req, http.StatusOK, prepareEntitiesResponse()), nil
				}))

			svc := ftClient.NewExternalSecretsManagersEntitiesList().EsmId(esmId).Type("source")

			var response esm.ExternalSecretsManagerEntitiesListResponse
			var err error
			if suffix == nil {
				response, err = svc.Do(context.Background())
			} else {
				response, err = svc.DoWithUserAgentSuffix(context.Background(), *suffix)
			}

			if err != nil {
				t.Fatal(err)
			}
			assertSingleInteraction(t, mockClient, handler)
			assertEntitiesResponse(t, response)
		})
	}
}

func TestExternalSecretsManagersEntitiesListServiceNoFilters(t *testing.T) {
	ftClient, mockClient := newTestClient()
	handler := mockClient.When(http.MethodGet, esmAllEntities).ThenCall(
		func(req *http.Request) (*http.Response, error) {
			testutils.AssertEqual(t, req.URL.RawQuery, "")
			return mock.NewResponse(req, http.StatusOK, prepareEntitiesResponse()), nil
		})

	response, err := ftClient.NewExternalSecretsManagersEntitiesList().Do(context.Background())

	if err != nil {
		t.Fatal(err)
	}
	assertSingleInteraction(t, mockClient, handler)
	assertEntitiesResponse(t, response)
}

func TestExternalSecretsManagerServicesMissingEsmId(t *testing.T) {
	ftClient, mockClient := newTestClient()
	ctx := context.Background()

	_, err := ftClient.NewExternalSecretsManagerDetails().Do(ctx)
	testutils.AssertEqual(t, err.Error(), "missing required esmId")
	_, err = ftClient.NewExternalSecretsManagerUpdate().Do(ctx)
	testutils.AssertEqual(t, err.Error(), "missing required esmId")
	_, err = ftClient.NewExternalSecretsManagerDelete().Do(ctx)
	testutils.AssertEqual(t, err.Error(), "missing required esmId")
	_, err = ftClient.NewExternalSecretsManagerEntitiesList().Do(ctx)
	testutils.AssertEqual(t, err.Error(), "missing required esmId")

	testutils.AssertEqual(t, len(mockClient.Interactions()), 0)
}
