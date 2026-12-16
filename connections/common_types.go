package connections

import (
	"time"

	"github.com/fivetran/go-fivetran/common"
)

// ConnectorSchedule represents the flexible sync schedule for a connector.
type ConnectorSchedule struct {
	ScheduleType *string  `json:"schedule_type,omitempty"`
	Cron         *string  `json:"cron,omitempty"`
	DaysOfWeek   []string `json:"days_of_week,omitempty"`
	Interval     *int     `json:"interval,omitempty"`
	TimeOfDay    *string  `json:"time_of_day,omitempty"`
}

type ConnectCardConfig struct {
	RedirectUri    *string `json:"redirect_uri,omitempty"`
	HideSetupGuide *bool   `json:"hide_setup_guide,omitempty"`
	AllFields      *bool   `json:"all_fields,omitempty"`
}

type DestinationConfiguration struct {
	VirtualWarehouse *string `json:"virtual_warehouse,omitempty"`
}

type DetailsResponseDataCommon struct {
	ID                       string                    `json:"id"`
	GroupID                  string                    `json:"group_id"`
	Service                  string                    `json:"service"`
	ServiceVersion           *int                      `json:"service_version"`
	Schema                   string                    `json:"schema"`
	ConnectedBy              string                    `json:"connected_by"`
	CreatedAt                time.Time                 `json:"created_at"`
	SucceededAt              time.Time                 `json:"succeeded_at"`
	FailedAt                 time.Time                 `json:"failed_at"`
	SyncFrequency            *int                      `json:"sync_frequency"`
	ScheduleType             string                    `json:"schedule_type"`
	Paused                   *bool                     `json:"paused"`
	PauseAfterTrial          *bool                     `json:"pause_after_trial"`
	DailySyncTime            string                    `json:"daily_sync_time"`
	PrivateLinkId            string                    `json:"private_link_id"`
	HybridDeploymentAgentId  string                    `json:"hybrid_deployment_agent_id"`
	ProxyAgentId             string                    `json:"proxy_agent_id"`
	NetworkingMethod         string                    `json:"networking_method"`
	DataDelaySensitivity     string                    `json:"data_delay_sensitivity"`
	DataDelayThreshold       *int                      `json:"data_delay_threshold"`
	DataChecks               *bool                     `json:"data_checks,omitempty"`
	RunSetupTests            *bool                     `json:"run_setup_tests,omitempty"`
	TrustCertificates        *bool                     `json:"trust_certificates,omitempty"`
	TrustFingerprints        *bool                     `json:"trust_fingerprints,omitempty"`
	ConnectCardConfig        *ConnectCardConfig        `json:"connect_card_config,omitempty"`
	DestinationSchemaNames   *string                   `json:"destination_schema_names,omitempty"`
	DestinationConfiguration *DestinationConfiguration `json:"destination_configuration,omitempty"`
	Schedule                 *ConnectorSchedule        `json:"schedule,omitempty"`
	Status                   StatusResponse            `json:"status"`
	// ExternalSecretsManagerId is the External Secrets Manager the connection reads its secrets
	// from. Empty when the connection doesn't use one.
	ExternalSecretsManagerId string `json:"external_secrets_manager_id"`
	// ExternalSecretsKeysConfig maps config or auth field names to secret keys in the External
	// Secrets Manager. The API removes these fields from config.
	ExternalSecretsKeysConfig map[string]string `json:"external_secrets_keys_config"`
}

type DetailsAndSetupTestsResponseDataCommon struct {
	DetailsResponseDataCommon
	SetupTests []common.SetupTestResponse `json:"setup_tests"`
}

type StatusResponse struct {
	SetupState       string                  `json:"setup_state"`
	SyncState        string                  `json:"sync_state"`
	UpdateState      string                  `json:"update_state"`
	IsHistoricalSync *bool                   `json:"is_historical_sync"`
	Tasks            []common.CommonResponse `json:"tasks"`
	Warnings         []common.CommonResponse `json:"warnings"`
}

type DetailsWithConfigResponse struct {
	common.CommonResponse
	Data struct {
		DetailsAndSetupTestsResponseDataCommon
		Config ConnectionConfigResponse `json:"config"`
	} `json:"data"`
}

type DetailsWithCustomConfigResponse struct {
	common.CommonResponse
	Data struct {
		DetailsAndSetupTestsResponseDataCommon
		Config map[string]interface{} `json:"config"`
	} `json:"data"`
}

type DetailsWithCustomMergedConfigResponse struct {
	common.CommonResponse
	Data struct {
		DetailsAndSetupTestsResponseDataCommon
		CustomConfig map[string]interface{}   `json:"config"`
		Config       ConnectionConfigResponse // no mapping here
	} `json:"data"`
}

type DetailsWithConfigNoTestsResponse struct {
	common.CommonResponse
	Data struct {
		DetailsResponseDataCommon
		Config ConnectionConfigResponse `json:"config"`
	} `json:"data"`
}

type DetailsWithCustomConfigNoTestsResponse struct {
	common.CommonResponse
	Data struct {
		DetailsResponseDataCommon
		Config map[string]interface{} `json:"config"`
	} `json:"data"`
}

type DetailsWithCustomMergedConfigNoTestsResponse struct {
	common.CommonResponse
	Data struct {
		DetailsResponseDataCommon
		CustomConfig map[string]interface{}   `json:"config"`
		Config       ConnectionConfigResponse // no mapping here
	} `json:"data"`
}

type ConnectionSchemaDetailsResponse struct {
	common.CommonResponse
	Data struct {
		SchemaChangeHandling  string                                           `json:"schema_change_handling"`
		RowFilteringSupported *bool                                            `json:"row_filtering_supported"`
		Schemas               map[string]*ConnectionSchemaConfigSchemaResponse `json:"schemas"`
	} `json:"data"`
}

type connectionCreateRequestBase struct {
	Service                   *string                   `json:"service,omitempty"`
	GroupID                   *string                   `json:"group_id,omitempty"`
	TrustCertificates         *bool                     `json:"trust_certificates,omitempty"`
	TrustFingerprints         *bool                     `json:"trust_fingerprints,omitempty"`
	RunSetupTests             *bool                     `json:"run_setup_tests,omitempty"`
	Paused                    *bool                     `json:"paused,omitempty"`
	SyncFrequency             *int                      `json:"sync_frequency,omitempty"`
	ScheduleType              *string                   `json:"schedule_type,omitempty"`
	DailySyncTime             *string                   `json:"daily_sync_time,omitempty"`
	PauseAfterTrial           *bool                     `json:"pause_after_trial,omitempty"`
	ProxyAgentId              *string                   `json:"proxy_agent_id,omitempty"`
	PrivateLinkId             *string                   `json:"private_link_id,omitempty"`
	HybridDeploymentAgentId   *string                   `json:"hybrid_deployment_agent_id,omitempty"`
	NetworkingMethod          *string                   `json:"networking_method,omitempty"`
	DataDelaySensitivity      *string                   `json:"data_delay_sensitivity"`
	DataDelayThreshold        *int                      `json:"data_delay_threshold"`
	DataChecks                *bool                     `json:"data_checks,omitempty"`
	ConnectCardConfig         *ConnectCardConfig        `json:"connect_card_config,omitempty"`
	DestinationSchemaNames    *string                   `json:"destination_schema_names,omitempty"`
	DestinationConfiguration  *DestinationConfiguration `json:"destination_configuration,omitempty"`
	ExternalSecretsManagerId  *string                   `json:"external_secrets_manager_id,omitempty"`
	ExternalSecretsKeysConfig map[string]string         `json:"external_secrets_keys_config,omitempty"`
}

type connectionCreateRequest struct {
	connectionCreateRequestBase
	Config any `json:"config,omitempty"`
	Auth   any `json:"auth,omitempty"`
}

type connectionCustomCreateRequest struct {
	connectionCreateRequestBase
	Config *map[string]interface{} `json:"config,omitempty"`
	Auth   *map[string]interface{} `json:"auth,omitempty"`
}

type connectionSchemaConfigTableUpdateRequest struct {
	Enabled *bool                                          `json:"enabled,omitempty"`
	Tables  map[string]*ConnectionSchemaConfigTableRequest `json:"tables,omitempty"`
}

type ConnectionColumnConfigListResponse struct {
	common.CommonResponse
	Data struct {
		Columns map[string]*ConnectionSchemaConfigColumnResponse `json:"columns"`
	} `json:"data"`
}

type MultipleTableColumnsConfigResponse struct {
	common.CommonResponse
	Data struct {
		Tables map[string]struct {
			Columns map[string]*ConnectionSchemaConfigColumnResponse `json:"columns"`
		} `json:"tables"`
	} `json:"data"`
}

type connectionColumnConfigUpdateRequest struct {
	Enabled *bool `json:"enabled,omitempty"`
	Hashed  *bool `json:"hashed,omitempty"`
}

type connectionUpdateRequestBase struct {
	Paused                   *bool                     `json:"paused,omitempty"`
	SyncFrequency            *int                      `json:"sync_frequency,omitempty"`
	DailySyncTime            *string                   `json:"daily_sync_time,omitempty"`
	TrustCertificates        *bool                     `json:"trust_certificates,omitempty"`
	TrustFingerprints        *bool                     `json:"trust_fingerprints,omitempty"`
	IsHistoricalSync         *bool                     `json:"is_historical_sync,omitempty"`
	ScheduleType             *string                   `json:"schedule_type,omitempty"`
	RunSetupTests            *bool                     `json:"run_setup_tests,omitempty"`
	PauseAfterTrial          *bool                     `json:"pause_after_trial,omitempty"`
	ProxyAgentId             *string                   `json:"proxy_agent_id,omitempty"`
	PrivateLinkId            *string                   `json:"private_link_id,omitempty"`
	HybridDeploymentAgentId  *string                   `json:"hybrid_deployment_agent_id,omitempty"`
	NetworkingMethod         *string                   `json:"networking_method,omitempty"`
	DataDelaySensitivity     *string                   `json:"data_delay_sensitivity,omitempty"`
	DataDelayThreshold       *int                      `json:"data_delay_threshold,omitempty"`
	DataChecks               *bool                     `json:"data_checks,omitempty"`
	DestinationConfiguration *DestinationConfiguration `json:"destination_configuration,omitempty"`
	Schedule                 *ConnectorSchedule        `json:"schedule,omitempty"`
	// ExternalSecretsManagerId holds a string to set the ESM, or json.RawMessage("null") to remove it.
	ExternalSecretsManagerId  any               `json:"external_secrets_manager_id,omitempty"`
	ExternalSecretsKeysConfig map[string]string `json:"external_secrets_keys_config,omitempty"`
}

type connectionUpdateRequest struct {
	connectionUpdateRequestBase
	Config any `json:"config,omitempty"`
	Auth   any `json:"auth,omitempty"`
}

type connectionCustomUpdateRequest struct {
	connectionUpdateRequestBase
	Config *map[string]interface{} `json:"config,omitempty"`
	Auth   *map[string]interface{} `json:"auth,omitempty"`
}

type connectionSchemaReloadRequest struct {
	ExcludeMode *string `json:"exclude_mode,omitempty"`
}

type connectionSchemaConfigUpdateRequest struct {
	SchemaChangeHandling *string                                         `json:"schema_change_handling,omitempty"`
	Schemas              map[string]*ConnectionSchemaConfigSchemaRequest `json:"schemas,omitempty"`
}

type connectionSetupTestsRequest struct {
	TrustCertificates *bool `json:"trust_certificates,omitempty"`
	TrustFingerprints *bool `json:"trust_fingerprints,omitempty"`
}

type connectionTableConfigUpdateRequest struct {
	Enabled  *bool                                           `json:"enabled,omitempty"`
	SyncMode *string                                         `json:"sync_mode,omitempty"`
	Columns  map[string]*ConnectionSchemaConfigColumnRequest `json:"columns,omitempty"`
}

type ConnectionsListResponse struct {
	common.CommonResponse
	Data struct {
		Items      []DetailsResponseDataCommon `json:"items"`
		NextCursor string                      `json:"next_cursor"`
	} `json:"data"`
}
