package externalsecretsmanagers

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// ExternalSecretsManagerConfig is the provider-specific config of an External Secrets Manager.
//
//   - AWS_SECRET_MANAGER: role_arn.
//   - AZURE_KEY_VAULT: vault_url, and tenant_id for SaaS.
//   - HASHICORP_VAULT: vault_address, vault_auth_method (AWS_IAM or KUBERNETES_JWT_OIDC), vault_role,
//     vault_path, and optionally mount and namespace. A SaaS instance with AWS_IAM also needs role_arn.
//
// On update the API merges the config: a field that is not sent keeps its value. Use Clear to
// send a field as null, which removes it.
type ExternalSecretsManagerConfig struct {
	roleArn         *string
	vaultUrl        *string
	tenantId        *string
	vaultAddress    *string
	vaultAuthMethod *string
	vaultRole       *string
	vaultPath       *string
	mount           *string
	namespace       *string
	clear           []string
}

// configFields are the JSON names of the config fields, as sent in requests.
var configFields = map[string]bool{
	"role_arn":          true,
	"vault_url":         true,
	"tenant_id":         true,
	"vault_address":     true,
	"vault_auth_method": true,
	"vault_role":        true,
	"vault_path":        true,
	"mount":             true,
	"namespace":         true,
}

type externalSecretsManagerConfigRequest struct {
	RoleArn         *string `json:"role_arn,omitempty"`
	VaultUrl        *string `json:"vault_url,omitempty"`
	TenantId        *string `json:"tenant_id,omitempty"`
	VaultAddress    *string `json:"vault_address,omitempty"`
	VaultAuthMethod *string `json:"vault_auth_method,omitempty"`
	VaultRole       *string `json:"vault_role,omitempty"`
	VaultPath       *string `json:"vault_path,omitempty"`
	Mount           *string `json:"mount,omitempty"`
	Namespace       *string `json:"namespace,omitempty"`
	clear           []string
}

// MarshalJSON writes the fields that are set, and the cleared fields as null.
func (r externalSecretsManagerConfigRequest) MarshalJSON() ([]byte, error) {
	type plain externalSecretsManagerConfigRequest
	body, err := json.Marshal(plain(r))
	if err != nil || len(r.clear) == 0 {
		return body, err
	}
	fields := map[string]any{}
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, err
	}
	for _, name := range r.clear {
		fields[name] = nil
	}
	return json.Marshal(fields)
}

// ExternalSecretsManagerConfigResponse is the config returned by the API.
//
// ExternalId is returned for AWS_SECRET_MANAGER and equals the Fivetran account ID
// (see client.AccountInfo()). It may be empty if it was not sent when the instance was created.
//
// The API may return the Azure vault URL as azure_key_vault_url and the Vault mount as
// vault_mount. VaultUrl and Mount are filled from either name, preferring the long one.
type ExternalSecretsManagerConfigResponse struct {
	RoleArn string `json:"role_arn"`
	// ExternalId equals the Fivetran account ID. Returned for AWS_SECRET_MANAGER; may be empty.
	ExternalId      string `json:"external_id"`
	VaultUrl        string `json:"vault_url"`
	TenantId        string `json:"tenant_id"`
	VaultAddress    string `json:"vault_address"`
	VaultAuthMethod string `json:"vault_auth_method"`
	VaultRole       string `json:"vault_role"`
	VaultPath       string `json:"vault_path"`
	Mount           string `json:"mount"`
	Namespace       string `json:"namespace"`
}

func (r *ExternalSecretsManagerConfigResponse) UnmarshalJSON(data []byte) error {
	type plain ExternalSecretsManagerConfigResponse
	var aux struct {
		plain
		AzureKeyVaultUrl *string `json:"azure_key_vault_url"`
		VaultMount       *string `json:"vault_mount"`
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	*r = ExternalSecretsManagerConfigResponse(aux.plain)
	if aux.AzureKeyVaultUrl != nil {
		r.VaultUrl = *aux.AzureKeyVaultUrl
	}
	if aux.VaultMount != nil {
		r.Mount = *aux.VaultMount
	}
	return nil
}

func (c *ExternalSecretsManagerConfig) Request() *externalSecretsManagerConfigRequest {
	return &externalSecretsManagerConfigRequest{
		RoleArn:         c.roleArn,
		VaultUrl:        c.vaultUrl,
		TenantId:        c.tenantId,
		VaultAddress:    c.vaultAddress,
		VaultAuthMethod: c.vaultAuthMethod,
		VaultRole:       c.vaultRole,
		VaultPath:       c.vaultPath,
		Mount:           c.mount,
		Namespace:       c.namespace,
		clear:           c.clear,
	}
}

// Clear sends the given fields as null, which removes them from the stored config on update.
// Fields are named by their JSON request names: role_arn, vault_url, tenant_id, vault_address,
// vault_auth_method, vault_role, vault_path, mount and namespace. An unknown name makes the
// create or update call return an error without sending the request. A cleared field is sent
// as null even if a value was also set for it.
func (c *ExternalSecretsManagerConfig) Clear(fields ...string) *ExternalSecretsManagerConfig {
	c.clear = append(c.clear, fields...)
	return c
}

func (c *ExternalSecretsManagerConfig) validate() error {
	var unknown []string
	for _, name := range c.clear {
		if !configFields[name] {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	known := make([]string, 0, len(configFields))
	for name := range configFields {
		known = append(known, name)
	}
	sort.Strings(known)
	return fmt.Errorf("unknown config field(s) to clear: %s; known fields: %s",
		strings.Join(unknown, ", "), strings.Join(known, ", "))
}

func (c *ExternalSecretsManagerConfig) RoleArn(value string) *ExternalSecretsManagerConfig {
	c.roleArn = &value
	return c
}

func (c *ExternalSecretsManagerConfig) VaultUrl(value string) *ExternalSecretsManagerConfig {
	c.vaultUrl = &value
	return c
}

func (c *ExternalSecretsManagerConfig) TenantId(value string) *ExternalSecretsManagerConfig {
	c.tenantId = &value
	return c
}

func (c *ExternalSecretsManagerConfig) VaultAddress(value string) *ExternalSecretsManagerConfig {
	c.vaultAddress = &value
	return c
}

func (c *ExternalSecretsManagerConfig) VaultAuthMethod(value string) *ExternalSecretsManagerConfig {
	c.vaultAuthMethod = &value
	return c
}

func (c *ExternalSecretsManagerConfig) VaultRole(value string) *ExternalSecretsManagerConfig {
	c.vaultRole = &value
	return c
}

func (c *ExternalSecretsManagerConfig) VaultPath(value string) *ExternalSecretsManagerConfig {
	c.vaultPath = &value
	return c
}

func (c *ExternalSecretsManagerConfig) Mount(value string) *ExternalSecretsManagerConfig {
	c.mount = &value
	return c
}

func (c *ExternalSecretsManagerConfig) Namespace(value string) *ExternalSecretsManagerConfig {
	c.namespace = &value
	return c
}
