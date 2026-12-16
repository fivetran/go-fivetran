package connections_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/fivetran/go-fivetran/connections"
	testutils "github.com/fivetran/go-fivetran/test_utils"
	"github.com/fivetran/go-fivetran/tests/mock"
)

type connectionUpdate = connections.ConnectionUpdateService

const esmConnectionResponse = `{
	"code": "Success",
	"data": {
		"id": "connection_id",
		"group_id": "group_id",
		"service": "postgres",
		"schema": "postgres_schema",
		"external_secrets_manager_id": "lucky_tiger",
		"external_secrets_keys_config": {
			"password": "prod/postgres/password"
		},
		"config": {
			"host": "db.example.com",
			"user": "fivetran"
		}
	}
}`

func readEsmBody(t *testing.T, req *http.Request) string {
	body, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestConnectionCreateServiceExternalSecretsManager(t *testing.T) {
	ftClient, mockClient := testutils.CreateTestClient()
	handler := mockClient.When(http.MethodPost, "/v1/connections").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			body := testutils.RequestBodyToJson(t, req)
			testutils.AssertKey(t, "external_secrets_manager_id", body, "lucky_tiger")
			keys := body["external_secrets_keys_config"].(map[string]interface{})
			testutils.AssertEqual(t, len(keys), 1)
			testutils.AssertKey(t, "password", keys, "prod/postgres/password")
			config := body["config"].(map[string]interface{})
			testutils.AssertHasNoKey(t, config, "password")
			return mock.NewResponse(req, http.StatusCreated, esmConnectionResponse), nil
		})

	response, err := ftClient.NewConnectionCreate().
		Service("postgres").
		GroupID("group_id").
		ConfigCustom(&map[string]interface{}{"host": "db.example.com", "user": "fivetran"}).
		ExternalSecretsManagerId("lucky_tiger").
		ExternalSecretsKeysConfig(map[string]string{"password": "prod/postgres/password"}).
		DoCustom(context.Background())

	if err != nil {
		t.Fatal(err)
	}
	testutils.AssertEqual(t, handler.Interactions, 1)
	testutils.AssertEqual(t, response.Data.ExternalSecretsManagerId, "lucky_tiger")
	testutils.AssertEqual(t, response.Data.ExternalSecretsKeysConfig["password"], "prod/postgres/password")
	testutils.AssertHasNoKey(t, response.Data.Config, "password")
}

func TestConnectionCreateServiceWithoutExternalSecretsManager(t *testing.T) {
	ftClient, mockClient := testutils.CreateTestClient()
	handler := mockClient.When(http.MethodPost, "/v1/connections").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			body := testutils.RequestBodyToJson(t, req)
			testutils.AssertHasNoKey(t, body, "external_secrets_manager_id")
			testutils.AssertHasNoKey(t, body, "external_secrets_keys_config")
			return mock.NewResponse(req, http.StatusCreated, esmConnectionResponse), nil
		})

	_, err := ftClient.NewConnectionCreate().
		Service("postgres").
		GroupID("group_id").
		DoCustom(context.Background())

	if err != nil {
		t.Fatal(err)
	}
	testutils.AssertEqual(t, handler.Interactions, 1)
}

func TestConnectionUpdateServiceExternalSecretsManager(t *testing.T) {
	cases := map[string]struct {
		build    func(*connectionUpdate) *connectionUpdate
		expected string
	}{
		"SwitchManagerAndKeys": {
			build: func(u *connectionUpdate) *connectionUpdate {
				return u.ExternalSecretsManagerId("other_esm").
					ExternalSecretsKeysConfig(map[string]string{"password": "prod/postgres/password"})
			},
			expected: `{"external_secrets_manager_id":"other_esm","external_secrets_keys_config":{"password":"prod/postgres/password"}}`,
		},
		"ChangeKeyOnly": {
			build: func(u *connectionUpdate) *connectionUpdate {
				return u.ExternalSecretsKeysConfig(map[string]string{"password": "prod/postgres/password-v2"})
			},
			expected: `{"external_secrets_keys_config":{"password":"prod/postgres/password-v2"}}`,
		},
		"TurnOff": {
			build: func(u *connectionUpdate) *connectionUpdate {
				return u.RemoveExternalSecretsManager().
					ConfigCustom(&map[string]interface{}{"password": "secret"})
			},
			expected: `{"external_secrets_manager_id":null,"config":{"password":"secret"}}`,
		},
		"Untouched": {
			build: func(u *connectionUpdate) *connectionUpdate {
				return u.Paused(true)
			},
			expected: `{"paused":true}`,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			ftClient, mockClient := testutils.CreateTestClient()
			handler := mockClient.When(http.MethodPatch, "/v1/connections/connection_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					testutils.AssertEqual(t, readEsmBody(t, req), c.expected)
					return mock.NewResponse(req, http.StatusOK, esmConnectionResponse), nil
				})

			response, err := c.build(ftClient.NewConnectionUpdate().ConnectionID("connection_id")).
				DoCustom(context.Background())

			if err != nil {
				t.Fatal(err)
			}
			testutils.AssertEqual(t, handler.Interactions, 1)
			testutils.AssertEqual(t, response.Data.ExternalSecretsManagerId, "lucky_tiger")
		})
	}
}

func TestConnectionDetailsServiceExternalSecretsManager(t *testing.T) {
	ftClient, mockClient := testutils.CreateTestClient()
	handler := mockClient.When(http.MethodGet, "/v1/connections/connection_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			return mock.NewResponse(req, http.StatusOK, esmConnectionResponse), nil
		})

	response, err := ftClient.NewConnectionDetails().ConnectionID("connection_id").DoCustom(context.Background())

	if err != nil {
		t.Fatal(err)
	}
	testutils.AssertEqual(t, handler.Interactions, 1)
	testutils.AssertEqual(t, response.Data.ExternalSecretsManagerId, "lucky_tiger")
	testutils.AssertEqual(t, len(response.Data.ExternalSecretsKeysConfig), 1)
	testutils.AssertEqual(t, response.Data.ExternalSecretsKeysConfig["password"], "prod/postgres/password")
}
