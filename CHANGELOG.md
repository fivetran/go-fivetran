# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased](https://github.com/fivetran/go-fivetran/compare/v1.3.23...HEAD)

## [1.3.23](https://github.com/fivetran/go-fivetran/compare/v1.3.22...v1.3.23)

### Added
- External Secrets Manager (ESM) support in the new `external_secrets_managers` package:
  - `ExternalSecretsManagerCreateService` (`client.NewExternalSecretsManagerCreate()`) for `POST /v1/external-secrets-managers`, with `Type`, `Name`, `IsHybridDeployment`, `Config` and `ConfigCustom`.
  - `ExternalSecretsManagerDetailsService` (`client.NewExternalSecretsManagerDetails()`) for `GET /v1/external-secrets-managers/{esmId}`.
  - `ExternalSecretsManagersListService` (`client.NewExternalSecretsManagersList()`) for `GET /v1/external-secrets-managers`, with `Limit` and `Cursor`. Items may be returned without config.
  - `ExternalSecretsManagerUpdateService` (`client.NewExternalSecretsManagerUpdate()`) for `PATCH /v1/external-secrets-managers/{esmId}`. Only config can be updated. The API merges the config: a field that is not sent keeps its value, and a field sent as null is removed.
  - `ExternalSecretsManagerDeleteService` (`client.NewExternalSecretsManagerDelete()`) for `DELETE /v1/external-secrets-managers/{esmId}`. The API returns 400 while the instance is used by a connection or destination.
  - `ExternalSecretsManagerEntitiesListService` (`client.NewExternalSecretsManagerEntitiesList()`) for `GET /v1/external-secrets-managers/{esmId}/entities`, and `ExternalSecretsManagersEntitiesListService` (`client.NewExternalSecretsManagersEntitiesList()`) for `GET /v1/external-secrets-managers-entities`, both with a `Type` filter (`source`, `destination` or `all`).
  - `ExternalSecretsManagerConfig` with `RoleArn`, `VaultUrl`, `TenantId`, `VaultAddress`, `VaultAuthMethod`, `VaultRole`, `VaultPath`, `Mount` and `Namespace`, and `Clear(fields ...string)` to send fields as null so an update removes them. `Clear` takes the JSON request names; an unknown name makes the call return an error without sending the request. `ConfigCustom` with nil map values also sends null.
  - `ExternalSecretsManagerConfigResponse`: `ExternalId` is returned for AWS and equals the Fivetran account ID (`client.AccountInfo()`); it may be empty if it was not sent. `VaultUrl` and `Mount` are filled from either `vault_url`/`azure_key_vault_url` and `mount`/`vault_mount`, preferring the long name.
  - Create, update and details have `Do` and `DoCustom`; every service has a `WithUserAgentSuffix` variant.
- External Secrets Manager support on connections and destinations:
  - `ConnectionCreateService` and `DestinationCreateService`: `ExternalSecretsManagerId` and `ExternalSecretsKeysConfig` (config or auth field name → secret key). A field must not be sent both in the map and in config or auth.
  - `ConnectionUpdateService` and `DestinationUpdateService`: `ExternalSecretsManagerId` to set or switch the ESM, `RemoveExternalSecretsManager` to send `external_secrets_manager_id` as null and turn ESM off, and `ExternalSecretsKeysConfig`, which the API merges into the existing mapping. When ESM is turned off, every mapped field must be sent with a value in config or auth.
  - `ExternalSecretsManagerId` and `ExternalSecretsKeysConfig` in `DetailsResponseDataCommon` (connections) and `DestinationDetailsBase` (destinations). The API removes mapped fields from config.
  - `ConnectorMetadata.ExternalSecretsKeysConfig`: the fields that can be read from an ESM, matching `DestinationMetadata.ExternalSecretsKeysConfig`. Returned by the details endpoint, for internal accounts only.

## [1.3.22](https://github.com/fivetran/go-fivetran/compare/v1.3.21...v1.3.22)

### Added
- `TransformationConfig.SchemaName`: the base schema name of a QUICKSTART transformation. Models are written to `<schema_name>_staging` and `<schema_name>_reports`. Optional on create, where the default name is used when it is omitted; changing it on update flags all models for a full refresh. Returned as `SchemaName` in the transformation config response, which always holds the resolved name.

## [1.3.21](https://github.com/fivetran/go-fivetran/compare/v1.3.20...v1.3.21)

### Added
- Account-level log service support. The config is sent with `ConfigCustom` and returned as a map in `ExternalLoggingCustomResponse`; there is no typed `ExternalLoggingConfig` variant.
  - `ExternalLoggingAccountCreateService` (`client.NewExternalLoggingAccountCreate()`) for `POST /v1/external-logging/account`, with `RunSetupTests`, `DoCustom` and `DoCustomWithUserAgentSuffix`.
  - `ExternalLoggingAccountDetailsService` (`client.NewExternalLoggingAccountDetails()`) for `GET /v1/external-logging/account`, with `DoCustom` and `DoCustomWithUserAgentSuffix`.
  - `ExternalLoggingAccountUpdateService` (`client.NewExternalLoggingAccountUpdate()`) for `PATCH /v1/external-logging/account`, with `RunSetupTests`, `DoCustom` and `DoCustomWithUserAgentSuffix`.
  - `ExternalLoggingAccountDeleteService` (`client.NewExternalLoggingAccountDelete()`) for `DELETE /v1/external-logging/account`, with `Do` and `DoWithUserAgentSuffix`.
  - `ExternalLoggingAccountSetupTestsService` (`client.NewExternalLoggingAccountSetupTests()`) for `POST /v1/external-logging/account/test`, with `Do` and `DoWithUserAgentSuffix`.

## [1.3.20](https://github.com/fivetran/go-fivetran/compare/v1.3.19...v1.3.20)

### Added
- `TransformationProjectConfig.UseLatestPatchVersion` (Private Preview): whether the project runs on the latest patch version of its dbt minor version. Setting it to false requires a full dbt version. Returned as `UseLatestPatchVersion` in the project config response.

## [1.3.19](https://github.com/fivetran/go-fivetran/compare/v1.3.18...v1.3.19)

### Added
- `TransformationProjectConfig.ShouldRunDbtDeps`: whether `dbt deps` installs the dbt packages before each transformation run. Returned as `ShouldRunDbtDeps` in the project config response.
- `TransformationProjectDetailsService.DoCustomMerged`: returns typed project config alongside custom config fields, matching the create and update services.

## [1.3.18](https://github.com/fivetran/go-fivetran/compare/v1.3.17...v1.3.18)

### Removed
- `DetailsResponseDataCommon.ConnectorSdkPackageId`, added in 1.3.16.

## [1.3.17](https://github.com/fivetran/go-fivetran/compare/v1.3.16...v1.3.17)

### Added
- Log service types metadata support, mirroring the destination and connector types metadata endpoints:
  - `LogServiceMetadataDetailsService` (`client.NewLogServiceMetadataDetails()`) for `GET /v1/metadata/log-service-types/{service}`, with `Do` and `DoWithUserAgentSuffix`.
  - `LogServiceMetadataListService` (`client.NewLogServiceMetadataList()`) for `GET /v1/metadata/log-service-types`, with `Limit` and `Cursor`.
  - `LogServiceMetadata`, `LogServiceMetadataResponse` and `LogServiceMetadataListResponse` types. `Config` is returned by the details endpoint only.
- `SetupTests` field on the log service create, details and update responses, including the custom (`DoCustom`) and custom merged ones, so setup test results from a create or update can be shown.
- User agent suffix variants for the group-level log service services, matching the destination and connection ones, so callers such as the Terraform provider can tag requests per resource:
  - `ExternalLoggingCreateService`, `ExternalLoggingDetailsService` and `ExternalLoggingUpdateService`: `DoWithUserAgentSuffix`, `DoCustomWithUserAgentSuffix` and `DoCustomMergedWithUserAgentSuffix`.
  - `ExternalLoggingDeleteService`, `ExternalLoggingSetupTestsService` and `ExternalLoggingListService`: `DoWithUserAgentSuffix`.

### Fixed
- `ExternalLoggingUpdateService.RunSetupTests` value was never sent in the request.

## [1.3.16](https://github.com/fivetran/go-fivetran/compare/v1.3.15...v1.3.16)

### Added
- `DetailsResponseDataCommon.ConnectorSdkPackageId`: the ID of the package deployed to a Connector SDK connection, returned by the connection details endpoint. Not set for other connections or when no package is deployed.

## [1.3.15](https://github.com/fivetran/go-fivetran/compare/v1.3.14...v1.3.15)

### Added
- Destination types metadata support, mirroring the connector types metadata endpoints:
  - `DestinationMetadataDetailsService` (`client.NewDestinationMetadataDetails()`) for `GET /v1/metadata/destination-types/{service}`, with `Do` and `DoWithUserAgentSuffix`.
  - `DestinationMetadataListService` (`client.NewDestinationMetadataList()`) for `GET /v1/metadata/destination-types`, with `Limit` and `Cursor`.
  - `DestinationMetadata`, `DestinationMetadataResponse` and `DestinationMetadataListResponse` types. Besides the fields shared with `ConnectorMetadata`, `DestinationMetadata` carries `SupportedRegions`, `SupportsHybridDeployment`, `SupportedNetworkingMethods`, `SupportsPrivateLink`, `PrivateLinkTypes` and `ExternalSecretsKeysConfig`. `Config` and `ExternalSecretsKeysConfig` are returned by the details endpoint only; `ExternalSecretsKeysConfig` is returned for internal accounts only.
- User agent suffix variants for the destination services, matching the connection ones, so callers such as the Terraform provider can tag requests per resource:
  - `DestinationCreateService.DoCustomWithUserAgentSuffix`
  - `DestinationUpdateService.DoCustomWithUserAgentSuffix`
  - `DestinationDetailsService.DoCustomWithUserAgentSuffix`
  - `DestinationDeleteService.DoWithUserAgentSuffix`

### Changed
- CI now runs on Go 1.26.10 (eMudhra certificate compromise). The `go.mod` minimum version is unchanged.

## [1.3.14](https://github.com/fivetran/go-fivetran/compare/v1.3.13...v1.3.14)

### Fixed
- Private link config field `private_dns_regions` renamed to `private_dns_records` to match the API: `PrivateLinkConfig.PrivateDnsRecords` setter added, `PrivateLinkConfigResponse.PrivateDnsRegions` renamed to `PrivateDnsRecords`.

### Deprecated
- `PrivateLinkConfig.PrivateDnsRegions` setter; use `PrivateLinkConfig.PrivateDnsRecords`.

## [1.3.13](https://github.com/fivetran/go-fivetran/compare/v1.3.12...v1.3.13)

### Added
- `RowFilter` table-level setting for connection schema config: `ConnectionSchemaConfigTable.RowFilter(json.RawMessage)` setter, plus `RowFilter` fields on `ConnectionSchemaConfigTableRequest` and `ConnectionSchemaConfigTableResponse`. A nil value omits `row_filter` (existing filter unchanged), `json.RawMessage("null")` deletes the filter, and an object creates or replaces it.
- `RowFilteringSupported` field to `ConnectionSchemaDetailsResponse` data.

## [1.3.12](https://github.com/fivetran/go-fivetran/compare/v1.3.11...v1.3.12)

### Added
- `data_checks` field (optional bool) to connection create, update, and details responses.

## [1.3.11](https://github.com/fivetran/go-fivetran/compare/v1.3.10...v1.3.11)

### Fixed
- `MultipleTableColumnsConfigResponse` struct now correctly deserializes the API response with the `columns` wrapper under each table, matching the actual batch source columns endpoint format.

## [1.3.10](https://github.com/fivetran/go-fivetran/compare/v1.3.9...v1.3.10)

### Added
- `SupportsSchemaReload` field to `ConnectorMetadata` for checking if a connector type supports the schema reload endpoint. Clients can use this flag to determine upfront whether schema reload is supported (UCM = false, others = true).
- `FetchSourceColumnsService` for batch source column fetching via the new batch columns endpoint.

## [1.3.9](https://github.com/fivetran/go-fivetran/compare/v1.3.8...v1.3.9)

## Added
- `ParentTable` field to `ConnectionSchemaConfigTableResponse` for deserializing core-table/child-table grouping from connection schema config responses.

## [1.3.8](https://github.com/fivetran/go-fivetran/compare/v1.3.7...v1.3.8)

## Added
- Connection create/update/details support for Terraform-managed connection v2 fields:
  `schedule_type`, `connect_card_config`, `destination_schema_names`, and `destination_configuration`.

## [1.3.7](https://github.com/fivetran/go-fivetran/compare/v1.3.6...v1.3.7)

## Added
- `RunSetupTests`, `TrustCertificates`, and `TrustFingerprints` fields to `DetailsResponseDataCommon` for correct deserialization of connection GET/create responses.

## [1.3.6](https://github.com/fivetran/go-fivetran/compare/v1.3.5...v1.3.6)

## Added
- Request-level User-Agent suffix helpers for attributing calls without mutating shared client state:
  `HttpService.DoWithUserAgentSuffix`, connection create/details/update/delete suffix variants,
  and `MetadataDetailsService.DoWithUserAgentSuffix`.

## [1.3.5](https://github.com/fivetran/go-fivetran/compare/v1.3.4...v1.3.5)

## Added
- `FieldStatus` field to connector metadata `Property` deserialization.

## [1.3.4](https://github.com/fivetran/go-fivetran/compare/v1.3.3...v1.3.4)

## Added
- `Nullable`, `Format`, and `Immutable` fields to connector metadata `Property` deserialization.

## [1.3.3](https://github.com/fivetran/go-fivetran/compare/v1.3.2...v1.3.3)

## Fixed
- Deserialization of `SetupTestResponse` field `Details`, to be of type `interface{}`.

## [1.3.2](https://github.com/fivetran/go-fivetran/compare/v1.3.1...v1.3.2)

## Added
- `connector_sdk` module with full Connector SDK package CRUD support: Create, Get, List, Update, Delete.
- `ConnectorSdkPackageData` type with `FileSha256Hash` field for package integrity verification.
- `DoMultipart()` method on `HttpService` for `multipart/form-data` file uploads (used by package Create and Update).
- Client methods: `NewConnectorSdkPackageCreate()`, `NewConnectorSdkPackageDetails()`, `NewConnectorSdkPackageUpdate()`, `NewConnectorSdkPackageDelete()`, `NewConnectorSdkPackageList()`.

## [1.3.1](https://github.com/fivetran/go-fivetran/compare/v1.3.0...v1.3.1)

## Added
- `ConfigurableVariables` field (`map[string]interface{}`) to `transformationConfigResponse`, deserializing `configurable_variables` from `GET /transformations/{id}` and `GET /transformations` responses.
- `ConfigurableVariables` field (`*map[string]interface{}`) to `transformationConfigRequest`, serializing `configurable_variables` in `POST /transformations` and `PATCH /transformations/{id}` requests.
- `configurableVariables` field to `TransformationConfig` builder struct with `ConfigurableVariables(value map[string]interface{})` builder method.

## Changed
- Renamed `ConfigurableVarDefinition` to `ConfigurableVariableDefinition` to align with the API field name (`configurable_variables`).
- Renamed `ConfigurableVars` field on `quickstartPackageResponseBase` to `ConfigurableVariables`.

## [1.3.0](https://github.com/fivetran/go-fivetran/compare/v1.2.9...v1.3.0)

## Added
- `ConfigurableVarDefinition` struct with fields `Type`, `Description`, `AllowedValues` for Quickstart package configurable variable definitions.
- `ConfigurableVars` field (`map[string]ConfigurableVarDefinition`) to `quickstartPackageResponseBase`, deserializing `configurable_variables` from `GET /transformations/package-metadata/{id}` and `GET /transformations/package-metadata` responses.

## [1.2.9](https://github.com/fivetran/go-fivetran/compare/v1.2.8...v1.2.9)

## Added
- `destination_schema_names` field for [creating Connection](https://fivetran.com/docs/rest-api/api-reference/connections/create-connection?service=#destination_schema_names).

## [1.2.8](https://github.com/fivetran/go-fivetran/compare/v1.2.7...v1.2.8)

## Added
Support flexible sync schedule for connector:
- `ConnectorSchedule` struct with fields `ScheduleType`, `Cron`, `DaysOfWeek`, `Interval`, `TimeOfDay`
- `ConnectionUpdateService.Schedule` method
- `DetailsResponseDataCommon.Schedule` field in response

## [1.2.7](https://github.com/fivetran/go-fivetran/compare/v1.2.6...v1.2.7)

## Added
Support Proxy Agent Id in Destination API:
- `DestinationCreateService.proxyAgentId`
- `DestinationModifyService.proxyAgentId`
- `DestinationDetailsService.proxyAgentId`

## [1.2.6](https://github.com/fivetran/go-fivetran/compare/v1.2.5...v1.2.6)

## Added
Support for custom config (`map[string]interface{}`) for external log details:
- `ExternalLoggingDetailsService.DoCustom` method
- `ExternalLoggingDetailsService.DoCustomMerged` method

## [1.2.5](https://github.com/fivetran/go-fivetran/compare/v1.2.4...v1.2.5)

## Added
Support for custom config (`map[string]interface{}`) for destinations:
- `DestinationSetupTestsService.DoCustom` method

## [1.2.4](https://github.com/fivetran/go-fivetran/compare/v1.2.3...v1.2.4)

## Added
- `AccountInfoService` for getting information about current account from API key

## [1.2.3](https://github.com/fivetran/go-fivetran/compare/v1.2.2...v1.2.3)

## Added
- `GroupID` and `Schema` methods to `ConnectionsListService` for filtering connection list by group ID and schema name

## [1.2.2](https://github.com/fivetran/go-fivetran/compare/v1.2.1...v1.2.2)

## Added
- field `Host` into `privatelink.PrivateLinkResponseBase`

## [1.2.1](https://github.com/fivetran/go-fivetran/compare/v1.2.0...v1.2.1)

## Updated
Change method in `ProxyRegenerateSecretsService` 

## [1.2.0](https://github.com/fivetran/go-fivetran/compare/v1.1.1...v1.2.0)

## Added
- fields `ClientCert` and `ClientPrivateKey` from `proxy.ProxyCreateData`
Supported the following Fivetran API endpoint for Proxy Agents Management:
- [Regenerate Secrets for Proxy Agent](https://fivetran.com/docs/rest-api/api-reference/proxy-agent/regenerate-secrets-proxy-agent)
Supported the following Fivetran API endpoints:
- [Retrieve connector configuration metadata](https://fivetran.com/docs/rest-api/api-reference/connector-metadata/metadata-connector-config)
- [Retrieve source metadata](https://fivetran.com/docs/rest-api/api-reference/connector-metadata/metadata-connectors)

## Removed
- field `ProxyServerUri` from `proxy.ProxyCreateData`

## Breaking changes
- Service `ConnectionsSourceMetadataService` replaced with `MetadataListService`

## [1.1.1](https://github.com/fivetran/go-fivetran/compare/v1.1.0...v1.1.1)

## Re-release
- Re-release due to issues with https://pkg.go.dev/github.com/fivetran/go-fivetran

## [1.1.0](https://github.com/fivetran/go-fivetran/compare/v1.0.6...v1.1.1)

## Added
-  Add `IsDeprecated`, `ReplacementRoleName` to `RolesListResponse`

## Updated
In order to synchronize terminology, we have renamed all services and structures that use incorrect terminology:
- `connectors` package is now called `connections`. All services, data structures, methods with names like `Connector*` are now named `Connection*`
- `teams` package - all nested services, data structures, methods with names like `TeamConnector*` are now named `TeamConnection*`
- `users` package - all nested services, data structures, methods with names like `UserConnector*` are now named `UserConnection*`
- `certificates` package - all nested services, data structures, methods with names like `ConnectorCertificate*` are now named `ConnectionCertificate*`
- `fingerprints` package - all nested services, data structures, methods with names like `ConnectorFingerprint*` are now named `ConnectionFingerprint*`
- `GroupListConnectorsService`  are now named `GroupListConnectionsService`
- all services, data structures, methods with names like `*Modify*` are now named `*Update*`

## Removed
Removed the following Fivetran API endpoints:
- [Retrieve dbt model details](https://fivetran.com/docs/rest-api/dbt-transformation-management#retrievedbtprojectmodeldetails)
- [Retrieve dbt models list](https://fivetran.com/docs/rest-api/dbt-transformation-management#retrievedbtprojectmodels)
- [Create dbt project](https://fivetran.com/docs/rest-api/dbt-transformation-management#createdbtproject)
- [Retrieve dbt projects list](https://fivetran.com/docs/rest-api/dbt-transformation-management#retrievedbtprojects)
- [Retrieve dbt project details](https://fivetran.com/docs/rest-api/dbt-transformation-management#retrievedbtprojectdetails)
- [Update dbt project](https://fivetran.com/docs/rest-api/dbt-transformation-management#modifydbtproject)
- [Delete dbt project](https://fivetran.com/docs/rest-api/dbt-transformation-management#deletedbtproject)
- [Test dbt Project](https://fivetran.com/docs/rest-api/transformations-for-dbt-core-management#testdbtproject)

## [1.0.7](https://github.com/fivetran/go-fivetran/compare/v1.0.6...v1.0.7)

Supported the following Fivetran API endpoints:
- [List all destinations within account](https://fivetran.com/docs/rest-api/api-reference/destinations/list-destinations)
- [List all connectors within account](https://fivetran.com/docs/rest-api/api-reference/connectors/list-connectors)
- [List all Log Services](https://fivetran.com/docs/rest-api/api-reference/log-service-management/list-log-services)

Our old API for dbt projects and transformations is marked as deprecated. Supported the following Fivetran API endpoints:
- [Create Transformation Project](https://fivetran.com/docs/rest-api/api-reference/transformation-projects-management/create-transformation-project)
- [Delete Transformation Project](https://fivetran.com/docs/rest-api/api-reference/transformation-projects-management/delete-transformation-project)
- [List all Transformation Projects within Account](https://fivetran.com/docs/rest-api/api-reference/transformation-projects-management/list-all-transformation-projects)
- [Retrieve Transformation Project Details](https://fivetran.com/docs/rest-api/api-reference/transformation-projects-management/transformation-project-details)
- [Test Transformation Project](https://fivetran.com/docs/rest-api/api-reference/transformation-projects-management/test-transformation-project)
- [Update Transformation Project](https://fivetran.com/docs/rest-api/api-reference/transformation-projects-management/modify-transformation-project)
- [Create Transformation](https://fivetran.com/docs/rest-api/api-reference/transformation-management/create-transformation)
- [Update Transformation](https://fivetran.com/docs/rest-api/api-reference/transformation-management/update-transformation)
- [Delete Transformation](https://fivetran.com/docs/rest-api/api-reference/transformation-management/delete-transformation)
- [Retrieve Transformation Details](https://fivetran.com/docs/rest-api/api-reference/transformation-management/transformation-details)
- [List all Transformations within Account](https://fivetran.com/docs/rest-api/api-reference/transformation-management/transformations-list)
- [Upgrade Transformation Package](https://fivetran.com/docs/rest-api/api-reference/transformation-management/upgrade-transformation-package)
- [Run Transformation](https://fivetran.com/docs/rest-api/api-reference/transformation-management/run-transformation)
- [Cancel Transformation](https://fivetran.com/docs/rest-api/api-reference/transformation-management/cancel-transformation)
- [List All Quickstart Package Metadata](https://fivetran.com/docs/rest-api/api-reference/transformation-management/transformation-package-metadata-list)
- [Retrieve Quickstart Package Metadata Details](https://fivetran.com/docs/rest-api/api-reference/transformation-management/transformation-package-metadata-details)

## [1.0.6](https://github.com/fivetran/go-fivetran/compare/v1.0.5...v1.0.6)

## Added
- Fields `ConnectorModifyService.dataDelayThreshold` and `ConnectorModifyService.dataDelaySensitivity`
- Fields `ConnectorCreateService.dataDelayThreshold` and `ConnectorCreateService.dataDelaySensitivity`

## [1.0.5](https://github.com/fivetran/go-fivetran/compare/v1.0.4...v1.0.5)

## Added
-  Add `is_primary_key` to `ConnectorSchemaConfigColumn`

## [1.0.4](https://github.com/fivetran/go-fivetran/compare/v1.0.3...v1.0.4)

## Added
- Fix `PrivateLinkCreateService.Do` with `PrivateLinkCreateService.ConfigCustom`

## [1.0.3](https://github.com/fivetran/go-fivetran/compare/v1.0.2...v1.0.3)

## Added
- Field `HybridDeploymentAgentCreateService.authType`
- Field `HybridDeploymentAgentReAuthService.authType`
- Field `HybridDeploymentAgentCreateResponse.Token`
- Service `HybridDeploymentAgentResetCredentialsService`

## [1.0.2](https://github.com/fivetran/go-fivetran/compare/v1.0.1...v1.0.2)

## Added
Support for custom config (`map[string]interface{}`) for private links:
- `PrivateLinkCreateService.ConfigCustom` and `PrivateLinkCreateService.DoCustom` methods
- `PrivateLinkModifyService.ConfigCustom` and `PrivateLinkModifyService.DoCustom` methods
- `PrivateLinkDetailsService.DoCustom` method

## [1.0.1](https://github.com/fivetran/go-fivetran/compare/v1.0.0...v1.0.1)

## Added
- `PrivateDnsRegions` field in `privatelink.PrivateLinkConfig`

## [1.0.0](https://github.com/fivetran/go-fivetran/compare/v0.9.4...v1.0.0)

Renamed the following service from Local Processing Agent to Hybrid Deployment Agent:
- LocalProcessingAgentCreateService to HybridDeploymentAgentCreateService
- LocalProcessingAgentListService to HybridDeploymentAgentListService
- LocalProcessingAgentDetailsService to HybridDeploymentAgentDetailsService
- LocalProcessingAgentDeleteService to HybridDeploymentAgentDeleteService
- LocalProcessingAgentReAuthService to HybridDeploymentAgentReAuthService

Rename fields:
- `DestinationCreateService.localProcessingAgentId` to `DestinationCreateService.hybridDeploymentAgentId`
- `DestinationModifyService.localProcessingAgentId` to `DestinationCreateService.hybridDeploymentAgentId`
- `DestinationDetailsService.localProcessingAgentId` to `DestinationCreateService.hybridDeploymentAgentId`
- `ConnectorCreateService.localProcessingAgentId` to `DestinationCreateService.hybridDeploymentAgentId`
- `ConnectorModifyService.localProcessingAgentId` to `DestinationCreateService.hybridDeploymentAgentId`
- `ConnectorDetailsService.localProcessingAgentId` to `DestinationCreateService.hybridDeploymentAgentId`

## [0.9.3](https://github.com/fivetran/go-fivetran/compare/v0.9.2...v0.9.4)

Supported the following Fivetran API endpoints:
- Transformations for dbt Core Management: [Test dbt Project](https://fivetran.com/docs/rest-api/transformations-for-dbt-core-management#testdbtproject)

## [0.9.2](https://github.com/fivetran/go-fivetran/compare/v0.9.1...v0.9.2)

## Fixed
- Issue with `DestinationConfigResponse.data.config.is_private_key_encrypted`

## [0.9.1](https://github.com/fivetran/go-fivetran/compare/v0.9.0...v0.9.1)

## Fixed
- Allow to pass `nil` into ConnectorCreateService.SyncFrequency and ConnectorModifyService.SyncFrequency.

## [0.9.0](https://github.com/fivetran/go-fivetran/compare/v0.8.8...v0.9.0)

## Added
- Ability to modify `gitRemoteUrl` field in `dbt.DbtProjectModifyService`

## Removed
- fields `Token` and `Salt` from `proxy.ProxyData`

## [0.8.8](https://github.com/fivetran/go-fivetran/compare/v0.8.7...v0.8.8)

## Fixed
- Response model for [Retrieve Source Table Columns Config](https://fivetran.com/docs/rest-api/connectors#retrievesourcetablecolumnsconfig) fixed.

## Added
- New field `connectors.ConnectorSchemaConfigTableResponse.SupportsColumnsConfig` added.

## [0.8.7](https://github.com/fivetran/go-fivetran/compare/v0.8.6...v0.8.7)

## Added
Support for a new endpoints:
- [Create a Connector Schema Config](https://fivetran.com/docs/rest-api/connectors#createaconnectorschemaconfig)

## [0.8.6](https://github.com/fivetran/go-fivetran/compare/v0.8.5...v0.8.6)

## Added

Supported the following Fivetran API endpoints for Local Processing Agent Management:
- [Create a Local Processing Agent](https://fivetran.com/docs/rest-api/local-processing-agent-management#createalocalprocessingagent)
- [List Local Processing Agents](/docs/rest-api/local-processing-agent-management#listlocalprocessingagents)
- [Retrieve Local Processing Agent Details](/docs/rest-api/local-processing-agent-management#retrievelocalprocessingagentdetails)
- [Delete a Local Processing Agent](/docs/rest-api/local-processing-agent-management#deletealocalprocessingagent)
- [Regenerate authentication keys for a Local Processing Agent](/docs/rest-api/local-processing-agent-management#regeneratekeys)

Supported the following Fivetran API endpoints for Private Links Management::
- [List all Private Links within Account](https://fivetran.com/docs/rest-api/private-links-management#listallprivatelinkswithinaccount)

Added fields to support setting up Local Processing Agent in Destination API:
- `DestinationCreateService.localProcessingAgentId`
- `DestinationModifyService.localProcessingAgentId`
- `DestinationDetailsService.localProcessingAgentId`

Added fields to support setting up Private Link in Destination API:
- `DestinationCreateService.privateLinkId`
- `DestinationModifyService.privateLinkId`
- `DestinationDetailsService.privateLinkId`

Added fields to support setting up Networking Method in Destination API:
- `DestinationCreateService.networkingMethod`
- `DestinationModifyService.networkingMethod`
- `DestinationDetailsService.networkingMethod`

Added fields to support setting up Local Processing Agent in Connector API:
- `ConnectorCreateService.localProcessingAgentId`
- `ConnectorModifyService.localProcessingAgentId`
- `ConnectorDetailsService.localProcessingAgentId`

Added fields to support setting up Proxy Agent in Connector API:
- `ConnectorCreateService.proxyAgentId`
- `ConnectorModifyService.proxyAgentId`
- `ConnectorDetailsService.proxyAgentId`

Added fields to support setting up Private Link in Connector API:
- `ConnectorCreateService.privateLinkId`
- `ConnectorModifyService.privateLinkId`
- `ConnectorDetailsService.privateLinkId`

Added fields to support setting up Networking Method in Connector API:
- `ConnectorCreateService.networkingMethod`
- `ConnectorModifyService.networkingMethod`
- `ConnectorDetailsService.networkingMethod`

## Removed
Removed the following deprecated Fivetran API endpoints for Proxy Agents Management:
- [Attach connection to the proxy agent](https://fivetran.com/docs/rest-api/proxy-management#attachconnectiontotheproxyagent)
- [Detach connection from the proxy agent](https://fivetran.com/docs/rest-api/proxy-management#detachconnectionformtheproxyagent)

Removed the following deprecated Fivetran API endpoints for Private Links Management:
- [List all Private Links within Group](https://fivetran.com/docs/rest-api/private-links-management#listallprivatelinkswithingroup)

## [0.8.5](https://github.com/fivetran/go-fivetran/compare/v0.8.4...v0.8.5)

## Added

Supported the following Fivetran API endpoints for Proxy Agents Management:
- [Create a Proxy Agent](https://fivetran.com/docs/rest-api/proxy-management#createaproxyagent)
- [List all Proxy Agents](https://fivetran.com/docs/rest-api/proxy-management#listallproxyagents)
- [Retrieve Proxy Agent Details](https://fivetran.com/docs/rest-api/proxy-management#retrieveproxyagentdetails)
- [Delete a Proxy Agent](https://fivetran.com/docs/rest-api/proxy-management#deleteaproxyagent)
- [Return all connections attached to the proxy agent](https://fivetran.com/docs/rest-api/proxy-management#returnsallconnectionsattachedtotheproxyagent)
- [Attach connection to the proxy agent](https://fivetran.com/docs/rest-api/proxy-management#attachconnectiontotheproxyagent)
- [Detach connection from the proxy agent](https://fivetran.com/docs/rest-api/proxy-management#detachconnectionformtheproxyagent)

## [0.8.4](https://github.com/fivetran/go-fivetran/compare/v0.8.3...v0.8.4)

## Added
Added fields to support Shift my UTC offset with daylight savings time (US Only) in Destination API:
- `DestinationCreateService.daylightSavingTimeEnabled`
- `DestinationModifyService.daylightSavingTimeEnabled`
- `DestinationDetailsService.daylightSavingTimeEnabled`

Removed unneccessary field `service` from Private Links API `PrivateLinksCreateService`

## [0.8.3](https://github.com/fivetran/go-fivetran/compare/v0.8.2...v0.8.3)

## Added
Support for custom config (`map[string]interface{}`) for destinations:
- `DestinationCreateService.ConfigCustom` and `DestinationCreateService.DoCustom` methods
- `DestinationModifyService.ConfigCustom` and `DestinationModifyService.DoCustom` methods
- `DestinationDetailsService.DoCustom` method

## [0.8.2](https://github.com/fivetran/go-fivetran/compare/v0.8.0...v0.8.2)

## Added

Supported the following Fivetran API endpoints for Private Links Management:
- [Create a Private Link](https://fivetran.com/docs/rest-api/private-links-management#createaprivatelink)
- [List all Private Links within Group](https://fivetran.com/docs/rest-api/private-links-management#listallprivatelinkswithingroup)
- [Retrieve Private Link Details](https://fivetran.com/docs/rest-api/private-links-management#retrieveprivatelinkdetails)
- [Update a Private Link](https://fivetran.com/docs/rest-api/private-links-management#updateaprivatelink)
- [Delete a Private Link](https://fivetran.com/docs/rest-api/private-links-management#deleteaprivatelink)

## [0.8.0](https://github.com/fivetran/go-fivetran/compare/v0.7.15...v0.8.0)

## Added

Supported the following Fivetran API endpoints:
- User Management API Connector memberships: [List all connector memberships](https://fivetran.com/docs/rest-api/users#listallconnectormemberships)
- User Management API Connector memberships: [Retrieve connector membership](https://fivetran.com/docs/rest-api/users#retrieveconnectormembership)
- User Management API Connector memberships: [Add connector membership](https://fivetran.com/docs/rest-api/users#addconnectormembership)
- User Management API Connector memberships: [Update connector membership](https://fivetran.com/docs/rest-api/users#updateconnectormembership)
- User Management API Connector memberships: [Delete connector membership](https://fivetran.com/docs/rest-api/users#deleteconnectormembership)
- User Management API Group memberships: [List all group memberships](https://fivetran.com/docs/rest-api/users#listallgroupmemberships)
- User Management API Group memberships: [Retrieve group membership](https://fivetran.com/docs/rest-api/users#retrievegroupmembership)
- User Management API Group memberships: [Add group membership](https://fivetran.com/docs/rest-api/users#addgroupmembership)
- User Management API Group memberships: [Update group membership](https://fivetran.com/docs/rest-api/users#updategroupmembership)
- User Management API Group memberships: [Delete group membership](https://fivetran.com/docs/rest-api/users#deletegroupmembership)

Added fields to support Google Cloud Logging:
- `ExternalLoggingConfig.projectId`

## [0.7.15](https://github.com/fivetran/go-fivetran/compare/v0.7.14...v0.7.15)

## Added
- Support for [Retrieve Group Service Account](https://fivetran.com/docs/rest-api/groups#retrievegroupserviceaccount) endpoint.
- Support for [Retrieve Group Public SSH Key](https://fivetran.com/docs/rest-api/groups#retrievegrouppublicsshkey) endpoint.

## [0.7.14](https://github.com/fivetran/go-fivetran/compare/v0.7.13...v0.7.14)

## Added

- Support for missing `auth` fields for connectors.
- OneLake Data-Lake support.


## [0.7.13](https://github.com/fivetran/go-fivetran/compare/v0.7.12...v0.7.13)

## Added

Added fields to support Azure Data Lake Storage:
- `DestinationConfig.storageAccountName`
- `DestinationConfig.containerName`
- `DestinationConfig.tenantId`
- `DestinationConfig.clientId`
- `DestinationConfig.secretValue`

## [0.7.12](https://github.com/fivetran/go-fivetran/compare/v0.7.11...v0.7.12)

## Added

Supported the following Fivetran API endpoints:
- [List all approved certificates for connector](https://fivetran.com/docs/rest-api/certificates#listallapprovedcertificatesforconnector)
- [List all approved fingerprints for connector](https://fivetran.com/docs/rest-api/certificates#listallapprovedfingerprintsforconnector)
- [Retrieve a connector certificate details](https://fivetran.com/docs/rest-api/certificates#retrieveaconnectorcertificatedetails)
- [Retrieve a connector fingerprint details](https://fivetran.com/docs/rest-api/certificates#retrieveaconnectorfingerprintdetails)
- [Revoke a connector certificate](https://fivetran.com/docs/rest-api/certificates#revokeaconnectorcertificate)
- [Revoke a connector fingerprint](https://fivetran.com/docs/rest-api/certificates#revokeaconnectorfingerprint)
- [List all approved certificates for destination](https://fivetran.com/docs/rest-api/certificates#listallapprovedcertificatesfordestination)
- [List all approved fingerprints for destination](https://fivetran.com/docs/rest-api/certificates#listallapprovedfingerprintsfordestination)
- [Retrieve a destination certificate details](https://fivetran.com/docs/rest-api/certificates#retrieveadestinationcertificatedetails)
- [Retrieve a destination fingerprint details](https://fivetran.com/docs/rest-api/certificates#retrieveadestinationfingerprintdetails)
- [Revoke a destination certificate](https://fivetran.com/docs/rest-api/certificates#revokeadestinationcertificate)
- [Revoke a destination fingerprint](https://fivetran.com/docs/rest-api/certificates#revokeadestinationfingerprint)
- [Modify a connector database schema config](https://fivetran.com/docs/rest-api/connectors#modifyaconnectordatabaseschemaconfig)
- [Modify a connector table config](https://fivetran.com/docs/rest-api/connectors#modifyaconnectortableconfig)
- [Modify a connector column config](https://fivetran.com/docs/rest-api/connectors#modifyaconnectorcolumnconfig)
- [Connect Card](https://fivetran.com/docs/rest-api/connectors/connect-card)

## Updated
Extended response object for the following endpoints:
- [Approve a connector certificate](https://fivetran.com/docs/rest-api/certificates#approveaconnectorcertificate)
- [Approve a connector fingerprint](https://fivetran.com/docs/rest-api/certificates#approveaconnectorfingerprint)
- [Approve a destination certificate](https://fivetran.com/docs/rest-api/certificates#approveadestinationcertificate)
- [Approve a destination fingerprint](https://fivetran.com/docs/rest-api/certificates#approveadestinationfingerprint)

## [0.7.11](https://github.com/fivetran/go-fivetran/compare/v0.7.10...v0.7.11)

## Added

Supported the following Fivetran API endpoints:
- Team Management API: [List all teams](https://fivetran.com/docs/rest-api/teams#listallteams)
- Team Management API: [Retrieve team details](https://fivetran.com/docs/rest-api/teams#retrieveteamdetails)
- Team Management API: [Create a team](https://fivetran.com/docs/rest-api/teams#createateam)
- Team Management API: [Modify a team](https://fivetran.com/docs/rest-api/teams#modifyateam)
- Team Management API: [Delete a team role in the account](https://fivetran.com/docs/rest-api/teams#deleteteamroleinaccount)
- Team Management API: [Delete a team](https://fivetran.com/docs/rest-api/teams#deleteateam)
- Team Management API User memberships: [List all user memberships](https://fivetran.com/docs/rest-api/teams#listallusermemberships)
- Team Management API User memberships: [Retrieve user membership](https://fivetran.com/docs/rest-api/teams#retrieveusermembershipinateam)
- Team Management API User memberships: [Add a user to a team](https://fivetran.com/docs/rest-api/teams#addausertoateam)
- Team Management API User memberships: [Modify a user membership](https://fivetran.com/docs/rest-api/teams#modifyausermembership)
- Team Management API User memberships: [Delete a user from a team](https://fivetran.com/docs/rest-api/teams#deleteauserfromateam)
- Team Management API Connector memberships: [List all connector memberships](https://fivetran.com/docs/rest-api/teams#listallconnectormemberships)
- Team Management API Connector memberships: [Retrieve connector membership](https://fivetran.com/docs/rest-api/teams#retrieveconnectormembership)
- Team Management API Connector memberships: [Add connector membership](https://fivetran.com/docs/rest-api/teams#addconnectormembership)
- Team Management API Connector memberships: [Update connector membership](https://fivetran.com/docs/rest-api/teams#updateconnectormembership)
- Team Management API Connector memberships: [Delete connector membership](https://fivetran.com/docs/rest-api/teams#deleteconnectormembership)
- Team Management API Group memberships: [List all group memberships](https://fivetran.com/docs/rest-api/teams#listallgroupmemberships)
- Team Management API Group memberships: [Retrieve group membership](https://fivetran.com/docs/rest-api/teams#retrievegroupmembership)
- Team Management API Group memberships: [Add group membership](https://fivetran.com/docs/rest-api/teams#addgroupmembership)
- Team Management API Group memberships: [Update group membership](https://fivetran.com/docs/rest-api/teams#updategroupmembership)
- Team Management API Group memberships: [Delete group membership](https://fivetran.com/docs/rest-api/teams#deletegroupmembership)

## [0.7.10](https://github.com/fivetran/go-fivetran/compare/v0.7.9...v0.7.10)

## Fixed

- Fixed export NewWebhookTest method
- Fixed markup in the README file

## [0.7.9](https://github.com/fivetran/go-fivetran/compare/v0.7.8...v0.7.9)

## Added
- Support for dbt Project status in responses.

## [0.7.8](https://github.com/fivetran/go-fivetran/compare/v0.7.7...v0.7.8)

## Fixed
- Dbt Project setters renamed for consistency ProjectID -> DbtProjectID for all endpoints
- Fixed path for delete dbt project 

## [0.7.7](https://github.com/fivetran/go-fivetran/compare/v0.7.6...v0.7.7)

## Added
Supported the following Fivetran API endpoints:
- [Retrieve dbt model details](https://fivetran.com/docs/rest-api/dbt-transformation-management#retrievedbtprojectmodeldetails)
- [Retrieve dbt models list](https://fivetran.com/docs/rest-api/dbt-transformation-management#retrievedbtprojectmodels)
- [Create dbt project](https://fivetran.com/docs/rest-api/dbt-transformation-management#createdbtproject)
- [Retrieve dbt projects list](https://fivetran.com/docs/rest-api/dbt-transformation-management#retrievedbtprojects)
- [Retrieve dbt project details](https://fivetran.com/docs/rest-api/dbt-transformation-management#retrievedbtprojectdetails)
- [Update dbt project](https://fivetran.com/docs/rest-api/dbt-transformation-management#modifydbtproject)
- [Delete dbt project](https://fivetran.com/docs/rest-api/dbt-transformation-management#deletedbtproject)
- [Retrieve schema metadata](https://fivetran.com/docs/rest-api/metadata#retrieveschemametadata)
- [Retrieve table metadata](https://fivetran.com/docs/rest-api/metadata#retrievetablemetadata)
- [Retrieve column metadata](https://fivetran.com/docs/rest-api/metadata#retrievecolumnmetadata)
- [Create account webhook](https://fivetran.com/docs/rest-api/webhooks#createaccountwebhook)
- [Create group webhook](https://fivetran.com/docs/rest-api/webhooks#creategroupwebhook)
- [Retrieve webhook details](https://fivetran.com/docs/rest-api/webhooks#retrievewebhookdetails)
- [Update webhook](https://fivetran.com/docs/rest-api/webhooks#updatewebhook)
- [Delete webhook](https://fivetran.com/docs/rest-api/webhooks#deletewebhook)
- [Retrieve the list of webhooks](https://fivetran.com/docs/rest-api/webhooks#retrievethelistofwebhooks)
- [Test webhook](https://fivetran.com/docs/rest-api/webhooks#testwebhook)
- [List all roles](https://fivetran.com/docs/rest-api/roles#listallroles)

## [0.7.6](https://github.com/fivetran/go-fivetran/compare/v0.7.5...v0.7.6)

## Fixes 
- DBT Transformations: `paused` field update issue.

## [0.7.5](https://github.com/fivetran/go-fivetran/compare/v0.7.4...v0.7.5)

## Fixed
- DBT Transformations: `paused` field supported.

## Added
Supported the following Fivetran API endpoints:
- [Create a Log Service](https://fivetran.com/docs/rest-api/log-service-management#createalogservice)
- [Retrieve Log Service Details](https://fivetran.com/docs/rest-api/log-service-management#retrievelogservicedetails)
- [Update a Log Service](https://fivetran.com/docs/rest-api/log-service-management#updatealogservice)
- [Delete a Log Service](https://fivetran.com/docs/rest-api/log-service-management#deletealogservice)
- [Run Log Service Setup Tests](https://fivetran.com/docs/rest-api/log-service-management#runlogservicesetuptests)

## [0.7.4](https://github.com/fivetran/go-fivetran/compare/v0.7.3...v0.7.4)

## Added
- Automatic rate-limiting errors handling
- DBT Transformations API support: create, update, delete, get details

## [0.7.3](https://github.com/fivetran/go-fivetran/compare/v0.7.2...v0.7.3)

## Added
- `DestinationConfigResponse.FivetranRoleArn` missing field added (S3 Data Lake)
- `DestinationConfigResponse.PrefixPath` missing field added (S3 Data Lake)
- `DestinationConfigResponse.Region` missing field added (S3 Data Lake)

## [0.7.2](https://github.com/fivetran/go-fivetran/compare/v0.7.1...v0.7.2)

Fix user/picture set to null issue (#55)
* delete methods for picture and phone
* tests
* refactoring of the picture and phone JSON marshalling + full test
* refactor - move nullableString to common file

## [0.7.1](https://github.com/fivetran/go-fivetran/compare/v0.7.0...v0.7.1) - 2022-12-14

## Fixed
- Connector response should be deserialized even if response code doesn't match expected to provide exact error that API returned.

## [0.7.0](https://github.com/fivetran/go-fivetran/compare/v0.6.10...v0.7.0) - 2022-12-14

## Added
- `ConnectorConfig.ShareUrl` missing field added
- `ConnectorConfig.IsKeypair` missing field added
- `ConnectorConfig.SecretsList` missing field added
- New approach that allows to pass connector configuration as raw map[string]interface{} 
    - `Connector<Operation>Service.ConfigCustom(config map[string]interface{})` method
    - `Connector<Operation>Service.AuthCustom(auth map[string]interface{})` method
    - `ConnectorCustom<Operation>Response` types 
    - `NewConnector<Operation>Service.DoCustom()` methods

## [0.6.10](https://github.com/fivetran/go-fivetran/compare/v0.6.9...v0.6.10) - 2022-11-24

## Fixed
- `ConnectorConfigResponse.UseAPIKeys` wrong type `string` -> `bool`
- `ConnectorConfigResponse.IsSecure` wrong type `string` -> `bool`
- `ConnectorConfigResponse.SkipBefore` wrong type `int` -> `*int`
- `ConnectorConfigResponse.SkipAfter` wrong type `int` -> `*int`

## Added
- `DestinationConfigResponse.Catalog` missing field added (Databricks)

## [0.6.9](https://github.com/fivetran/go-fivetran/compare/v0.6.8...v0.6.9) - 2022-10-04

## Fixed
- `DestinationConfigResponse.IsPrivateKeyEncrypted` wrong type

## [0.6.8](https://github.com/fivetran/go-fivetran/compare/v0.6.7...v0.6.8) - 2022-09-13

## Added
- `DestinationConfigResponse.Role` missing field added (Snowflake)
- `DestinationConfigResponse.IsPrivateKeyEncrypted` missing field added (Snowflake)
- `DestinationConfigResponse.Passphrase` missing field added (Snowflake)

## [0.6.7](https://github.com/fivetran/go-fivetran/compare/v0.6.6...v0.6.7) - 2022-08-29

## Added
- `ConnectorSchemaConfigTable.SyncMode` field that allows to switch table sync mode

## [0.6.6](https://github.com/fivetran/go-fivetran/compare/v0.6.5...v0.6.6) - 2022-08-15

## Fixed
- `DestinationConfigResponse.Location` missing field added (field is used by BQ destination as `data_set_location` field)

## [0.6.5](https://github.com/fivetran/go-fivetran/compare/v0.6.4...v0.6.5) - 2022-08-15

## Fixed
- `DestinationConfigResponse.PublicKey` missing field added (field is readonly and represented only in response)
- `DestinationConfigResponse.PrivateKey` missing field added

## [0.6.4](https://github.com/fivetran/go-fivetran/compare/v0.6.3...v0.6.4) - 2022-07-27

## Added
Mock HttpClient class with a unit test example

## Fixed
- `ConnectorSchemaDetailsResponse.Data.Schemas` type changed: 
    - Old `map[string]ConnectorSchemaConfigSchemaResponse`
    - New `map[string]*ConnectorSchemaConfigSchemaResponse`

## [0.6.3](https://github.com/fivetran/go-fivetran/compare/v0.6.2...v0.6.3) - 2022-07-20

## Fixed
- `ConnectorSchemaConfigTableResponse.EnabledPatchSettings` missing field added
- `ConnectorSchemaConfigTableResponse.NameInDestination` missing field added
- `ConnectorSchemaConfigSchemaResponse.NameInDestination` missing field added

## [0.6.2](https://github.com/fivetran/go-fivetran/compare/v0.6.1...v0.6.2) - 2022-07-20

## Fixed
- `ConnectorConfig.TokenKey` missing field added
- `ConnectorConfig.TokenSecret` missing field added

## [0.6.1](https://github.com/fivetran/go-fivetran/compare/v0.6.0...v0.6.1) - 2022-07-15

## Fixed
- `ConnectorSchemaConfigTableResponse` type accesibility

## [0.6.0](https://github.com/fivetran/go-fivetran/compare/v0.5.11...v0.6.0) - 2022-07-08

## Added
Supported the following Fivetran API endpoints:
- [Retrieve a Connector Schema Config](https://fivetran.com/docs/rest-api/connectors#retrieveaconnectorschemaconfig)
- [Reload a Connector Schema Config](https://fivetran.com/docs/rest-api/connectors#reloadaconnectorschemaconfig)
- [Modify a Connector Schema Config](https://fivetran.com/docs/rest-api/connectors#modifyaconnectorschemaconfig)

## [0.5.11](https://github.com/fivetran/go-fivetran/compare/v0.5.10...v0.5.11) - 2022-07-05

## Fixed
- `ConnectorConfig.PAT` missing field added (Personal Access Token for github connector)

## [0.5.10](https://github.com/fivetran/go-fivetran/compare/v0.5.9...v0.5.10) - 2022-06-16

## Fixed
- `ConnectorConfig.EuRegion` missing field added

## [0.5.9](https://github.com/fivetran/go-fivetran/compare/v0.5.8...v0.5.9) - 2022-06-09

## Fixed
- `ConnectorConfig.PublicationName` missing field added

## [0.5.8](https://github.com/fivetran/go-fivetran/compare/v0.5.7...v0.5.8) - 2022-05-24

## Fixed 
- `DestinationConfigResponse.CreateExternalTables` field type updated

## [0.5.7](https://github.com/fivetran/go-fivetran/compare/v0.5.6...v0.5.7) - 2022-05-13

## Fixed
- `ConnectorConfig.SkipBefore` field transformed to type `int`
- `ConnectorConfig.SkipAfter`  field transformed to type `int`

## [0.5.6](https://github.com/fivetran/go-fivetran/compare/v0.5.5...v0.5.6) - 2022-04-26

## Fixed
- `ConnectorConfig.APIKeys` field transformed to type `[]string`
- `ConnectorConfig.AccountIds` field transfromed to type `[]string`

## [0.5.5](https://github.com/fivetran/go-fivetran/compare/v0.5.4...v0.5.5) - 2022-04-20

## Fixed
- Added `folder_id` missed field to connector config.

## [0.5.4](https://github.com/fivetran/go-fivetran/compare/v0.5.3...v0.5.4) - 2022-02-25

## Fixed
- Added `base_url` missed field to connector config.
- Added `entity_id` missed field to connector config.
- Added `soap_uri` missed field to connector config.
- Added `user_id` missed field to connector config.
- Added `encryption_key` missed field to connector config.

## [0.5.3](https://github.com/fivetran/go-fivetran/compare/v0.5.2...v0.5.3) - 2022-02-21

## Fixed
- Added `api_type` missed field to connector config.

## [0.5.2](https://github.com/fivetran/go-fivetran/compare/v0.5.1...v0.5.2) - 2022-01-31

## Fixed
- Added `is_multi_entity_feature_enabled` missed field to connector config.
- Added `always_encrypted` missed field to connector config.

## [0.5.1](https://github.com/fivetran/go-fivetran/compare/v0.5.0...v0.5.1) - 2022-01-31

## Fixed
- Used `connection_type` key in destination config responses with v2 accept header for consistency.
- Added `connection_type` missed field to connector config.

## [0.5.0](https://github.com/fivetran/go-fivetran/compare/v0.4.0...v0.5.0) - 2022-01-24

## Added
The following fields were added to user resource responses
- UserDetailsResponse.Data.Role - RoleName for user role in account
- UserInviteResponse.Data.Role - RoleName for user role in account
- UserModifyResponse.Data.Role - RoleName for user role in account

## [0.4.0](https://github.com/fivetran/go-fivetran/compare/v0.3.1...v0.4.0) - 2022-01-18

## Added
- E2E tests. 
To be sure that SDK is stable we have added e2e tests which are triggered on each pull request to the main branch. Each e2e test has `E2E` suffix and located in a corresponding `_test.go` file.
- GitHub actions workflow to run tests on a testing account.

## Fixed
- `ConnectorConfigRequest.IsNewPackage` missing field added
- `ConnectorConfigRequest.AdobeAnalyticsConfigurations` missing field added

## [0.3.1](https://github.com/fivetran/go-fivetran/compare/v0.3.0...v0.3.1) - 2021-12-08

## Fixed
- `DestinationConfigRequest.ClusterId` missing field added.
- `DestinationConfigRequest.ClusterRegion` missing field added.

## [0.3.0](https://github.com/fivetran/go-fivetran/compare/v0.2.2...v0.3.0) - 2021-11-10

### Added
- `CustomUserAgent` method for overriding User-Agent header in http-responses (for applications that uses SDK)

## [0.2.2](https://github.com/fivetran/go-fivetran/compare/v0.2.1...v0.2.2) - 2021-09-22

## Fixed
- `DestinationConfigRequest.SecretKey` missing field added.

## [0.2.1](https://github.com/fivetran/go-fivetran/compare/v0.2.0...v0.2.1) - 2021-07-27

## Fixed
- `ConnectorConfigResponse.Port` type is now *int as the response type has been fixed in the REST API v2.

## [0.2.0](https://github.com/fivetran/go-fivetran/compare/v0.1.0...v0.2.0) - 2021-07-16

### Added
- `UsersListResponse.Role`
- `GroupListUsersResponse.Role`
- `ConnectorConfig.AuthType`
- `ConnectorCreateService.SyncFrequency`
- `ConnectorCreateService.DailySyncTime`
- `ConnectorCreateService.PauseAfterTrial`
- `ConnectorCreateResponse.Data.Paused`
- `ConnectorCreateResponse.Data.DailySyncTime`
- `ConnectorCreateResponse.Data.PauseAfterTrial`
- `ConnectorDetailsResponse.Data.Paused`
- `ConnectorDetailsResponse.Data.PauseAfterTrial`
- `ConnectorDetailsResponse.Data.DailySyncTime`
- `ConnectorModifyService.PauseAfterTrial` 

### Changed
- `ConnectorCreateService`, `ConnectorDetailsService`, `ConnectorModifyService`, and `ConnectorSetupTestsService` are now using REST API v2.
- All `int` and `bool` fields of all response types are now `*int` and `*bool`. 

### Removed
- Removed the unnecessary `ConnectorsSourceMetadataResponse.LinkToErd` JSON annotation `omitempty`.

### Fixed
- `DestinationConfigResponse` field `ConnectionType` has changed to `ConnectionMethod` to adequate to the REST API response.

## [0.1.0](https://github.com/fivetran/go-fivetran/releases/tag/v0.1.0) - 2021-07-05

Initial release. 

### Added

- User Management API: List all Users, Retrieve user details, Invite a user, Modify a user, Delete a user.
- Group Management API: Create a group, List all groups, Retrieve group details, Modify a group, List all connectors within a group, List all users within a group, Add a user to a group, Remove a user from a group, Delete a group.
- Certificate Management API: Approve a connector certificate, Approve a connector fingerprint, Approve a destination certificate, Approve a destination fingerprint.
- Destination Management API: Create a destination, Retrieve destination details, Modify a destination, Run destination setup tests, Delete a destination, Destination Config.
- Connector Management API: Retrieve source metadata, Create a connector, Retrieve connector details, Modify a connector, Sync connector data, Re-sync connector table data, Run connector setup tests, Delete a connector, Connector Config, Connector Auth.
