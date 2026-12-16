package externalsecretsmanagers_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	esm "github.com/fivetran/go-fivetran/external_secrets_managers"
	testutils "github.com/fivetran/go-fivetran/test_utils"
	"github.com/fivetran/go-fivetran/tests/mock"
)

func prepareConfigResponse(config string) string {
	return `{
		"code": "Success",
		"data": {
			"id": "lucky_tiger",
			"type": "HASHICORP_VAULT",
			"name": "My Vault",
			"is_hybrid_deployment": true,
			"created_at": "2024-01-01T00:00:00.000000Z",
			"config": ` + config + `
		}
	}`
}

func TestExternalSecretsManagerDetailsResponseFieldNames(t *testing.T) {
	cases := map[string]struct {
		config   string
		vaultUrl string
		mount    string
	}{
		"ShortNames": {
			config:   `{"vault_url": "https://short.vault.azure.net", "mount": "short_mount"}`,
			vaultUrl: "https://short.vault.azure.net",
			mount:    "short_mount",
		},
		"LongNames": {
			config:   `{"azure_key_vault_url": "https://long.vault.azure.net", "vault_mount": "long_mount"}`,
			vaultUrl: "https://long.vault.azure.net",
			mount:    "long_mount",
		},
		"BothNamesPreferLong": {
			config:   `{"vault_url": "https://short.vault.azure.net", "azure_key_vault_url": "https://long.vault.azure.net", "mount": "short_mount", "vault_mount": "long_mount"}`,
			vaultUrl: "https://long.vault.azure.net",
			mount:    "long_mount",
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			ftClient, mockClient := newTestClient()
			handler := mockClient.When(http.MethodGet, esmItemPath).ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return mock.NewResponse(req, http.StatusOK, prepareConfigResponse(c.config)), nil
				})

			response, err := ftClient.NewExternalSecretsManagerDetails().EsmId(esmId).Do(context.Background())

			if err != nil {
				t.Fatal(err)
			}
			assertSingleInteraction(t, mockClient, handler)
			testutils.AssertEqual(t, response.Data.Id, esmId)
			testutils.AssertEqual(t, response.Data.Config.VaultUrl, c.vaultUrl)
			testutils.AssertEqual(t, response.Data.Config.Mount, c.mount)
		})
	}
}

func readBody(t *testing.T, req *http.Request) string {
	body, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestExternalSecretsManagerUpdateServiceClear(t *testing.T) {
	ftClient, mockClient := newTestClient()
	handler := mockClient.When(http.MethodPatch, esmItemPath).ThenCall(
		func(req *http.Request) (*http.Response, error) {
			testutils.AssertEqual(t, readBody(t, req), `{"config":{"mount":null,"namespace":"x"}}`)
			return mock.NewResponse(req, http.StatusOK, prepareVaultResponse()), nil
		})

	_, err := ftClient.NewExternalSecretsManagerUpdate().
		EsmId(esmId).
		Config((&esm.ExternalSecretsManagerConfig{}).Namespace("x").Clear("mount")).
		Do(context.Background())

	if err != nil {
		t.Fatal(err)
	}
	assertSingleInteraction(t, mockClient, handler)
}

func TestExternalSecretsManagerUpdateServiceClearOverridesValue(t *testing.T) {
	ftClient, mockClient := newTestClient()
	handler := mockClient.When(http.MethodPatch, esmItemPath).ThenCall(
		func(req *http.Request) (*http.Response, error) {
			testutils.AssertEqual(t, readBody(t, req), `{"config":{"namespace":null,"tenant_id":null}}`)
			return mock.NewResponse(req, http.StatusOK, prepareVaultResponse()), nil
		})

	_, err := ftClient.NewExternalSecretsManagerUpdate().
		EsmId(esmId).
		Config((&esm.ExternalSecretsManagerConfig{}).Namespace("x").Clear("namespace", "tenant_id")).
		DoWithUserAgentSuffix(context.Background(), esmUASuffix)

	if err != nil {
		t.Fatal(err)
	}
	assertSingleInteraction(t, mockClient, handler)
}

func TestExternalSecretsManagerUpdateServiceClearUnknownField(t *testing.T) {
	ftClient, mockClient := newTestClient()

	_, err := ftClient.NewExternalSecretsManagerUpdate().
		EsmId(esmId).
		Config((&esm.ExternalSecretsManagerConfig{}).Clear("vault_mount", "mount")).
		Do(context.Background())

	if err == nil {
		t.Fatal("expected an error for an unknown config field")
	}
	if !strings.Contains(err.Error(), "unknown config field(s) to clear: vault_mount") {
		t.Errorf("unexpected error: %v", err)
	}
	testutils.AssertEqual(t, len(mockClient.Interactions()), 0)

	_, err = ftClient.NewExternalSecretsManagerCreate().
		Type("HASHICORP_VAULT").
		Config((&esm.ExternalSecretsManagerConfig{}).Clear("project_id")).
		Do(context.Background())

	if err == nil {
		t.Fatal("expected an error for an unknown config field on create")
	}
	testutils.AssertEqual(t, len(mockClient.Interactions()), 0)
}

func TestExternalSecretsManagerUpdateServiceCustomNull(t *testing.T) {
	ftClient, mockClient := newTestClient()
	handler := mockClient.When(http.MethodPatch, esmItemPath).ThenCall(
		func(req *http.Request) (*http.Response, error) {
			testutils.AssertEqual(t, readBody(t, req), `{"config":{"mount":null,"namespace":"x"}}`)
			return mock.NewResponse(req, http.StatusOK, prepareVaultResponse()), nil
		})

	_, err := ftClient.NewExternalSecretsManagerUpdate().
		EsmId(esmId).
		ConfigCustom(&map[string]interface{}{"namespace": "x", "mount": nil}).
		DoCustom(context.Background())

	if err != nil {
		t.Fatal(err)
	}
	assertSingleInteraction(t, mockClient, handler)
}
