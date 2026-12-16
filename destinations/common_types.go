package destinations

import "github.com/fivetran/go-fivetran/common"

type DestinationDetailsBase struct {
    ID                          string `json:"id"`
    GroupID                     string `json:"group_id"`
    Service                     string `json:"service"`
    Region                      string `json:"region"`
    TimeZoneOffset              string `json:"time_zone_offset"`
    SetupStatus                 string `json:"setup_status"`
    PrivateLinkId               string `json:"private_link_id"`
    HybridDeploymentAgentId     string `json:"hybrid_deployment_agent_id"`
    NetworkingMethod            string `json:"networking_method"`
    DaylightSavingTimeEnabled   bool   `json:"daylight_saving_time_enabled"`
    ProxyAgentId                string `json:"proxy_agent_id"`
    // ExternalSecretsManagerId is the External Secrets Manager the destination reads its secrets
    // from. Empty when the destination doesn't use one.
    ExternalSecretsManagerId    string `json:"external_secrets_manager_id"`
    // ExternalSecretsKeysConfig maps config field names to secret keys in the External Secrets
    // Manager. The API removes these fields from config.
    ExternalSecretsKeysConfig   map[string]string `json:"external_secrets_keys_config"`
}

type DestinationDetailsWithSetupTestsResponse struct {
    common.CommonResponse
    Data struct {
        DestinationDetailsBase
        Config     DestinationConfigResponse  `json:"config"`
        SetupTests []common.SetupTestResponse `json:"setup_tests"`
    } `json:"data"`
}

type DestinationDetailsWithSetupTestsCustomResponse struct {
    common.CommonResponse
    Data struct {
        DestinationDetailsBase
        Config     map[string]interface{}     `json:"config"`
        SetupTests []common.SetupTestResponse `json:"setup_tests"`
    } `json:"data"`
}

type DestinationDetailsResponse struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Data    struct {
        DestinationDetailsBase
        Config DestinationConfigResponse `json:"config"`
    } `json:"data"`
}

type DestinationDetailsCustomResponse struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Data    struct {
        DestinationDetailsBase
        Config map[string]interface{} `json:"config"`
    } `json:"data"`
}

type destinationCreateRequest struct {
    GroupID                     *string `json:"group_id,omitempty"`
    Service                     *string `json:"service,omitempty"`
    Region                      *string `json:"region,omitempty"`
    TimeZoneOffset              *string `json:"time_zone_offset,omitempty"`
    Config                      any     `json:"config,omitempty"`
    TrustCertificates           *bool   `json:"trust_certificates,omitempty"`
    TrustFingerprints           *bool   `json:"trust_fingerprints,omitempty"`
    RunSetupTests               *bool   `json:"run_setup_tests,omitempty"`
    DaylightSavingTimeEnabled   *bool   `json:"daylight_saving_time_enabled,omitempty"`
    PrivateLinkId               *string `json:"private_link_id,omitempty"`
    HybridDeploymentAgentId     *string `json:"hybrid_deployment_agent_id,omitempty"`
    NetworkingMethod            *string `json:"networking_method,omitempty"`    
    ProxyAgentId                *string `json:"proxy_agent_id,omitempty"`
    ExternalSecretsManagerId    *string `json:"external_secrets_manager_id,omitempty"`
    ExternalSecretsKeysConfig   map[string]string `json:"external_secrets_keys_config,omitempty"`
}

type destinationUpdateRequest struct {
    Region                      *string `json:"region,omitempty"`
    TimeZoneOffset              *string `json:"time_zone_offset,omitempty"`
    Config                      any     `json:"config,omitempty"`
    TrustCertificates           *bool   `json:"trust_certificates,omitempty"`
    TrustFingerprints           *bool   `json:"trust_fingerprints,omitempty"`
    RunSetupTests               *bool   `json:"run_setup_tests,omitempty"`
    DaylightSavingTimeEnabled   *bool   `json:"daylight_saving_time_enabled,omitempty"`
    PrivateLinkId               *string `json:"private_link_id,omitempty"`
    HybridDeploymentAgentId     *string `json:"hybrid_deployment_agent_id,omitempty"`
    NetworkingMethod            *string `json:"networking_method,omitempty"`
    ProxyAgentId                *string `json:"proxy_agent_id,omitempty"`
    // ExternalSecretsManagerId holds a string to set the ESM, or json.RawMessage("null") to remove it.
    ExternalSecretsManagerId    any     `json:"external_secrets_manager_id,omitempty"`
    ExternalSecretsKeysConfig   map[string]string `json:"external_secrets_keys_config,omitempty"`
}

type destinationSetupTestsRequest struct {
    TrustCertificates *bool `json:"trust_certificates,omitempty"`
    TrustFingerprints *bool `json:"trust_fingerprints,omitempty"`
}

type DestinationsListResponse struct {
    common.CommonResponse
    Data struct {
        Items      []DestinationDetailsBase `json:"items"`
        NextCursor string                   `json:"next_cursor"`
    } `json:"data"`
}
