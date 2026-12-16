package destinations_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/fivetran/go-fivetran/destinations"
	testutils "github.com/fivetran/go-fivetran/test_utils"
	"github.com/fivetran/go-fivetran/tests/mock"
)

type destinationUpdate = destinations.DestinationUpdateService

const esmDestinationResponse = `{
	"code": "Success",
	"data": {
		"id": "destination_id",
		"group_id": "destination_id",
		"service": "snowflake",
		"region": "GCP_US_EAST4",
		"setup_status": "connected",
		"external_secrets_manager_id": "lucky_tiger",
		"external_secrets_keys_config": {
			"password": "prod/snowflake/password"
		},
		"config": {
			"host": "account.snowflakecomputing.com",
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

func TestDestinationCreateServiceExternalSecretsManager(t *testing.T) {
	ftClient, mockClient := testutils.CreateTestClient()
	handler := mockClient.When(http.MethodPost, "/v1/destinations").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			body := testutils.RequestBodyToJson(t, req)
			testutils.AssertKey(t, "external_secrets_manager_id", body, "lucky_tiger")
			keys := body["external_secrets_keys_config"].(map[string]interface{})
			testutils.AssertEqual(t, len(keys), 1)
			testutils.AssertKey(t, "password", keys, "prod/snowflake/password")
			return mock.NewResponse(req, http.StatusCreated, esmDestinationResponse), nil
		})

	response, err := ftClient.NewDestinationCreate().
		GroupID("destination_id").
		Service("snowflake").
		ConfigCustom(&map[string]interface{}{"host": "account.snowflakecomputing.com", "user": "fivetran"}).
		ExternalSecretsManagerId("lucky_tiger").
		ExternalSecretsKeysConfig(map[string]string{"password": "prod/snowflake/password"}).
		DoCustom(context.Background())

	if err != nil {
		t.Fatal(err)
	}
	testutils.AssertEqual(t, handler.Interactions, 1)
	testutils.AssertEqual(t, response.Data.ExternalSecretsManagerId, "lucky_tiger")
	testutils.AssertEqual(t, response.Data.ExternalSecretsKeysConfig["password"], "prod/snowflake/password")
	testutils.AssertHasNoKey(t, response.Data.Config, "password")
}

func TestDestinationCreateServiceWithoutExternalSecretsManager(t *testing.T) {
	ftClient, mockClient := testutils.CreateTestClient()
	handler := mockClient.When(http.MethodPost, "/v1/destinations").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			body := testutils.RequestBodyToJson(t, req)
			testutils.AssertHasNoKey(t, body, "external_secrets_manager_id")
			testutils.AssertHasNoKey(t, body, "external_secrets_keys_config")
			return mock.NewResponse(req, http.StatusCreated, esmDestinationResponse), nil
		})

	_, err := ftClient.NewDestinationCreate().
		GroupID("destination_id").
		Service("snowflake").
		DoCustom(context.Background())

	if err != nil {
		t.Fatal(err)
	}
	testutils.AssertEqual(t, handler.Interactions, 1)
}

// DestinationUpdateService.DoCustom sends "config":null when ConfigCustom is not set. That is
// existing behaviour, unrelated to External Secrets Manager support; the expected bodies include it.
func TestDestinationUpdateServiceExternalSecretsManager(t *testing.T) {
	cases := map[string]struct {
		build    func(*destinationUpdate) *destinationUpdate
		expected string
	}{
		"SwitchManagerAndKeys": {
			build: func(u *destinationUpdate) *destinationUpdate {
				return u.ExternalSecretsManagerId("other_esm").
					ExternalSecretsKeysConfig(map[string]string{"password": "prod/snowflake/password"})
			},
			expected: `{"config":null,"external_secrets_manager_id":"other_esm","external_secrets_keys_config":{"password":"prod/snowflake/password"}}`,
		},
		"ChangeKeyOnly": {
			build: func(u *destinationUpdate) *destinationUpdate {
				return u.ExternalSecretsKeysConfig(map[string]string{"password": "prod/snowflake/password-v2"})
			},
			expected: `{"config":null,"external_secrets_keys_config":{"password":"prod/snowflake/password-v2"}}`,
		},
		"TurnOff": {
			build: func(u *destinationUpdate) *destinationUpdate {
				return u.RemoveExternalSecretsManager().
					ConfigCustom(&map[string]interface{}{"password": "secret"})
			},
			expected: `{"config":{"password":"secret"},"external_secrets_manager_id":null}`,
		},
		"Untouched": {
			build: func(u *destinationUpdate) *destinationUpdate {
				return u.Region("GCP_US_EAST4")
			},
			expected: `{"region":"GCP_US_EAST4","config":null}`,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			ftClient, mockClient := testutils.CreateTestClient()
			handler := mockClient.When(http.MethodPatch, "/v1/destinations/destination_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					testutils.AssertEqual(t, readEsmBody(t, req), c.expected)
					return mock.NewResponse(req, http.StatusOK, esmDestinationResponse), nil
				})

			response, err := c.build(ftClient.NewDestinationUpdate().DestinationID("destination_id")).
				DoCustom(context.Background())

			if err != nil {
				t.Fatal(err)
			}
			testutils.AssertEqual(t, handler.Interactions, 1)
			testutils.AssertEqual(t, response.Data.ExternalSecretsManagerId, "lucky_tiger")
		})
	}
}

func TestDestinationDetailsServiceExternalSecretsManager(t *testing.T) {
	ftClient, mockClient := testutils.CreateTestClient()
	handler := mockClient.When(http.MethodGet, "/v1/destinations/destination_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			return mock.NewResponse(req, http.StatusOK, esmDestinationResponse), nil
		})

	response, err := ftClient.NewDestinationDetails().DestinationID("destination_id").DoCustom(context.Background())

	if err != nil {
		t.Fatal(err)
	}
	testutils.AssertEqual(t, handler.Interactions, 1)
	testutils.AssertEqual(t, response.Data.ExternalSecretsManagerId, "lucky_tiger")
	testutils.AssertEqual(t, len(response.Data.ExternalSecretsKeysConfig), 1)
	testutils.AssertEqual(t, response.Data.ExternalSecretsKeysConfig["password"], "prod/snowflake/password")
}
