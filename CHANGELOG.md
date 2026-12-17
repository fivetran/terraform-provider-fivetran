# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.58...HEAD)

### Added
- New resource `fivetran_external_secrets_manager` for External Secrets Managers (Private Preview): AWS Secrets Manager, Azure Key Vault and HashiCorp Vault. Only `config` is updated in place; changing `type`, `name` or `is_hybrid_deployment` replaces the resource. Removing a field from `config` removes it from the External Secrets Manager. `config.external_id` holds the external ID for the IAM role trust policy of an AWS instance, which is the Fivetran account ID. Deleting an External Secrets Manager that is still in use fails with an error that lists the connections and destinations using it. Supports import.
- New data sources `fivetran_external_secrets_manager` and `fivetran_external_secrets_managers`.
- New data source `fivetran_account`: the account ID, account name and user ID of the provider's API key.
- `fivetran_connection_v2` and `fivetran_destination_v2`: new attributes `external_secrets_manager_id` and `external_secrets_keys_config` to read secret fields from an External Secrets Manager (Private Preview). `external_secrets_keys_config` maps field names to secret keys; a mapped field can't also be set in `config`, `auth` or their `_secrets` attributes, and the API leaves it out of `config`. Both attributes are updated in place: setting them turns external secrets on, changing `external_secrets_manager_id` moves the connection or destination to another External Secrets Manager, removing a field from the map clears it, and removing both turns external secrets off, which requires every previously mapped field in `config` or its `_secrets` attribute in the same apply. Existing configurations that don't set them show no plan diff. Supports import. New guide: reading connection secrets from AWS Secrets Manager.
- `fivetran_transformation`: new `transformation_config` attribute `schema_name` for QUICKSTART transformations. It sets the base schema name for the models: staging and intermediate models are written to `<schema_name>_staging`, and output models to `<schema_name>_reports`. If it isn't set, Fivetran uses a default name, which is stored in state without a plan diff. Changing it updates the transformation in place and triggers a full refresh of all models. Removing it from the configuration keeps the current name; it doesn't reset it to the default. Setting it on a DBT_CORE transformation is an error. The `fivetran_transformation` and `fivetran_transformations` data sources return it.
- New connection services supported in `fivetran_connector`: `amazon_appstore_reporting`, `cursor`, `fireworks_ai`, `five9`, `google_cloud_billing`, `odoo_synconics`, `openai_ads_reports`, `sierra`, `threads`.
- `fivetran_connector`: new `config` fields from the latest OpenAPI schema:
  - `account_status`: `fireworks_ai`
  - `api_domain`: `maxio_saasoptics`
  - `api_rate_limit_tier`: `tiktok_organic_app`
  - `application_path`: `guidewire_cloud_data_access`
  - `archive_azure_credential`: `guidewire_cloud_data_access`
  - `archive_gcs_credential`: `guidewire_cloud_data_access`
  - `archive_s3_credential`: `guidewire_cloud_data_access`
  - `archive_storage_option`: `guidewire_cloud_data_access`
  - `azure_credential`: `email`
  - `blr_windows_auth_server_certificate`: `sql_server_hva`, `sql_server_sap_ecc_hva`
  - `blr_windows_auth_server_grpc_port`: `sql_server_hva`, `sql_server_sap_ecc_hva`
  - `business_category_tiktok_organic_app`: `tiktok_organic_app`
  - `client_certificate_private_key_passphrase`: `share_point`
  - `cloud_storage_option`: `email`
  - `company_api_token`: `pennylane`
  - `component_qualifiers`: `sonarqube`
  - `crawl_id`: `sierra`
  - `cursor_rollback_hours`: `netsuite_suiteanalytics`
  - `custom_app_client_id`: `amazon_selling_partner`
  - `custom_reports.reporting_timezone`: `pinterest_ads`
  - `custom_reports.rolling_window`: `snapchat_ads`
  - `custom_reports.targeting_type`: `pinterest_ads`
  - `database_endpoint`: `aurora`, `magento_mysql_rds`, `maria_rds`, `mysql_rds`, `postgres`
  - `default_branch_only`: `github`
  - `enable_active_data_guard`: `sap_oracle`
  - `enable_archive_bucket`: `guidewire_cloud_data_access`
  - `enable_log_destination`: `sap_oracle`
  - `event_hub_name`: `azure_event_hub`
  - `files.file_source`: `email`
  - `files.link_pattern`: `email`
  - `gcs_credential`: `email`
  - `grant_type`: `salesforce`, `salesforce_sandbox`
  - `include_inactive_records_in_formula_models`: `salesforce`, `salesforce_sandbox`
  - `integration_user`: `salesforce`, `salesforce_sandbox`
  - `invoice_weekly_resync`: `stripe`, `stripe_test`
  - `is_graphql_enabled`: `shopify`
  - `jwt_private_key`: `salesforce`, `salesforce_sandbox`
  - `local_wallet_machine_id`: `oracle`, `oracle_ebs`, `oracle_rac`, `sap_oracle`
  - `log_destination`: `sap_oracle`
  - `my_domain_url`: `pardot`, `pardot_sandbox`
  - `oauth2_client_id`: `databricks_db`
  - `oauth2_secret`: `databricks_db`
  - `oracle2_update_method`: `sap_oracle`
  - `partial_resync_lookback_unit`: `oracle_fusion_cloud_apps_crm`, `oracle_fusion_cloud_apps_fscm`, `oracle_fusion_cloud_apps_hcm`
  - `partial_resync_lookback_value`: `oracle_fusion_cloud_apps_crm`, `oracle_fusion_cloud_apps_fscm`, `oracle_fusion_cloud_apps_hcm`
  - `perform_partial_resync`: `oracle_fusion_cloud_apps_crm`, `oracle_fusion_cloud_apps_fscm`, `oracle_fusion_cloud_apps_hcm`
  - `platform`: `tiktok_shop_partner_center`
  - `primary_always_encrypted`: `sap_oracle`
  - `primary_database`: `sap_oracle`
  - `primary_db_host`: `sap_oracle`
  - `primary_db_port`: `sap_oracle`
  - `private_app_access_token`: `hubspot`
  - `proxy_host_config_key`: `connector_sdk`
  - `redo_log_source`: `oracle`, `oracle_ebs`, `oracle_rac`, `oracle_rds`
  - `reporting_api_host`: `culture_amp`
  - `reporting_api_token`: `culture_amp`
  - `reporting_api_username`: `culture_amp`
  - `reports.aggregation_level`: `openai_ads_reports`
  - `reports.time_granularity`: `openai_ads_reports`
  - `resync_on_timeframe_change`: `adobe_analytics`, `facebook_ads`, `reddit_ads`
  - `rollback_strategy`: `servicenow`
  - `rollback_window_unit`: `servicenow`
  - `s3_credential`: `email`
  - `sap_connection_mode`: `sap_oracle`
  - `schema_registry_auth_method`: `confluent_cloud`
  - `secrets_list_connector_sdk`: `connector_sdk`
  - `specific_profiles`: `amazon_attribution`
  - `ssh_algorithm`: 50 services, including `adobe_analytics_data_feed`, `apache_kafka`, `aurora`, `aurora_postgres`
  - `ssh_private_key`: `sftp`
  - `ssh_private_key_passphrase`: `sftp`
  - `sync_inconsistent_rows`: 12 services, including `azure_blob_storage`, `box`, `dropbox`, `email`
  - `threads_user_id`: `threads`
  - `trailing_sync_enabled`: `marketo`
  - `url`: `navan`
- `fivetran_connector`: new `auth` fields from the latest OpenAPI schema:
  - `client_certificate`: `azure_blob_storage`, `azure_event_hub`
  - `client_certificate_private_key`: `azure_blob_storage`, `azure_event_hub`
  - `client_certificate_private_key_passphrase`: `azure_blob_storage`, `azure_event_hub`
  - `custom_app_client_secret`: `amazon_selling_partner`
  - `custom_app_refresh_token`: `amazon_selling_partner`
  - `schema_registry_oauth_client_id`: `confluent_cloud`
  - `schema_registry_oauth_client_secret`: `confluent_cloud`
  - `schema_registry_oauth_identity_pool_id`: `confluent_cloud`
  - `schema_registry_oauth_logical_cluster_id`: `confluent_cloud`
  - `schema_registry_oauth_scope`: `confluent_cloud`
  - `schema_registry_oauth_token_endpoint_url`: `confluent_cloud`
- `fivetran_destination`: new `config` fields from the latest OpenAPI schema:
  - `bucket_owner`: `databricks_via_managed_data_lake`, `managed_data_lake`
  - `file_bucket`: `big_query`, `big_query_dts`, `managed_big_query`
  - `file_folder`: `big_query`, `big_query_dts`, `managed_big_query`
  - `mdls_group_id`: `snowflake`
  - `ssh_algorithm`: 20 services, including `aurora_postgres_warehouse`, `aurora_warehouse`, `azure_postgres_warehouse`, `azure_sql_data_warehouse`
  - `table_type`: `snowflake`
  - `vacuum_day`: `databricks`

## [v1.9.58](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.57...v1.9.58) - 2026-12-02

### Changed
- `fivetran_connection_v2`: `schedule` can no longer be set together with the top-level `sync_frequency` or `daily_sync_time`. Now that `schedule` is sent to the API, both would set the schedule in the same update. Set the schedule in `schedule` only.
- `fivetran_connection_v2`: `schedule.schedule_type` is now required when `schedule` is set, and is validated against the schedule types the API supports: `INTERVAL`, `TIME_OF_DAY`, `CRON` and `MANUAL`. The attribute description listed `DAILY`, `WEEKLY` and `MONTHLY`, which the API doesn't support.
- `fivetran_connection_v2`: `schedule.time_of_day` must be a whole hour from `00:00` to `23:00`, as the API requires, and `schedule.days_of_week` must list at least one valid day. An empty set can't be sent; to sync every day, list all seven days.

### Fixed
- `fivetran_connection_v2`: after `terraform import`, an immutable `config` or `auth` field that the API doesn't return no longer plans a replacement of the connection. The main case is `schema_prefix`, which the API returns as the connection's top-level schema instead of in `config`. A configured `schema_prefix` is compared with the imported schema; for single-table connectors, whose schema is `schema.table`, `schema` is compared with the part before the dot and `table` or `table_group_name` with the part after it. A different value still plans a replacement. Any other immutable field missing from the imported state, including one inside an object or list such as an `auth` field (the API never returns `auth`), shows a warning, because Terraform can't check its value. Top-level immutable fields are never sent to the API; a nested one is sent with its parent object. The first apply after import stores the configured values in state, and later plans compare them as usual.
- `fivetran_connection_v2`, `fivetran_destination_v2`, `fivetran_external_logging_v2` and `fivetran_account_external_logging_v2`: after `terraform import`, `config` fields the API returns but the configuration leaves out, such as defaults Fivetran added, no longer show as removed in the plan. They stay in state and aren't sent to the API, so an import whose configuration matches the imported values plans no changes. If the same plan changes other `config` fields or moves a field to `config_secrets`, the plan still shows them as removed and warns, and the apply stops tracking them without clearing them, as before.
- `fivetran_connector`: for the `sql_server_hva` service, `config.host` can now be set together with `private_link_id`. For this service Fivetran derives `agent_host` from the private link, so `host` (the database address) must be sent in the request.
- `fivetran_connection_v2`, `fivetran_destination_v2`, `fivetran_external_logging_v2` and `fivetran_account_external_logging_v2`: a string in `config` or `auth` for a field that metadata declares as integer, number or boolean, such as `port = "5432"`, is now accepted when it parses as that type. It is sent to the API as that type, compares equal to the same value in state (so an unchanged immutable field no longer plans a replacement), and stays a string in state, so the next plan is empty. Strings that don't parse are still rejected. This also covers a conditional whose branches have different keys, which Terraform turns into a map of strings.
- `fivetran_connection_v2` and `fivetran_destination_v2`: a `config` that is a map, for example from `tomap()` or such a conditional, no longer fails on apply with `Provider produced inconsistent result after apply: wrong final value type`.
- `fivetran_connection_v2`: the `schedule` object is now sent to the API. Before, it was only read back, so a configured `schedule` never changed the connection and the apply failed with `Provider produced inconsistent result after apply` whenever it differed from the connection's schedule. A changed `schedule` is sent in the update, and on a new connection it is sent in an update right after the create, because the create request can't carry it ([#694](https://github.com/fivetran/terraform-provider-fivetran/issues/694)).
- `fivetran_connection_v2`: `schedule.time_of_day` keeps the configured value in state when Fivetran returns its actual sync start time, which adds an offset of up to 60 minutes within the requested hour (for example `02:36:30` for `02:00`). A time in another hour is still shown as drift ([#694](https://github.com/fivetran/terraform-provider-fivetran/issues/694)).
- `fivetran_connection_v2`: `terraform import` now stores the connection's `schedule`, so a configuration with the same schedule plans no change. A configured `time_of_day` such as `02:00` matches an imported start time in the same hour, such as `02:36:30`.
- `fivetran_connection_v2`: on the first apply after `terraform import`, setting `run_setup_tests`, `trust_certificates` or `trust_fingerprints` no longer runs setup tests when nothing else changes. Import stores them as `false`, because the API doesn't return them, so the apply only records the configured values. Later changes run setup tests as before.
- `fivetran_connection_v2`: an update no longer shows `name`, `connected_by`, `created_at` and `service_version` as `(known after apply)`. No update changes them, so the plan keeps their current values.
- `fivetran_connection_v2`: a `config` or `auth` value that metadata doesn't list as allowed, such as a legacy `update_method = "TELEPORT"` on a live connection, no longer fails every plan when it is unchanged from state. The plan shows a warning instead. Allowed values are now checked at plan time instead of during validation, so they also respect `ignore_changes`. A new or changed value that isn't allowed is still an error, and so is any such value on a new connection or in `config_secrets` and `auth_secrets`.

## [v1.9.57](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.56...v1.9.57) - 2026-11-25

### Added
- `fivetran_connection_v2`: new write-only `auth_secrets` attribute ([public preview](https://fivetran.com/docs/core-concepts#releasephases)) for secret `auth` fields, such as client secrets and refresh tokens. It works like `config_secrets`: it accepts ephemeral values and is never stored in the plan or state. Its fields are merged with `auth` when sent to the API, and a field can't be set in both. Change the new `auth_secrets_version` attribute to send updated values. Requires Terraform 1.11 or later.
- `fivetran_transformation_project`: new `project_config` attribute `should_run_dbt_deps` that sets whether `dbt deps` installs the dbt packages before each transformation run. It defaults to `true`, and the `fivetran_transformation_project` data source returns it.
- `fivetran_transformation_project`: new `project_config` attribute `use_latest_patch_version` ([private preview](https://fivetran.com/docs/core-concepts#releasephases)) that sets whether the project runs on the latest patch version of its dbt minor version. It defaults to `true`, setting it to `false` requires a full `dbt_version`, and the `fivetran_transformation_project` data source returns it.
- New resource `fivetran_external_logging_v2` (public preview): manages an external logging service through `/v1/external-logging`: the log service of a destination when `group_id` is set, or the account-level log service when it isn't. Setting or removing `group_id` replaces the log service. `config` is a dynamic object: when the log service metadata API (`/metadata/log-service-types/{service}`) describes the service, `config` is validated at plan time (unknown, required and readonly fields, types, enum values); changing an immutable field plans a replacement. Otherwise the API validates it. `config` is not sensitive, so plans show which fields change; secret fields can be set in the write-only `config_secrets` attribute (sent on create and when `config_secrets_version` changes) to keep them out of state and plan output. Import it by the destination ID, or by the account ID (or `account`) for the account-level log service; imported config fields left out of the configuration stop being tracked without being cleared. To switch from `fivetran_external_logging` without recreating the log service, see the [migration guide](https://registry.terraform.io/providers/fivetran/fivetran/latest/docs/guides/external_logging_v2_migration).

### Deprecated
- `fivetran_account_external_logging_v2` is deprecated. Use `fivetran_external_logging_v2` without `group_id` instead. To migrate without recreating the log service, use a `moved` block (Terraform 1.8 or later) or re-import it, as described in the [migration guide](https://registry.terraform.io/providers/fivetran/fivetran/latest/docs/guides/account_external_logging_v2_migration).

### Changed
- Updated `github.com/fivetran/go-fivetran` to `v1.3.19` (`should_run_dbt_deps` in the transformation project config, for `fivetran_transformation_project`).
- Updated `github.com/fivetran/go-fivetran` to `v1.3.20` (`use_latest_patch_version` in the transformation project config, for `fivetran_transformation_project`).
- Updated `github.com/fivetran/go-fivetran` to `v1.3.21` (log service types metadata, User-Agent suffix variants and setup test results for the external logging services, `run_setup_tests` sent on log service updates, and the account-level log services, for `fivetran_external_logging_v2`). `fivetran_account_external_logging_v2` now uses these SDK services too, instead of calling the account-level and metadata endpoints directly.

## [v1.9.56](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.55...v1.9.56) - 2026-11-17

### Added
- `fivetran_connection_v2`: new write-only `config_secrets` attribute ([public preview](https://fivetran.com/docs/core-concepts#releasephases)) for secret `config` fields, such as passwords. It accepts ephemeral values and is never stored in the plan or state ([#507](https://github.com/fivetran/terraform-provider-fivetran/issues/507)). Its fields are merged with `config` when sent to the API, and a field can't be set in both. Change the new `config_secrets_version` attribute to send updated values. Requires Terraform 1.11 or later.

### Fixed
- `fivetran_destination_v2`, `fivetran_connection_v2` and `fivetran_account_external_logging_v2`: after `terraform import`, applying a configuration that doesn't declare every imported `config` field no longer clears those fields on the Fivetran side. Import stores every field the API returns, including defaults Fivetran added, and the first update used to send `null` for every nullable field that was missing from the configuration. For some destinations, for example Redshift with `auth_type` and `s3_bucket_auth_type`, that request failed with status 500 and left the destination unreadable. Terraform now stops tracking such fields without changing them, and the plan shows a warning that lists them. To clear an imported field, set it to `null` in `config`. After the first successful update, removing a field from `config` clears it as before.
- `fivetran_connection_v2`: an imported connection is no longer replaced when you configure the real value of an immutable secret field. Import stores such fields as the API's masked value (`******`), which never matched the configured value. Terraform now plans an in-place update and warns that it can't verify the imported value.
- `fivetran_connector_schema_config`: the "Schema might be misconfigured" warning for upstream columns that don't match the `schema_change_handling` policy default is no longer emitted for tables that are disabled. A disabled table syncs nothing, so its column states are irrelevant; previously every column that had been explicitly blocked (for example while the connector ran `BLOCK_ALL`) on a deliberately disabled table produced a warning on every plan.
- `fivetran_connector`: upgrading from provider versions 0.7.x to 1.4.x to the current release no longer fails. State written by 0.7.x to 1.1.5 made `terraform plan` crash the provider with `panic: AttributeName("config"): can't use tftypes.Set[...]`. State written by 1.1.5 to 1.4.x failed with `Unable to Unmarshal Prior State` when it held `config` or `auth` fields that the provider no longer has. Such fields are now dropped from the upgraded state. The upgrade also no longer plans an update for every unset `config` and `auth` field of state written by 1.1.5 or earlier, which stored them as empty strings. State written by 1.1.6 and later now keeps `networking_method`, `proxy_agent_id`, `private_link_id`, `data_delay_sensitivity`, `data_delay_threshold`, `run_setup_tests`, `trust_certificates` and `trust_fingerprints` through the upgrade.
- `fivetran_destination`: upgrading state written by provider versions up to 1.1.5 no longer plans an update for every unset `config` field, which those versions stored as empty strings. State written by 1.1.6 and later now keeps `run_setup_tests`, `trust_certificates` and `trust_fingerprints` through the upgrade instead of resetting them to null.
- `fivetran_connector`: fixed `Provider produced inconsistent result after apply` when a field that the service expects in `auth` is set in `config`, for example `authentication_method` for `google_play` ([#673](https://github.com/fivetran/terraform-provider-fivetran/issues/673)). The Fivetran API keeps such fields in the connection's auth section and never returns them, so the value was dropped from state after apply. These fields are now handled like sensitive fields: the configured value is kept in state, so changes made outside of Terraform aren't detected and `terraform import` doesn't populate them. The plan shows a warning that tells you to move the field to the `auth` block.

### Changed
- `fivetran_connection_v2` and `fivetran_connection_v2_pause_state` are now in [beta](https://fivetran.com/docs/core-concepts#releasephases). The `config_secrets` and `config_secrets_version` attributes of `fivetran_connection_v2` are in [public preview](https://fivetran.com/docs/core-concepts#releasephases).
- `fivetran_destination_v2` and `fivetran_account_external_logging_v2` are now in [public preview](https://fivetran.com/docs/core-concepts#releasephases).
- The provider version in the `User-Agent` header of API requests now comes from the release tag. It used to be a hand-maintained constant, which reported `1.9.54` in v1.9.55.
- Updated `github.com/fivetran/go-fivetran` to `v1.3.16` (Connector SDK package ID in connection details for `connector_sdk_package_id` in `fivetran_connection_v2`).

### Removed
- `fivetran_connection_v2`: removed the read-only attribute `connector_sdk_package_id`, which was added in v1.9.55. Remove any references to it from your configuration, or `terraform plan` fails with `Unsupported attribute`. Existing state isn't affected: the stored value is dropped on the next refresh.

## [v1.9.55](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.54...v1.9.55) - 2026-11-03

### Added
- `fivetran_connection_v2`: new read-only attribute `connector_sdk_package_id` with the ID of the package deployed to a Connector SDK connection. It is not set for other connection types or when no package is deployed.
- New resource `fivetran_destination_v2` (alpha): `config` is a dynamic, service-specific object whose fields, types, enum values, and readonly/immutable rules come from destination metadata at plan time. Unknown fields, wrong types, invalid enum values, and readonly fields fail the plan; changing an immutable field plans a replacement. Field names match the Fivetran REST API. Secret fields can be set in the write-only `config_secrets` attribute (Terraform 1.11+), which accepts ephemeral values and is never stored in state; increment `config_secrets_version` to send rotated secrets.
- `fivetran_account_external_logging_v2`: new resource (alpha) that manages the account-level external logging service through `/v1/external-logging/account`. `config` is a dynamic object: when the log service metadata API (`/metadata/log-service-types/{service}`) describes the service, `config` is validated at plan time (unknown and required fields, types, immutable fields). Otherwise the API validates it.

### Fixed
- `fivetran_connection_v2`, `fivetran_account_external_logging_v2`: fixed a perpetual plan diff for dynamic `config` fields that the API returns as a string although the metadata declares them as `integer`, `number` or `boolean` (for example a `port` returned as `"443"`). State took the string from the API read-back while the configuration held the number, so every plan after an apply showed a change like `~ port = "443" -> 443` and an in-place update, and nothing in the configuration could avoid it because plan-time validation rejects a string for an integer field. The read-back value is now stored as the type the metadata declares; a value that doesn't parse as that type is kept as-is, so real drift is still shown.

### Changed
- Updated `github.com/fivetran/go-fivetran` to `v1.3.15` (destination metadata support for `fivetran_destination_v2`).
- The provider is built with Go 1.26.10, which rejects certificate chains containing the eight compromised eMudhra intermediate CA certificates ([CVE-2026-111943](https://www.cve.org/CVERecord?id=CVE-2026-111943)).

### Security
- The provider is built with Go 1.26.10, which no longer trusts certificates issued by the compromised eMudhra certificate authorities.

## [v1.9.54](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.53...v1.9.54)

### Fixed
- `fivetran_team_connector_membership`: fixed `terraform import`. The imported team ID wasn't copied into `team_id`, so reading the imported resource requested an empty team ID and failed.
- `fivetran_private_link`: the `config_map` documentation listed a `private_dns_regions` key that the Fivetran API doesn't support, so it was silently ignored. It's now documented as `private_dns_records`, the key the API accepts for Azure private links (semicolon-separated relative DNS record names). Rename `private_dns_regions` to `private_dns_records` in your configuration.
- `fivetran_private_link` data source: `config_map` now includes every config key the API returns, including `private_dns_records`. Previously it only showed a fixed set of keys.

### Changed
- Updated `github.com/fivetran/go-fivetran` to `v1.3.14` (private link config uses `private_dns_records` instead of `private_dns_regions`).

### Deprecated
- `fivetran_private_link`: the `config_map` key `private_dns_regions` is deprecated. The Fivetran API never supported it, so its value was ignored. Setting it now produces a warning; use `private_dns_records` instead. The data source keeps the key (always null) so existing references keep working.

## [v1.9.53](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.52...v1.9.53)

### Fixed
- `fivetran_connector_schema_config`: fixed "Provider produced inconsistent result after apply" when a table whose upstream schema reports a `parent_table` is added to an existing resource ([#646](https://github.com/fivetran/terraform-provider-fivetran/issues/646)). `parent_table` of a newly added table is now `(known after apply)` in the plan instead of null.
- `fivetran_destination`: fixed "Provider produced inconsistent result after apply" when a create or update succeeds but the API response leaves out a configured `config` field (e.g. `cluster_id` for Redshift with `connection_type = "PrivateLink"`, [#473](https://github.com/fivetran/terraform-provider-fivetran/issues/473)). The configured value is now kept in state, and a warning lists the affected field paths (values are never shown). If a later refresh still doesn't return the field, it's cleared from state and the next plan shows it as a change.
- `fivetran_connection_v2`: fixed perpetual plan diffs for `facebook_ads` `config` lists that the API returns in a different order on every read (`accounts`, `custom_prebuilt_report_table_names`, `conflict_table_names`, and `fields`, `breakdowns`, `action_breakdowns` and `attribution_windows` in `custom_tables`). The fix in v1.9.49 only ignored order when comparing top-level fields, so state still took the API order and lists inside `custom_tables` were compared by position. Now the configured order is kept in state when the API returns the same elements in another order, and reorder-only changes aren't sent to the API. This also fixes "Provider produced inconsistent result after apply" when a create or update response returned these lists reordered, and stops a reordered immutable list from forcing a replacement. Changing only the order in the configuration updates state without calling the API. When elements really are added or removed outside Terraform, the plan shows just those elements.

## [v1.9.52](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.51...v1.9.52)

### Fixed
- `fivetran_destination` and `fivetran_connector` - fixed migration from `v1.2.9` to the `v1.9.52`

## [v1.9.51](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.50...v1.9.51)

### Added
- `fivetran_connector_schema_config`: table-level `row_filter` support in `schemas` and `schemas_json`. Configured filters are sent to the API, read back into state, and changes made outside of Terraform are detected. Tables without `row_filter` keep their existing filter; removing a previously configured `row_filter` deletes it, as does `"row_filter": null` in `schemas_json`.

### Fixed
- `fivetran_connector_schema_config`: `row_filter` in `schemas_json` was silently ignored: it showed in the plan and apply succeeded, but the filter wasn't sent to the API ([#630](https://github.com/fivetran/terraform-provider-fivetran/issues/630)). Invalid `row_filter` definitions in `schemas_json` now fail at plan time.
- `fivetran_destination`: fixed "Provider produced inconsistent result after apply" caused by fields returned from the API that were not declared in the config. `polaris_catalog_configuration` and its nested fields (`client_id`, `client_secret`, `polaris_catalog`, `polaris_server_endpoint`) are now correctly marked as read-only.
- `fivetran_group`: fixed `name` field - removed `ForceNew` flag from it, resource now allows to update the existing group name.
- `fivetran_connection_v2`: fixed "Provider produced inconsistent result after apply" and perpetual plan diffs when the API returns fields inside list items of `config` that aren't set in the configuration (e.g. `sheet_name` / `cell_number` in s3 `files` rows, [#643](https://github.com/fivetran/terraform-provider-fivetran/issues/643)). Upstream-only fields inside list items are now ignored, same as for top-level and nested object fields.

## [v1.9.50](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.49...v1.9.50)

### Added
- `fivetran_connection_v2`, `fivetran_connector`, `fivetran_connection`: added `data_checks` field to enable or disable data validation for a connector. The field is also exposed in the `fivetran_connector` and `fivetran_connection` datasources.
- `fivetran_connector_schema_config`: plan-time warning for `is_primary_key` on file connectors (e.g. `s3`, `gcs`, `sftp`, `google_sheets`). Primary keys can be set before the connector's first sync; if a configured `is_primary_key` differs from the upstream value after the connector has synced, plan shows a warning and apply fails before sending the change, explaining that the connector must be recreated to apply it.

### Fixed
- `fivetran_connector_schema_config`: changes to `is_primary_key` inside `schemas_json` are now detected and applied; previously they were ignored when comparing the configuration with state.
- `fivetran_connector_schema_config`: when the connector changes (for example after it's recreated), the new connector is updated instead of the previous one from state. With `group_id` + `connector_name`, the connector is resolved at plan time, so the plan shows the new `connector_id`.
- `fivetran_connector_schema_config`: adding a column to an existing resource no longer crashes when the API doesn't return `hashed`/`enabled` for it, or fails with "Provider produced inconsistent result after apply" for `is_primary_key`.
- `fivetran_connector_schema_config`: skip the schema reload for connection types that don't support it (connector metadata `supports_schema_reload = false`, e.g. UCM connections), with a fallback on the reload API's not-supported response. When a reload would be needed to reconcile the configuration (a configured schema/table is missing from the current schema, or the connection has no schema settings yet), `plan`/`apply` now fail with the original validation error and a hint to use `validation_level = "NONE"`, instead of failing on the reload call.

## [v1.9.49](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.48...v1.9.49)

### Fixed
- `fivetran_connection_v2` (service `facebook_ads`): fixed perpetual plan diffs caused by set-valued fields (`fields`, `breakdowns`, `action_breakdowns`, `attribution_windows`) being returned in non-deterministic order by the API. These fields are now compared as unordered collections, so reordering by the API no longer triggers spurious plan diffs or unnecessary API calls.
- `fivetran_connector_schema_config`: batch source-column validation requests per schema, reducing one columns API call per table to one call per table batch.
- `fivetran_connector`: fixed "Provider produced inconsistent result after apply" when collection field inside `.config` is absent in TF Config, but was returned from upstream. Ignoring upstream value in this case, same way as it is done for scalar types.

## [v1.9.48](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.47...v1.9.48)

### Changed
- `fivetran_connection_v2_pause_state`: updated documentation to reflect public preview status, consistent with `fivetran_connection_v2`.

## [v1.9.47](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.46...v1.9.47)

### Added
- `fivetran_connection_v2`: support for the `schedule` field to configure connector schedule with detailed scheduling options including `schedule_type`, `interval`, `time_of_day`, `days_of_week`, and `cron` expression support.

### Fixed
- `fivetran_connector` and `fivetran_destination`: added validation to reject `config.host` configured together with `private_link_id`. Fivetran derives `host` from the private link server-side, so an explicit, conflicting `host` value would otherwise only surface later as "Provider produced inconsistent result after apply". Fixes [RD-1275375](https://fivetran.atlassian.net/browse/RD-1275375).

### Fixed
- `fivetran_connector_schema_config`: warn when a table with no locally-declared `column`/`columns` block has upstream columns that don't match the `schema_change_handling` policy default — this drift was previously silently discarded instead of surfaced.

## [v1.9.46](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.45...v1.9.46)

### Added
- `fivetran_destination` (service `databricks`): support for Azure Client Credentials authentication with Hybrid Deployment and Azure Blob Storage staging via `azure_client_id`, `azure_client_secret`, and `azure_tenant_id` fields.
- `fivetran_external_logging` (service `azure_monitor_log`): support for the new Azure Monitor Log Ingestion API via `client_id`, `client_secret`, `tenant_id`, `data_collection_endpoint`, `dcr_immutable_id`, and `dcr_stream_name` fields, enabling continued monitoring after the Microsoft HTTP Data Collector API retirement on 2026-09-14.
- `fivetran_destination` (services `databricks_via_managed_data_lake`, `managed_data_lake`): support for Polaris catalog configuration via `polaris_catalog_configuration` and `should_write_delta` fields.
- `fivetran_destination` (service `snowflake`): support for Google Cloud Storage (GCS) bucket staging in Hybrid Deployment via `gcs_service_account_credentials` field.
- New destination service supported: `postgres_wh` with full configuration support including SSH tunnel, IAM authentication, and private link connectivity.
- `fivetran_connection_v2` documentation: added note directing customers to [Terraform registry documentation](https://registry.terraform.io/providers/fivetran/fivetran/latest/docs/resources/connection_v2) for service-specific `config` and `auth` field requirements.

### Fixed
- `fivetran_connector_schema_config`: honor `timeouts.read` and correctly treat `create`/`update` timeout value `0` as no client-side deadline instead of an immediate timeout.

## [v1.9.45](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.44...v1.9.45)

### Added
- `fivetran_connector_schema_config`: `create`/`update` timeouts are now configurable via the standard `timeouts` block, bounding the reload/validate/apply sequence (defaults to 30m).

### Fixed
- Connection datasources: handle nullable connection fields returned by the API without crashing the provider.
- `fivetran_connector_schema_config`: brand-new connections with `validation_level = "NONE"` now go through the same reload-then-validate-then-apply flow as every other validation level, instead of skipping validation entirely via a separate code path.
- `fivetran_connector_schema_config`: `Update` and plan-time `ValidateConfig` now honor the same "is this validation error fixable by a reload" signal `Create` already used, instead of always reloading on any validation error.
- `fivetran_connector_schema_config`: fixed reload failures being silently swallowed during plan-time validation (a `diag.Diagnostics` passed by value never propagated errors back to the caller).

## [v1.9.44](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.43...v1.9.44)

### Fixed
- `fivetran_connectors` and `fivetran_connections`: handle nullable connection fields returned by the API without crashing the provider.

### Added
- `fivetran_connector_schema_config`: plan-time validation via `ValidateConfig` — the "only one of `schemas`/`schema`/`schemas_json`" check now surfaces at `terraform plan` instead of only at `apply`.

## [v1.9.43](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.42...v1.9.43)

### Fixed
- `fivetran_connector_schema_config`: preserve explicitly configured empty `tables = {}` map in state instead of degrading it to null, fixing "Provider produced inconsistent result after apply: .schemas[...].tables: was cty.MapValEmpty(...), but now null" when all upstream tables match the `schema_change_handling` policy default.
- `fivetran_connection`: map `destination_schema.table_group_name` into `config.table_group_name` during connection creation, fixing SFTP creation when table group name is configured through `destination_schema`.
- `fivetran_connector_schema_config`: a fix for a case when a disabled transient schema appeared in upstream, and TF-refresh performed

### Changed
- `fivetran_connector_schema_config`: column's `is_primary_key` is now mutable, validation is shifted to API side, whether specific conector service supports mutable `is_primary_key` or not

## [v1.9.42](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.41...v1.9.42)

### Added
- `fivetran_connector_schema_config`: `parent_table` computed attribute on tables, reporting the core table a table is grouped under (if any) so refreshes no longer show drift for core-table configuration.

### Changed
- Updated `github.com/fivetran/go-fivetran` to `v1.3.9`.

## [v1.9.41](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.40...v1.9.41)

### Changed
- `fivetran_connection_v2`: `destination_schema_names` is now `Required` instead of `Optional`/`Computed`. Users must set it explicitly in HCL.

## [v1.9.40](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.39...v1.9.40)

### Added
- `fivetran_connection_v2`: Terraform support for `connect_card_config`, `destination_schema_names`, and `destination_configuration`.

### Changed
- Updated `github.com/fivetran/go-fivetran` to `v1.3.8`.

## [v1.9.39](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.39...v1.9.38)

### Added
- `fivetran_connection_v2`: plan-time required-field checks for create and replacement plans, historical resync warnings, and immutable dynamic-field replacement handling.
- `fivetran_connection_v2_pause_state`: resource implementation for future publication. The resource is not registered yet.
- `fivetran_connection_v2` and `fivetran_connection_v2_pause_state` requests include their Terraform resource type in the User-Agent for request attribution.
- `fivetran_connection_v2` and `fivetran_connection_v2_pause_state`: registered internally for alpha testing. Undocumented; not yet announced for general availability.

## [v1.9.37](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.37...v1.9.36)

### Fixed
- `fivetran_connector` config field of type of a strings array is null locally, but upstream returned empty array

## [v1.9.36](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.36...v1.9.35)

### Fixed
- `fivetran_connector_schema_config`: inconsistent result after apply, when API returns tables inside disabled schema

### Added
New connection services supported:
- Supported service: `circle_community_platform`
- Supported service: `guidewire_cloud_data_access`
New connection config fields supported:
- Added field `fivetran_connector.config.dimensions_criteo_retail_media` for services: `criteo_retail_media`.
- Added field `fivetran_connector.config.allowed_senders_list` for services: `email`.
- Added field `fivetran_connector.config.api_base_url` for services: `gongio`.
- Added field `fivetran_connector.config.manifest_path` for services: `guidewire_cloud_data_access`.
- Added field `fivetran_connector.config.key_type` for services: `itunes_connect`.
- Added field `fivetran_connector.config.csv_delimiter` for services: `klarna`.
- Added field `fivetran_connector.config.integration_system_id` for services: `workday_hcm`.
- Added field `fivetran_connector.config.analytics_api_key` for services: `anthropic_claude`.
- Added field `fivetran_connector.config.api_key_3` for services: `openai`.
- Added field `fivetran_connector.config.custom_reports.view_attribution_window` for services: `pinterest_ads`.
- Added field `fivetran_connector.config.custom_reports.click_attribution_window` for services: `pinterest_ads`.
- Added field `fivetran_connector.config.custom_reports.conversion_report_time` for services: `pinterest_ads`.

### Added
- `fivetran_connection_v2`: metadata-driven plan-time validation for dynamic `config` / `auth` fields (override via provider `skip_plan_time_validation`).

## [v1.9.35](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.35...v1.9.34)

### Fixed
- `fivetran_connection_config`: do not fail when plan-only attributes are changed.

### Added
- Internal: connector metadata field status helpers for future validation improvements.
- Internal: metadata-driven connection resource foundations, including dynamic `config` / `auth` handling and lifecycle plumbing. The resource is not registered yet.

## [v1.9.34](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.34...v1.9.33)

### Fixed
- `fivetran_destination`: make top-level `region` optional and omit it from API requests unless configured.

### Added
New connection config fields supported:
- Added field `fivetran_connector.config.delete_capture_enabled` for services: `aurora_postgres`, `azure_postgres`, `google_cloud_postgresql`, `heroku_postgres`, `postgres`, `postgres_rds`.

## [v1.9.33](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.33...v1.9.32)

### Fixed
- Panic in `fivetran_connector_schema_config` and `fivetran_connector`

### Added
- Internal: per-provider-instance metadata cache (`GetCachedConnectorMetadata`) for connector metadata responses — fetches each service's metadata exactly once per `terraform plan` / `apply` run.
- Internal: dynamic config projection layer (`DynamicToMap`, `project`, `PrepareConfigPatchDynamic`) bridging Terraform's `types.Dynamic` and the Fivetran API's `map[string]interface{}` shape. Consumed by the upcoming `fivetran_connection_v2` resource.
- Bumped `go-fivetran` dependency to v1.3.4 (adds `Property.Nullable`, `Property.Format`, `Property.Immutable` metadata fields).

New connection services supported:
- Supported service: `claude_compliance`
- Supported service: `ironclad_clickwrap`
- Supported service: `openai_compliance_platform`
- Supported service: `sevdesk`

New connection config fields supported:
- Added field `fivetran_connector.config.tax_rule_code` for services: `sevdesk`.
- Added field `fivetran_connector.config.account_number` for services: `sevdesk`.
- Added field `fivetran_connector.config.balance_date` for services: `sevdesk`.
- Added field `fivetran_connector.config.server_name` for services: `sql_server_hva`, `sql_server_sap_ecc_hva`.
- Added field `fivetran_connector.config.oidc_profile_id` for services: `veeva_vault`.
- Added field `fivetran_connector.config.vault_dns` for services: `veeva_vault`.
- Added field `fivetran_connector.config.jwt_environment` for services: `younium`.
- Added field `fivetran_connector.config.custom_reports.base_report_type` for services: `apple_search_ads`.
- Added field `fivetran_connector.config.custom_reports.group_by` for services: `apple_search_ads`.
- Added field `fivetran_connector.config.shard_authorization_id` for services: `healthie`.
- Added field `fivetran_connector.config.custom_field_value` for services: `sevdesk`.
- Added field `fivetran_connector.config.v2_api_key` for services: `shipstation`.
- Added field `fivetran_connector.config.o_auth_service_token_url` for services: `veeva_vault`.
- Added field `fivetran_connector.config.custom_reports.table` for services: `apple_search_ads`.

New connection auth fields supported:
- Added field `fivetran_connector.config.oauth_client_secret` for services: `confluent_cloud`.
- Added field `fivetran_connector.config.oauth_scope` for services: `confluent_cloud`.
- Added field `fivetran_connector.config.oauth_token_endpoint_url` for services: `confluent_cloud`.
- Added field `fivetran_connector.config.identity_pool_id` for services: `confluent_cloud`.
- Added field `fivetran_connector.config.logical_cluster_id` for services: `confluent_cloud`.
- Added field `fivetran_connector.config.oauth_client_id` for services: `confluent_cloud`.

New destination config fields supported:
- Added field `fivetran_destination.config.one_lake_auth_type` for services: `databricks_via_managed_data_lake`, `managed_data_lake`.

## [v1.9.32](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.32...v1.9.31)

### Fixed
- `fivetran_connector_schedule`: avoid sending an empty connection update request when there are no API-backed schedule changes.
- `fivetran_connector_schedule`: reconcile removed `schedule` blocks in Terraform state to avoid perpetual diffs after upgrading from earlier provider versions.
- `fivetran_connector_schedule`: preserve an omitted `schedule.days_of_week` value when the API returns default days for `TIME_OF_DAY` schedules.

## [v1.9.31](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.31...v1.9.30)

### Added
New destination services supported:
- Supported service: `databricks_via_managed_data_lake`

New connection services supported:
- Supported service: `atlassian_compass`
- Supported service: `calcom`
- Supported service: `captivateiq`
- Supported service: `leave_dates`
- Supported service: `parcellab`
- Supported service: `profound`
- Supported service: `zoho_people`

New connection config fields supported:
- Added field `fivetran_connector.config.abs_export_connection_string` for services: `braze`.
- Added field `fivetran_connector.config.abs_export_container_name` for services: `braze`.
- Added field `fivetran_connector.config.windows_auth_client_certificate` for services: `sql_server`.
- Added field `fivetran_connector.config.windows_auth_server_certificate` for services: `sql_server`.
- Added field `fivetran_connector.config.windows_auth_grpc_host` for services: `sql_server`.
- Added field `fivetran_connector.config.return_full_schedule` for services: `assembled`.
- Added field `fivetran_connector.config.abs_export_prefix` for services: `braze`.
- Added field `fivetran_connector.config.calendly_plan` for services: `calendly`.
- Added field `fivetran_connector.config.capture_deletes` for services: `firebase`.
- Added field `fivetran_connector.config.reports.breakdown` for services: `klaviyo`.
- Added field `fivetran_connector.config.windows_auth_grpc_port` for services: `sql_server`.

New connection auth fields supported:
- Added field `fivetran_connector.config.windows_auth_client_private_key` for services: `sql_server`.

### Fixed
- `fivetran_connector_schema_config` resource - fixed schema table columns object was empty, but now null failure
- `fivetran_destination`: do not fail if upstream returns null in `networking_method`
- Better attribution for `fivetran_proxy_agent` resource properties
- `fivetran_proxy_agent`: regeneration of secrets by updating `regeneration_counter` in Terraform Config
- 'fivetran_connector_schedule': fix 'schedule'. 'schedule' is not mandatory, and 'schedule.days_of_week' is not mandatory

## [v1.9.30](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.30...v1.9.29)

### Added
- New resource `fivetran_connector_sdk_package` for managing Connector SDK code packages. Supports full CRUD lifecycle with multipart file upload, plan-time SHA-256 change detection, and upload corruption guard.

New connection services supported:
- Supported service: `anthropic_claude`
- Supported service: `breathe_hr`
- Supported service: `coda`
- Supported service: `deel`
- Supported service: `fathom`
- Supported service: `google_tag_manager`
- Supported service: `leapsome`
- Supported service: `livestorm`
- Supported service: `maintainx`
- Supported service: `mollie`
- Supported service: `rivo`
- Supported service: `shipmonk`
- Supported service: `slack_admin_data`
- Supported service: `trustpilot`

New connection config fields supported:
- Added field `fivetran_connector.config.app_level` for services: `slack_app`.
- Added field `fivetran_connector.config.reports.selected_accounts` for services: `workday_adaptive`.
- Added field `fivetran_connector.config.custom_reports.time_dimensions` for services: `criteo`.
- Added field `fivetran_connector.config.use_harvest_api_v3` for services: `greenhouse`.
- Added field `fivetran_connector.config.reports.rollback_window_in_days` for services: `klaviyo`.
- Added field `fivetran_connector.config.sap_hana_connection_mode` for services: `sap_hana_db`.
- Added field `fivetran_connector.config.reports.level_sync_mode` for services: `workday_adaptive`.
- Added field `fivetran_connector.config.reports.selected_levels` for services: `workday_adaptive`.
- Added field `fivetran_connector.config.api_admin_key` for services: `anthropic_claude`.
- Added field `fivetran_connector.config.should_sync_predictive_analytics` for services: `klaviyo`.
- Added field `fivetran_connector.config.api_key_2` for services: `openai`.
- Added field `fivetran_connector.config.reports.account_sync_mode` for services: `workday_adaptive`.
- Added field `fivetran_connector.config.reports.sync_descendant_accounts` for services: `workday_adaptive`.
- Added field `fivetran_connector.config.reports.sync_descendant_levels` for services: `workday_adaptive`.
- Added field `fivetran_connector.config.delete_capture_frequency` for services: `oracle_fusion_cloud_apps_crm`, `oracle_fusion_cloud_apps_fscm`, `oracle_fusion_cloud_apps_hcm`.
- Added field `fivetran_connector.config.update_infrequent_objects_in_every_sync` for services: `salesforce`, `salesforce_sandbox`.

New destination config fields supported:
- Added field `fivetran_destination.config.registry_sts_region` for services: `aws_msk_wh`.
- Added field `fivetran_destination.config.should_maintain_tables_in_bqms` for services: `managed_data_lake`.
- Added field `fivetran_destination.config.connection_method` for services: `aiven_kafka_wh`, `aws_msk_wh`, `confluent_cloud_wh`.
- Added field `fivetran_destination.config.schema_compatibility` for services: `aws_msk_wh`.
- Added field `fivetran_destination.config.registry_name` for services: `aws_msk_wh`.
- Added field `fivetran_destination.config.gcs_project_id` for services: `managed_data_lake`.
- Added field `fivetran_destination.config.fivetran_msk_role_arn` for services: `aws_msk_wh`.
- Added field `fivetran_destination.config.fivetran_glue_role_arn` for services: `aws_msk_wh`.

### Changed
- Bump `go-fivetran` dependency to `v1.3.2` (adds Connector SDK package CRUD client and multipart upload support).

### Fixed
- `fivetran_connector` resource - fix for `json: cannot unmarshal array into Go struct field
SetupTestResponse.data.DetailsAndSetupTestsResponseDataCommon.setup_tests.details
of type string;` error during resource creation
- importing of `fivetran_connector_schema_config` resource

## [v1.9.29](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.29...v1.9.28)

### Added
- `configurable_variables` computed attribute to `fivetran_quickstart_package` and `fivetran_quickstart_packages` datasources, exposing configurable variable definitions (`type`, `description`, `allowed_values`) keyed by variable name.
- `configurable_variables` optional/computed attribute to `fivetran_transformation` resource and datasource `transformation_config` block, allowing users to set and read configurable variable values for QUICKSTART transformations.

### Removed
- `fivetran_destination`: Removed config fields not used by any service: `connection_method`, `controller_id`, `enable_remote_execution`, `fivetran_glue_role_arn`, `fivetran_msk_role_arn`, `registry_name`, `registry_sts_region`, `schema_compatibility`, `snowflake_cloud`, `snowflake_region`.

## [v1.9.28](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.28...v1.9.27)

### Fixed
- Resources do better adhere to Terraform provider recommendation - if the resource is missing, the provider should remove it from the state, and return early. The next Terraform plan will recreate the resource.

## [v1.9.27](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.27...v1.9.26)

### Fixed
- In `fivetran_destination` resource when plan only flags are changed do not read state from `v1/destination/{id}/test` response, because previously it has some data absent. Do `GET v1/destination/{id}` instead.

## [v1.9.26](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.26...v1.9.25)

### Added
- New `fivetran_transformation_project_run_tests` action (requires Terraform 1.14+) that triggers setup tests for a transformation project independently of create/update operations. Supports `fail_on_tests_failure` parameter to control whether test failures block plan execution.
- Updated "Transformation Project Setup With Git Private Repo" guide to use the new action for project setup validation with `lifecycle.action_trigger`.
New connection services supported:
- Supported service: `adform`
New connection config fields supported:
- Added field `fivetran_connector.config.sync_all_versions` for services: `microsoft_dynamics_365_fno`.
- Added field `fivetran_connector.config.campaign_query_lookback_window_in_days` for services: `sailthru`.
- Added field `fivetran_connector.config.hana_db_port` for services: `sap_hana_db`.
- Added field `fivetran_connector.config.enable_mtls_connection` for services: `gitlab`.
- Added field `fivetran_connector.config.reports.split_by_advertiser` for services: `google_display_and_video_360`.

## Updated
`fivetran_transformation` and `fivetran_transformation_project` resources are now generally available.

## [v1.9.25](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.25...v1.9.24)
New connection auth fields supported:
- Added field `fivetran_connector.config.application_id` for services: `amazon_selling_partner`.
- Added field `fivetran_connector.config.service_principal_id` for services: `azure_sql_db`, `azure_sql_managed_db`.
- Added field `fivetran_connector.config.managed_identity_user_assigned` for services: `azure_sql_db`, `azure_sql_managed_db`.
- Added field `fivetran_connector.config.service_principal_client_cert_pvt_key` for services: `azure_sql_db`, `azure_sql_managed_db`.
- Added field `fivetran_connector.config.service_principal_client_certificate` for services: `azure_sql_db`, `azure_sql_managed_db`.
- Added field `fivetran_connector.config.service_principal_client_secret` for services: `azure_sql_db`, `azure_sql_managed_db`.
- Added field `fivetran_connector.config.authentication_method` for services: `google_play`.
- Added field `fivetran_connector.config.svc_acc_secret_key` for services: `google_play`.
- Added field `fivetran_connector.config.system_user_access_token` for services: `instagram_business`.
New connection config fields supported:
- Added field `fivetran_connector.config.files.selected_range` for services: `box`, `dropbox`, `gcs`, `s3`, `sftp`, `share_point`, `azure_blob_storage`, `email`, `ftp`, `google_drive`, `s3_compatible_storage`.
- Added field `fivetran_connector.config.enhanced_pass_ticket_type` for services: `db2z`.
- Added field `fivetran_connector.config.api_usage_limit` for services: `salesforce_sandbox`, `salesforce`.

### Added
- Added `schedule` block to `fivetran_connector_schedule` resource to support flexible sync schedules. The block supports `schedule_type` (INTERVAL, TIME_OF_DAY, CRON, MANUAL), `interval`, `time_of_day`, `days_of_week`, and `cron` fields.

## [v1.9.24](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.24...v1.9.23)

### Fixed
- Importing of `fivetran_connector` resource with `destination_schema.table_group_name` specified
- `fivetran_connector` resource creation - do not require empty nested objects to be present in `config` (e.g. connector resource with service `pendo`)

## [v1.9.23](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.23...v1.9.22)

### Added
- Added field: `proxy_agent_id`, to `fivetran_destination` resource and `fivetran_destination` data source

New connection services supported:
- Supported service: `national_heavy_vehicle_regulator`
- Supported service: `refiner`
- Supported service: `tiktok_organic_app`
New connection config fields supported:
- Added field `fivetran_connector.config.business_category` for services: `tiktok_organic_app`.
- Added field `fivetran_connector.config.sync_nested_files` for services: `google_drive`, `sftp`, `share_point`.
- Added field `fivetran_connector.config.source_file_type` for services: `microsoft_dynamics_365_fno`.
New destination config fields supported:
- Added field `fivetran_destination.config.auth_method` for services: `aurora_postgres_warehouse`, `azure_postgres_warehouse`, `postgres_databricks_warehouse`, `postgres_gcp_warehouse`, `postgres_rds_warehouse`, `postgres_warehouse`.
- Added field `fivetran_destination.config.aws_region_code` for services: `postgres_gcp_warehouse`, `postgres_rds_warehouse`, `postgres_warehouse`, `aurora_postgres_warehouse`, `azure_postgres_warehouse`, `postgres_databricks_warehouse`.

### Updated

New external logging config fields supported:
- Added field `fivetran_external_logging.config.access_key_secret` for services: `cloudwatch`.
- Added field `fivetran_external_logging.config.service_account_key` for services: `stackdriver`.
- Added field `fivetran_external_logging.config.access_key_id` for services: `cloudwatch`.

## [v1.9.22](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.22...v1.9.21)

### Added
New connection services supported:
- Supported service: `adobe_experience_platform`
- Supported service: `alation`
- Supported service: `amqp`
- Supported service: `campfire`
- Supported service: `credly`
- Supported service: `ibacos`
- Supported service: `servicetrade`
- Supported service: `stackadapt_graphql`
New connection config fields supported:
- Added field `fivetran_connector.config.org_id` for services: `adobe_experience_platform`.
- Added field `fivetran_connector.config.dsv_username` for services: `dsv`.
- Added field `fivetran_connector.config.reports.interval` for services: `klaviyo`.
- Added field `fivetran_connector.config.reports.type` for services: `klaviyo`.
- Added field `fivetran_connector.config.ms_serv` for services: `sap_hana_db`.
- Added field `fivetran_connector.config.sandbox_name` for services: `adobe_experience_platform`.
- Added field `fivetran_connector.config.tracking_subscription_key` for services: `dsv`.
- Added field `fivetran_connector.config.dsv_password` for services: `dsv`.
- Added field `fivetran_connector.config.reports.conversion_metric_id` for services: `klaviyo`.
- Added field `fivetran_connector.config.reports.statistics` for services: `klaviyo`.
- Added field `fivetran_connector.config.use_message_server` for services: `sap_hana_db`.
- Added field `fivetran_connector.config.queue_name` for services: `amqp`.
- Added field `fivetran_connector.config.oauth_subscription_key` for services: `dsv`.
- Added field `fivetran_connector.config.schema_name` for services: `sap_hana_db`.
- Added field `fivetran_connector.config.r3_name` for services: `sap_hana_db`.
- Added field `fivetran_connector.config.ms_host` for services: `sap_hana_db`.
- Added field `fivetran_connector.config.package_id` for services: `connector_sdk`.
- Added field `fivetran_connector.config.reports.name` for services: `klaviyo`.
- Added field `fivetran_connector.config.effective_date_disabled` for services: `oracle_fusion_cloud_apps_crm`, `oracle_fusion_cloud_apps_fscm`, `oracle_fusion_cloud_apps_hcm`.
- Added field `fivetran_connector.config.group` for services: `sap_hana_db`.
- Added field `fivetran_connector.config.tde_setting` for services: `sql_server`.
- Added field `fivetran_connector.config.ekm_key_identifiers` for services: `sql_server`.
New destination config fields supported:
- Added field `fivetran_destination.config.onelake_client_secret` for services: `managed_data_lake`.
- Added field `fivetran_destination.config.onelake_tenant_id` for services: `managed_data_lake`.
- Added field `fivetran_destination.config.onelake_client_id` for services: `managed_data_lake`.
- Added field `fivetran_destination.config.should_maintain_tables_in_one_lake` for services: `managed_data_lake`.
- Added field `fivetran_destination.config.default_virtual_warehouse` for services: `snowflake`.

### Fixed
- `fivetran_connector` resource with `service= "workday_adaptive"`, removed unsupported by API field from `.config.reports.accounts`

## [v1.9.21](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.20...v1.9.21)

### Fixed
- `fivetran_connector` - Fixed plan-only attributes (`run_setup_tests`, `trust_certificates`, `trust_fingerprints`) not being applied when changed without config/auth changes
- `fivetran_connection_config` - Added missing plan-only attributes: `run_setup_tests`, `trust_certificates`, and `trust_fingerprints`
- `fivetran_connection_config` - Added validation to require at least one of `config` or `auth` fields
- `fivetran_connection_config` - Fixed hardcoded default values to respect user-provided attribute values
- `fivetran_destination` - API may return config enum field values in UPPER_SNAKE_CASE, while they are in Pascal case in Terraform Config, compare such values ignoring case

### Added
- `fivetran_connection_config` - New attribute `run_setup_tests` to control whether setup tests run when applying configuration (defaults to true)
- `fivetran_connection_config` - New attribute `trust_certificates` to automatically trust SSL certificates (defaults to false)
- `fivetran_connection_config` - New attribute `trust_fingerprints` to automatically trust SSH fingerprints (defaults to false)

## [v1.9.20](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.19...v1.9.20)

### Fixed
- `fivetran_destination` resource with `service= "managed_data_lake"`
- `fivetran_connector` resource with `service= "workday_adaptive"`

## [v1.9.19](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.18...v1.9.19)

### Fixed
- `fivetran_connector` - Fixed managing connector resources with `service = "google_display_and_video_360"`.

## [v1.9.18](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.17...v1.9.18)

### Fixed
- `fivetran_connector_schema_config` - Fixed noisy terraform plan output for `is_primary_key` attribute. The field is now only tracked in state for explicitly configured columns.
- `fivetran_connector_schema_config` resource - when validation needed, always call `/connections/{id}/schemas/reload` with `"exclude_mode": "PRESERVE"`

### Added
- Infrastructure: Added `JsonConfigValue` custom type for flexible JSON configuration in resources
- Infrastructure: JSON validation utilities for semantic comparison and normalization
- New resource: `fivetran_connection` for creating connections with basic metadata and networking configuration
- New resource: `fivetran_connection_config` for managing connection configuration (config and auth fields) with semantic JSON equality

New connection services supported:
- Supported service: `peopleforce`

New connection config fields supported:
- Added field `fivetran_connector.config.custom_region` for services: `learnupon`.
- Added field `fivetran_connector.config.azure_credentials` for services: `pendo`.
- Added field `fivetran_connector.config.use_customer_s3_bucket` for services: `sailthru`.
- Added field `fivetran_connector.config.client_certificate_private_key` for services: `share_point`.
- Added field `fivetran_connector.config.aws_credentials` for services: `amplitude`, `pendo`.
- Added field `fivetran_connector.config.data_region` for services: `intercom`.
- Added field `fivetran_connector.config.sap_router` for services: `sap_hana_db`.
- Added field `fivetran_connector.config.client_certificate` for services: `share_point`.
- Added field `fivetran_connector.config.gcs_credentials` for services: `amplitude`, `pendo`.
- Added field `fivetran_connector.config.use_data_sync` for services: `pendo`.
- Added field `fivetran_connector.config.app_url` for services: `shopify`.
- Added field `fivetran_connector.config.country` for services: `sistrix`.
- Added field `fivetran_connector.config.custom_reports.breakdowns` for services: `reddit_ads`.
- Added field `fivetran_connector.config.use_sap_router` for services: `sap_hana_db`.


## [v1.9.17](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.16...v1.9.17)

### Fixed
- `fivetran_connector_schema_config` when API responses return less columns than presented in Terrafrom State

### Documentation
- Fixed formatting of `config_map` possible values in `fivetran_private_link` resource documentation. All configuration fields now display on separate lines as bullet points instead of rendering as a continuous paragraph.

## [v1.9.16](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.15...v1.9.16)

### Fixed
- Eliminated noisy terraform plan output for `is_primary_key` attribute in `fivetran_connector_schema_config` resource by adding `UseStateForUnknown` plan modifier. This prevents unnecessary `(known after apply)` diffs for all columns when adding or modifying tables in large schemas.
- After importing of `fivetran_external_logging` resource, allow for updating `config.api_key`, `config.token`, `config.primary_key`

### Added
New connection services supported:
- Supported service: `bizzabo_app`
- Supported service: `db2z`

New connection config fields supported:
- Added field `fivetran_connector.config.api_integration_type` for services: `onetrust`.
- Added field `fivetran_connector.config.secured_signon_key` for services: `db2z`.
- Added field `fivetran_connector.config.application_name` for services: `db2z`.

## [v1.9.15](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.14...v1.9.15)

### Fixed
- Allow for importing of `fivetran_private_link` with empty `config_map` (`config_map = {}`).

## [v1.9.14](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.13...v1.9.14)

### Added
New connection services supported:
- Supported service: `bizzabo_v2`
- Supported service: `fireflies`
- Supported service: `h_level`
- Supported service: `siemens_building_x_openness`
- Supported service: `smartsheet`
- Supported service: `writesonic`

New connection config fields supported:
- Added field `fivetran_connector.config.tde_certificate_backup` for services: `sql_server`.
- Added field `fivetran_connector.config.tde_private_key_backup` for services: `sql_server`.
- Added field `fivetran_connector.config.project_website_url` for services: `writesonic`.
- Added field `fivetran_connector.config.aws_credentials` for services: `amplitude`.
- Added field `fivetran_connector.config.gcs_credentials` for services: `amplitude`.
- Added field `fivetran_connector.config.location_ids` for services: `h_level`.
- Added field `fivetran_connector.config.extraction_pattern` for services: `s3`.
- Added field `fivetran_connector.config.file_mapping_method` for services: `s3`.

### Fixed
- Modification of `fivetran_group_users` resource after it has been imported.
- While changing `networking_method` of `fivetran_connector` resource from `"ProxyAgent"` to a different networking method, allow for config to have `proxy_agent_id = null` 

## [Unreleased](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.13...HEAD)

## [v1.9.13](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.12...v1.9.13)

### Fixed
- In importing of a `fivetran_group_users` resource exclude TF user (group admin) to allow for re-importing previously created resource.

## [Unreleased](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.12...HEAD)

## [v1.9.12](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.11...v1.9.12)

### Added
New connection services supported:
- Supported service: `bynder`
- Supported service: `cube_software`
- Supported service: `lightspeed_retail_xseries`
- Supported service: `onetrust`
- Supported service: `slack_app`

New connection config fields supported:
- Added field `fivetran_connector.config.use_pdb_only` for services: `oracle_hva`.
- Added field `fivetran_connector.config.tde_certificate_path` for services: `sql_server`.
- Added field `fivetran_connector.config.workspace_id` for services: `fulfil`.
- Added field `fivetran_connector.config.domain_prefix` for services: `lightspeed_retail_xseries`.
- Added field `fivetran_connector.config.reports.filters.filter_value` for services: `google_analytics_4`.
- Added field `fivetran_connector.config.binary_log_truncater` for services: `sql_server`.
- Added field `fivetran_connector.config.reports.filters.filter_values` for services: `google_analytics_4`.
- Added field `fivetran_connector.config.sync_tables` for services: `google_analytics_4_export`.
- Added field `fivetran_connector.config.reports.custom_column_ids` for services: `google_search_ads_360`.
- Added field `fivetran_connector.config.tde_private_key_path` for services: `sql_server`.
- Added field `fivetran_connector.config.storage_account_name` for services: `azure_blob_storage`.
- Added field `fivetran_connector.config.reports.filters.filter_dimension` for services: `google_analytics_4`.

New destination config fields supported:
- Added field `fivetran_destination.config.disable_vacuum` for services: `databricks`.
### Fixed
- Fixed importing of a `fivetran_group_users` resource.

## [v1.9.11](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.10...v1.9.11)

### Fixed
- Fixed `is_primary_key` handling in `fivetran_connector_schema_config` resource to prevent "Provider returned invalid result object after apply" errors. Added proper null handling when API doesn't provide `is_primary_key` values, ensuring all attributes have known values after apply operations.
- Fixed state reconciliation issue for SFTP connectors with `files` blocks containing null values for optional fields (`archive_pattern`, `email_subject`, `file_pattern`). The provider now uses `table_name` as the key field for matching file objects during state reconciliation, preventing "Provider produced inconsistent result after apply" errors.

## [v1.9.10](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.9...v1.9.10)

### Fixed
- Fixed importing of `fivetran_external_logging` resources, and retrieving `fivetran_external_logging` data sources.
- Fixed additional case of noisy `terraform plan` output for `fivetran_connector_schema_config` resource. When the API doesn't provide `is_primary_key` values, they now default to `false` instead of `null` (for newer `schemas` format), preventing `+ is_primary_key = (known after apply)` diffs from appearing in plans. The `is_primary_key` field is also now filtered from API requests as it is computed-only.

### Added
New connection services supported:
- Supported service: `discourse`
- Supported service: `oracle_netsuite_openair`

New connection config fields supported:
- Added field `fivetran_connector.config.default_host` for services: `discourse`.
- Added field `fivetran_connector.config.api_username` for services: `discourse`.

## [v1.9.9](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.8...v1.9.9)

### Fixed
- Fixed noisy `terraform plan` output for `fivetran_connector_schema_config` resource. The `is_primary_key` field in column configuration is now computed-only (read-only), preventing Terraform from showing `+ is_primary_key = (known after apply)` diffs for all columns when making unrelated schema changes. This resolves issue where plans would show hundreds of lines of irrelevant changes. Note: `is_primary_key` can no longer be set in configuration as it's determined by the API based on the source database schema.

### Added

New connection services supported:
- Supported service: `charthop`
- Supported service: `db2luw`
- Supported service: `gofundme_pro`
- Supported service: `paylocity`

New connection config fields supported:
- Added field `fivetran_connector.config.backup_log_format` for services: `sql_server`.
- Added field `fivetran_connector.config.file_handling` for services: `sftp`, `share_point`, `box`, `google_drive`.
- Added field `fivetran_connector.config.selected_range` for services: `share_point`, `box`, `dropbox`, `email`, `s3`, `s3_compatible_storage`, `sftp`.
- Added field `fivetran_connector.config.include_inherited_columns` for services: `servicenow`.
- Added field `fivetran_connector.config.webhook_name` for services: `ordway`.
- Added field `fivetran_connector.config.backup_storage_type` for services: `sql_server`.
- Added field `fivetran_connector.config.backup_log_path` for services: `sql_server`.
- Added field `fivetran_connector.config.sync_permissions` for services: `share_point`, `google_drive`.
- Added field `fivetran_connector.config.export_native_types_as_pdf` for services: `google_drive`.
- Added field `fivetran_connector.config.reports.filters` for services: `google_search_console`.

## [v1.9.8](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.7...v1.9.8)

### Added
- Added field `fivetran_connector.auth.tenant_id` for service: `share_point`. This field was missing from the provider configuration but is supported by the Fivetran API, causing "unsupported argument" errors when customers tried to configure SharePoint connectors with tenant_id through Terraform.

## [v1.9.7](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.6...v1.9.7)

### Fixed
- Fixed panic when importing `fivetran_private_link` resources with null config values in API response. The provider now safely handles nil values in the config map during import operations.

## [1.9.6](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.5...v1.9.6)

### Added
New connection services supported:
- Supported service: `cube`
- Supported service: `dutchie`
- Supported service: `openai`
- Supported service: `zendesk_workforce_management`

New connection config fields supported:
- Added field `fivetran_connector.config.use_cloud_storage` for services: `amplitude`.
- Added field `fivetran_connector.config.aws_credentials` for services: `amplitude`.
- Added field `fivetran_connector.config.reports.dimension_attributes` for services: `double_click_publishers`.
- Added field `fivetran_connector.config.reports.ad_unit_view` for services: `double_click_publishers`.
- Added field `fivetran_connector.config.project_credentials.project_id` for services: `amplitude`.
- Added field `fivetran_connector.config.reports.columns` for services: `double_click_publishers`.
- Added field `fivetran_connector.config.reports.custom_dimension_key_ids` for services: `double_click_publishers`.
- Added field `fivetran_connector.config.reports.custom_field_ids` for services: `double_click_publishers`.
- Added field `fivetran_connector.config.reports.accounts.flag` for services: `workday_adaptive`.
- Added field `fivetran_connector.config.reports.levels.flag` for services: `workday_adaptive`.
- Added field `fivetran_connector.config.gcs_credentials` for services: `amplitude`.

New destination config fields supported:
- Added field `fivetran_destination.config.s3_bucket_auth_type` for services: `databricks`.
- Added field `fivetran_destination.config.azure_storage_account_auth_type` for services: `databricks`.
- Added field `fivetran_destination.config.external_volume_location` for services: `databricks`.
- Added field `fivetran_destination.config.gcs_service_account_credentials` for services: `snowflake`.
- Added field `fivetran_destination.config.create_external_volumes` for services: `databricks`.

Added ability to create `fivetran_connector_schedule` resource by group id and connector name. Creation of `fivetran_connector_schedule` requires that corresponding `fivetran_connector` already has been created - dependency on corresponding `fivetran_connector` resource instance could be specified with `depends_on` (e.g. as `depends_on = [fivetran_connector.some_connector_1]`):
- Added field `fivetran_connector_schedule.group_id`
- Added field `fivetran_connector_schedule.connector_name`

Added ability to create `fivetran_connector_schema_config` resource by group id and connector name :
- Added field `fivetran_connector_schema_config.group_id`
- Added field `fivetran_connector_schema_config.connector_name`

Filtering by group id and schema name (connector name) supported in `fivetran_connections` data source:
- New data source field `fivetran_connections.group_id` to filter by group id.
- New data source field `fivetran_connections.schema_name` to filter by schema name.

## Updated
- Made field `fivetran_connector_schedule.connector_id` optional
- Made field `fivetran_connector_schema_config.connector_id` optional

### Fixed
- Issue with `fivetran_connector` resource state migration error `panic: can't unmarshal tftypes.Object["name":tftypes.String, "prefix":tftypes.String, "table":tftypes.String] into *[]tftypes.Value expected []tftypes.Value 
 tftypes.Object["name":tftypes.String, "prefix":tftypes.String, "table":tftypes.String]` that occures on provider version upgrade.

## [1.9.5](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.4...v1.9.5)

New connection services supported:
- Supported service: `brightflag`
- Supported service: `classy`
- Supported service: `consensus_demo_automation_platform`
- Supported service: `cube_software`
- Supported service: `epic_clarity`
- Supported service: `fulfil`
- Supported service: `helpjuice`
- Supported service: `listen360`
- Supported service: `uptempo`
- Supported service: `workday_adaptive`

New connection config fields supported:
- Added field `fivetran_connector.destination_schema.table_group_name` for services: `workday`.
- Added field `fivetran_connector.config.reports.report_configuration_ids` for services: `double_click_campaign_manager`.
- Added field `fivetran_connector.config.reports.accounts` for services: `workday_adaptive`.
- Added field `fivetran_connector.config.reports.include_zero_rows` for services: `workday_adaptive`.
- Added field `fivetran_connector.config.instance_code` for services: `workday_adaptive`.
- Added field `fivetran_connector.config.source_name` for services: `consensus_demo_automation_platform`.
- Added field `fivetran_connector.config.reports.enable_all_dimension_combinations` for services: `double_click_campaign_manager`.
- Added field `fivetran_connector.config.reports.per_interaction_dimensions` for services: `double_click_campaign_manager`.
- Added field `fivetran_connector.config.custom_rate_limit` for services: `toggl_track`.
- Added field `fivetran_connector.config.reports.currency` for services: `workday_adaptive`.
- Added field `fivetran_connector.config.reports.levels` for services: `workday_adaptive`.
- Added field `fivetran_connector.config.reports.start_year` for services: `workday_adaptive`.
- Added field `fivetran_connector.config.files.archive_pattern` for services: `azure_blob_storage`, `gcs`, `google_drive`, `s3`, `s3_compatible_storage`, `sftp`, `box`, `email`, `ftp`, `share_point`.
- Added field `fivetran_connector.config.binary_representation` for services: `azure_cosmos_for_mongo`, `mongo`, `mongo_sharded`.
- Added field `fivetran_connector.config.custom_dimension_key_ids` for services: `double_click_publishers`.
- Added field `fivetran_connector.config.reports.conversion_dimensions` for services: `double_click_campaign_manager`.
- Added field `fivetran_connector.config.reports.custom_floodlight_variables` for services: `double_click_campaign_manager`.
- Added field `fivetran_connector.config.reports.version_sync_strategy` for services: `workday_adaptive`.
- Added field `fivetran_connector.config.api_role` for services: `zuora`, `zuora_sandbox`.
- Added field `fivetran_connector.config.reports.versions` for services: `workday_adaptive`.
- Added field `fivetran_connector.config.reports.start_month` for services: `workday_adaptive`.

New destination services supported:
- Supported service: `postgres_databricks_warehouse`

New destination config fields supported:
- Added field `fivetran_destination.config.support_json_type` for services: `big_query`, `big_query_dts`, `managed_big_query`.
- Added field `fivetran_destination.config.gcs_service_account_credentials` for services: `snowflake`.

## [1.9.4](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.3...v1.9.4)

### Fixed
- Issue with `fivetran_connector` resource state migration error `AttributeName("destination_schema"): error decoding object; expected 4 attributes, got 3` that occures on provider version upgrade.

## [1.9.3](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.2...v1.9.3)

- Issue when provider produced inconsistent result after apply for fields `private_link_id`, `hybrid_deployment_agent_id`, `networking_method` in `fivetran_destination` resource

## [1.9.2](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.1...v1.9.2)

### Added
Fields
- `host` (String) Private link host.
to `fivetran_private_link` resource, `fivetran_private_link` and `fivetran_private_links` datasource

## [1.9.1](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.9.0...v1.9.1)

New connection services supported:
- Supported service: `apollo`
- Supported service: `ascend_by_partnerize`
- Supported service: `asset_panda`
- Supported service: `coheris`
- Supported service: `crunchbase`
- Supported service: `fortnox`
- Supported service: `pardot_sandbox`
- Supported service: `purple_dot`
- Supported service: `validio`
- Supported service: `veeva_vault`
- Supported service: `applovin`
- Supported service: `yougov_brandindex`

New connection config fields supported:
- Added field `fivetran_connector.config.root_resource_id` for services: `oracle_fusion_field_service`.
- Added field `fivetran_connector.config.tde_wallet_password` for services: `oracle_hva`, `oracle_sap_hva`, `oracle_sap_hva_netweaver`.
- Added field `fivetran_connector.config.reports.query_id` for services: `google_display_and_video_360`.
- Added field `fivetran_connector.config.directories` for services: `qualtrics`.
- Added field `fivetran_connector.config.reports.update_config_on_each_sync` for services: `google_display_and_video_360`.
- Added field `fivetran_connector.config.prioritise_bulk_export_over_rest` for services: `marketo`.
- Added field `fivetran_connector.config.directory_sync_mode` for services: `qualtrics`.
- Added field `fivetran_connector.config.custom_reports.action_report_time` for services: `snapchat_ads`.
- Added field `fivetran_connector.config.binary_log_type` for services: `sql_server`.
- Added field `fivetran_connector.config.reports.table_name` for services: `google_display_and_video_360`.
- Added field `fivetran_connector.config.reports.advertisers` for services: `google_display_and_video_360`.
- Added field `fivetran_connector.config.reports.partners` for services: `google_display_and_video_360`.
- Added field `fivetran_connector.config.reports.config_method` for services: `google_display_and_video_360`.
- Added field `fivetran_connector.config.authorization_url` for services: `tiktok_organic`, `workday`.
- Added field `fivetran_connector.config.entra_app_id` for services: `aurora_postgres`, `azure_postgres`, `google_cloud_postgresql`, `heroku_postgres`, `postgres`, `postgres_rds`.
- Added field `fivetran_connector.config.key_id` for services: `itunes_connect`.
- Added field `fivetran_connector.config.entra_tenant_id` for services: `postgres`, `postgres_rds`, `aurora_postgres`, `azure_postgres`, `google_cloud_postgresql`, `heroku_postgres`.
- Added field `fivetran_connector.config.issuer_id` for services: `itunes_connect`.
- Added field `fivetran_connector.config.should_sync_reimport_tables` for services: `netsuite_suiteanalytics`.
- Added field `fivetran_connector.config.enable_tde_encryption` for services: `oracle_hva`, `oracle_sap_hva`, `oracle_sap_hva_netweaver`.
- Added field `fivetran_connector.config.secret_access_key` for services: `validio`.
- Added field `fivetran_connector.config.historical_sync_limit_date` for services: `pardot_sandbox`, `sailthru`, `salesforce_marketing_cloud`, `braze`, `iterable`, `klaviyo`, `marketo`, `pardot`.
- Added field `fivetran_connector.config.vendors_id` for services: `itunes_connect`.
- Added field `fivetran_connector.config.historical_sync_limit_time_frame` for services: `pardot`, `pardot_sandbox`.
- Added field `fivetran_connector.config.private_access_token` for services: `purple_dot`.
- Added field `fivetran_connector.config.endpoint_url` for services: `s3_compatible_storage`.
- Added field `fivetran_connector.config.look_back_window_for_gl_batch_endpoint` for services: `sage_intacct`.
- Added field `fivetran_connector.config.plan` for services: `wrike`.
- Added field `fivetran_connector.config.access_confirmation` for services: `ceridian_dayforce`.
- Added field `fivetran_connector.config.files.email_subject` for services: `email`.

New destination services supported:
- Supported service: `oracle_rac_warehouse`
- Supported service: `oracle_rds_warehouse`
- Supported service: `oracle_warehouse`
- Supported service: `managed_data_lake`

New destination config fields supported:
- Added field `fivetran_destination.config.use_customer_staging` for services: `snowflake`.
- Added field `fivetran_destination.config.directory_id` for services: `snowflake`.
- Added field `fivetran_destination.config.gcs_service_account_credentials` for services: `snowflake`.
- Added field `fivetran_destination.config.aws_bucket_auth_type` for services: `snowflake`.
- Added field `fivetran_destination.config.gcs_service_account_credentials_path` for services: `snowflake`.
- Added field `fivetran_destination.config.storage_account_key` for services: `azure_sql_data_warehouse`, `snowflake`.
- Added field `fivetran_destination.config.bucket_region` for services: `redshift`, `snowflake`.
- Added field `fivetran_destination.config.enable_super_type` for services: `redshift`.
- Added field `fivetran_destination.config.application_id` for services: `snowflake`.
- Added field `fivetran_destination.config.external_storage_cloud_provider` for services: `snowflake`.
- Added field `fivetran_destination.config.should_maintain_tables_in_glue` for services: `managed_data_lake`.
- Added field `fivetran_destination.config.storage_provider` for services: `managed_data_lake`.

## [1.9.0](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.8.0...v1.9.0)

### Added
Fields
- `client_cert` (String) Client certificate.
- `client_private_key` (String) Client private key
to `fivetran_proxy_agent` resource

### Removed
Fields `salt` and `proxy_server_uri` from `fivetran_proxy_agent` resource
Field `salt`, `token` from `fivetran_proxy_agent` datasource.
Field `salt` from `fivetran_proxy_agents` datasource.

## [1.8.0](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.7.0...v1.8.0)

### Added
In in order to synchronize internal terminology, we have implemented new datasources to replace the deprecated ones. The deprecated resources will be removed in version 2.0.0:
- New data source `fivetran_connection` instead of deprecated `fivetran_connector`.
- New data source `fivetran_connection_certificates` instead of deprecated `fivetran_connector_certificates`.
- New data source `fivetran_connection_fingerprints` instead of deprecated `fivetran_connector_fingerprints`.
- New data source `fivetran_connections` instead of deprecated `fivetran_connectors`.
- New data source `fivetran_group_connections` instead of deprecated `fivetran_group_connectors`.
- New data source `fivetran_team_connection_membership` instead of deprecated `fivetran_team_connector_membership`.
- New data source `fivetran_user_connection_memberships` instead of deprecated `fivetran_user_connector_memberships`.

New connection services supported:
- Supported service: `s3_compatible_storage`

New connection config fields supported:
- Added field `fivetran_connector.config.key_id` for services: `itunes_connect`.
- Added field `fivetran_connector.config.issuer_id` for services: `itunes_connect`.
- Added field `fivetran_connector.config.root_resource_id` for services: `oracle_fusion_field_service`.
- Added field `fivetran_connector.config.historical_sync_limit_time_frame` for services: `pardot`.
- Added field `fivetran_connector.config.directories` for services: `qualtrics`.
- Added field `fivetran_connector.config.endpoint_url` for services: `s3_compatible_storage`.
- Added field `fivetran_connector.config.historical_sync_limit_date` for services: `klaviyo`, `marketo`, `pardot`, `sailthru`, `salesforce_marketing_cloud`, `braze`, `iterable`.
- Added field `fivetran_connector.config.reports.filters` for services: `google_analytics_4`.
- Added field `fivetran_connector.config.authorization_url` for services: `tiktok_organic`, `workday`.
- Added field `fivetran_connector.config.plan` for services: `wrike`.
- Added field `fivetran_connector.config.directory_sync_mode` for services: `qualtrics`.
- Added field `fivetran_connector.config.vendors_id` for services: `itunes_connect`.
- Added field `fivetran_connector.config.should_sync_reimport_tables` for services: `netsuite_suiteanalytics`.

New destination services supported:
- Supported service: `surrealdb_destination`

## [1.7.0](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.6.5...v1.7.0)

## Breaking changes
Destination service `propel` removed

### Added
New connection services supported:
- Supported service: `aura_from_unity`
- Supported service: `datastreamer_source`
- Supported service: `oracle_fusion_field_service`
- Supported service: `tiktok_organic`

New connection config fields supported:
- Added field `fivetran_connector.destination_schema.table_group_name` for services: `google_drive`, `s3`, `sftp`, `share_point`, `azure_blob_storage`, `gcs`.
- Added field `fivetran_connector.config.reports.filters` for services: `google_analytics_4`.
- Added field `fivetran_connector.config.issuer_id` for services: `itunes_connect`.
- Added field `fivetran_connector.config.directories` for services: `qualtrics`.
- Added field `fivetran_connector.config.historical_sync_limit_date` for services: `pardot`, `sailthru`, `braze`, `klaviyo`.
- Added field `fivetran_connector.config.key_id` for services: `itunes_connect`.
- Added field `fivetran_connector.config.vendors_id` for services: `itunes_connect`.
- Added field `fivetran_connector.config.root_resource_id` for services: `oracle_fusion_field_service`.
- Added field `fivetran_connector.config.historical_sync_limit_time_frame` for services: `pardot`.
- Added field `fivetran_connector.config.directory_sync_mode` for services: `qualtrics`.
- Added field `fivetran_connector.config.authorization_url` for services: `tiktok_organic`.

## [1.6.5](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.6.4...v1.6.5)

### Added
- Fields `env_type` in `fivetran_hybrid_deployment_agent` resource with possible values `DOCKER`, `PODMAN`, `KUBERNETES`, `SNOWPARK`

## Fixed
- Issue when provider produced an unexpected new value for field `role` in `fivetran_user` resource
- Issue when provider produced inconsistent result after apply for field `hybrid_deployment_agent_id` in `fivetran_connector` resource

## [1.6.4](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.6.3...v1.6.4)

### Added
Fields `is_deprecated` and `replacement_role_name` in `fivetran_roles` datasource

## [1.6.3](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.6.2...v1.6.3)

### Added
New connection services supported:
- Supported service: `alida`
- Supported service: `brivo`
- Supported service: `cabcharge`
- Supported service: `coalesce`
- Supported service: `device_magic`
- Supported service: `forethought`
- Supported service: `goldcast`
- Supported service: `heartland_retail_pos`
- Supported service: `helpdesk`
- Supported service: `hex`
- Supported service: `higher_logic_vanilla`
- Supported service: `impact_partner`
- Supported service: `learn_amp`
- Supported service: `microsoft_teams`
- Supported service: `odoo`
- Supported service: `ordergroove`
- Supported service: `paddle`
- Supported service: `poplar`
- Supported service: `pylon_support_platform`
- Supported service: `showpad`
- Supported service: `tracksuit_source`
- Supported service: `ukg_pro_workforce_management`
- Supported service: `yahoo_display_ads_on_yahoo_japan`
- Supported service: `yext`
- Supported service: `yotpo_app`
- Supported service: `zoho_recruit`

New connection config fields supported:
- Added field `fivetran_connector.config.files` for services: `google_drive`, `s3`, `sftp`, `azure_blob_storage`, `gcs`.
- Added field `fivetran_connector.config.admin_username` for services: `brivo`.
- Added field `fivetran_connector.config.distribution_incremental_fetch_window_days` for services: `qualtrics`.
- Added field `fivetran_connector.config.auth_secret` for services: `webhooks`.
- Added field `fivetran_connector.config.reports.start_date_parameter_field` for services: `workday`.
- Added field `fivetran_connector.config.reports.enable_dynamic_parameters` for services: `workday`.
- Added field `fivetran_connector.config.workspace_token` for services: `hex`.
- Added field `fivetran_connector.config.certificate_id` for services: `netsuite_suiteanalytics`.
- Added field `fivetran_connector.config.signature_encoding` for services: `webhooks`.
- Added field `fivetran_connector.config.auth_header_key` for services: `webhooks`.
- Added field `fivetran_connector.config.community_api_key_name` for services: `alida`.
- Added field `fivetran_connector.config.sub_collections` for services: `firebase`.
- Added field `fivetran_connector.config.reports.sync_strategy` for services: `workday`.
- Added field `fivetran_connector.config.reports.start_date` for services: `workday`.
- Added field `fivetran_connector.config.backward_sync_limit_date` for services: `hubspot`.
- Added field `fivetran_connector.config.data_model_path_alias_list` for services: `oracle_business_intelligence_publisher`.
- Added field `fivetran_connector.config.algorithm` for services: `webhooks`.
- Added field `fivetran_connector.config.reports.dynamic_parameter_field` for services: `workday`.

New destination services supported:
- Supported service: `teradata_destination`

New destination config fields supported:
- Added field `fivetran_destination.config.enable_single_topic` for services: `aws_msk_wh`, `confluent_cloud_wh`, `aiven_kafka_wh`.
- Added field `fivetran_destination.config.external_storage_parent_folder_uri` for services: `snowflake`.
- Added field `fivetran_destination.config.enable_external_storage_for_unstructured_files` for services: `snowflake`.
- Added field `fivetran_destination.config.external_stage_storage_provider` for services: `snowflake`.
- Added field `fivetran_destination.config.external_storage_integration` for services: `snowflake`.

## [1.6.2](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.6.1...v1.6.2)

## Fixed
Issue with default value for `fivetran_connector.hybrid_deployment_agent_id`

## [1.6.1](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.6.0...v1.6.1)

## Fixed
Fix schema import for `fivetran_connector`

## [1.6.0](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.5.1...v1.6.0)

## Removed
Removed deprecated resources and datasources
- Datasources `fivetran_dbt_project`, `fivetran_dbt_projects`, `fivetran_dbt_transformation`, `fivetran_dbt_models`
- Resources `fivetran_dbt_project`, `fivetran_dbt_transformation`, `fivetran_dbt_git_project_config`

## [1.5.1](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.5.0...v1.5.1)

## Fixed
Issue with `fivetran_transformation.schedule.connection_ids` for Quickstart Transformations

## [1.5.0](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.4.2...v1.5.0)

## Added
Support for a new [Transformation Management API](https://fivetran.com/docs/rest-api/api-reference/transformation-management)
- New resource `fivetran_transformation_project` instead of deprecated `fivetran_dbt_project`
- New resource `fivetran_transformation` instead of deprecated `fivetran_dbt_transformation`
- New data source `fivetran_transformation_project` instead of deprecated `fivetran_dbt_project`
- New data source `fivetran_transformation_projects` instead of deprecated `fivetran_dbt_projects`
- New data source `fivetran_transformation` instead of deprecated `fivetran_dbt_transformation`

- New data source `fivetran_connectors` that allows to retrieve the list of existing Connections available for the current account.
- New data source `fivetran_destinations` that allows to retrieve the list of existing Destinations available for the current account.
- New data source `fivetran_external_logs` that allows to retrieve the list of existing External Logging Services available for the current account.

## Deprecated
- Datasources `fivetran_dbt_project`, `fivetran_dbt_projects`, `fivetran_dbt_transformation`, `fivetran_dbt_models`
- Resources `fivetran_dbt_project`, `fivetran_dbt_transformation`

## Breaking changes
The deprecated resources, datasources and fields removed:
- Resource `fivetran_local_processing_agent`.
- Data source `fivetran_local_processing_agent`.
- Data source `fivetran_local_processing_agents`.
- Field `fivetran_connector.local_processing_agent_id`.
- Field `fivetran_destination.local_processing_agent_id`.

New destination services supported:
- Supported service: `milvus`
 
New connection services supported:
- Supported service: `acculynx`
- Supported service: `acumatica`
- Supported service: `adyen`
- Supported service: `akeneo`
- Supported service: `amazon_dsp`
- Supported service: `ashby`
- Supported service: `aveva_pi`
- Supported service: `backbone_plm`
- Supported service: `bigin_by_zoho_crm`
- Supported service: `bigmarker`
- Supported service: `bing_webmaster_tools`
- Supported service: `canvas_data_2_by_instructure`
- Supported service: `clazar`
- Supported service: `clockify`
- Supported service: `clockodo`
- Supported service: `cloudflare_analytics`
- Supported service: `cloudtalk`
- Supported service: `compliance_checkpoint`
- Supported service: `connector_sdk`
- Supported service: `constant_contact`
- Supported service: `cornerstone`
- Supported service: `criteo_retail_media`
- Supported service: `deposco`
- Supported service: `dialpad`
- Supported service: `ehr`
- Supported service: `everflow`
- Supported service: `expensein`
- Supported service: `fillout`
- Supported service: `flywheel_digital`
- Supported service: `formstack`
- Supported service: `google_classroom`
- Supported service: `healthie`
- Supported service: `hilti_ontrack`
- Supported service: `jama_software`
- Supported service: `jibble`
- Supported service: `jobnimbus`
- Supported service: `khoros_communities`
- Supported service: `khoros_marketing`
- Supported service: `leap_crm`
- Supported service: `line_ads`
- Supported service: `lucca`
- Supported service: `maileon`
- Supported service: `mailjet`
- Supported service: `malomo`
- Supported service: `matomo`
- Supported service: `microsoft_power_bi`
- Supported service: `nice`
- Supported service: `okendo`
- Supported service: `oncehub`
- Supported service: `packiyo`
- Supported service: `pandadoc`
- Supported service: `phoenix_ads`
- Supported service: `pigment`
- Supported service: `placerai`
- Supported service: `planhat`
- Supported service: `podio`
- Supported service: `procore`
- Supported service: `prosperstack`
- Supported service: `qmatic_data_connect`
- Supported service: `reviewsai`
- Supported service: `rokt`
- Supported service: `ruddr`
- Supported service: `safebase`
- Supported service: `sana`
- Supported service: `sentry`
- Supported service: `shareasale`
- Supported service: `shipnetwork`
- Supported service: `singlestore_source`
- Supported service: `skimlinks`
- Supported service: `stickyio`
- Supported service: `sugarcrm`
- Supported service: `the_movie_database`
- Supported service: `tive`
- Supported service: `tremendous`
- Supported service: `triple_whale`
- Supported service: `venminder`
- Supported service: `vimeo`
- Supported service: `visma`
- Supported service: `wicked_reports`
- Supported service: `workleap_officevibe`
- Supported service: `xactly`
- Supported service: `zip`
- Supported service: `zonka_feedback`

New connection config fields supported:
- Added field `fivetran_connector.config.aws_secret_access_key` for services: `new_s3_datalake`.
- Added field `fivetran_connector.config.lakehouse_guid` for services: `onelake`.
- Added field `fivetran_connector.config.workspace_guid` for services: `onelake`.
- Added field `fivetran_connector.config.should_maintain_tables_in_databricks` for services: `adls`, `new_s3_datalake`, `onelake`.
- Added field `fivetran_connector.config.databricks_connection_type` for services: `adls`, `new_s3_datalake`, `onelake`.
- Added field `fivetran_connector.config.aws_access_key_id` for services: `new_s3_datalake`.

## [1.4.2](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.4.1...v1.4.2)

## Added
- Add `is_primary_key` to connector schema config

## [1.4.1](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.4.0...v1.4.1)

## Fixed
- Problem with `schema_change_handling` validation for SAP connectors
- Issue with `local_processing_agent_id` in `fivetran_connector` and `fivetran_destination` resources

## [1.4.0](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.3.2...v1.4.0)

## Added
- New resource `fivetran_private_link` that allows to manage Private Links.
- New data source `fivetran_private_link` that allows to retrieve details of the existing Private Link for a given identifier.
- New data source `fivetran_private_links` that allows to retrieve the list of existing Private Links available for the current account.

Updates to support management of private links:
- Resource `fivetran_connector` updates:
  - Added field `fivetran_connector.private_link_id`.

- Resource `fivetran_destination` updates:
  - Added field `fivetran_destination.private_link_id`.

- Datasource `fivetran_connector` updates:
  - Added field `fivetran_connector.private_link_id`.

- Datasource `fivetran_destination` updates:
  - Added field `fivetran_destination.private_link_id`.

## Updated
In connection with the general availability of the hybrid deployment functionality and in order to synchronize internal terminology, we have implemented new resources and datasources to replace the deprecated ones. The deprecated resources will be removed in version 1.5.0

- New resource `fivetran_hybrid_deployment_agent` instead of deprecated `fivetran_local_processing_agent`
- New data source `fivetran_hybrid_deployment_agent` instead of deprecated `fivetran_local_processing_agent`.
- New data source `fivetran_hybrid_deployment_agents` instead of deprecated `fivetran_local_processing_agents`.
- New field `fivetran_connector.hybrid_deployment_id` instead of deprecated `fivetran_connector.local_processing_agent_id`.
- New field `fivetran_destination.hybrid_deployment_id` instead of deprecated `fivetran_destination.local_processing_agent_id`.

Old fields and resources are marked as Deprecated, please follow the migration guide to update the schema

## [1.3.2](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.3.1...v1.3.2)

## Added
- DBT project test in resource `fivetran_dbt_git_project_config`
- `schema_change_handling` is no longer required for `fivetran_connector_schema_config` resource

## [1.3.1](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.3.0...v1.3.1)

- Issues with schema migration in `fivetran_dbt_project` resource

## [1.3.0](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.2.10...v1.3.0)

## Added
- New resource `fivetran_dbt_git_project_config` to support the new flow for installing a public key in a Git repository (see the migration guide and the guide to adding a key to an external repository).

New connection services supported:
- Supported service: `connector_sdk`
- Supported service: `criteo_retail_media`
- Supported service: `ehr`
- Supported service: `google_classroom`
- Supported service: `jama_software`
- Supported service: `okendo`
- Supported service: `oncehub`
- Supported service: `placerai`
- Supported service: `planhat`
- Supported service: `podio`
- Supported service: `procore`
- Supported service: `safebase`
- Supported service: `shipnetwork`
- Supported service: `visma`
- Supported service: `zonka_feedback`

## [1.2.10](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.2.9...v1.2.10)

## Fixed
- Problem with `fivetran_dbt_destination` resource

## [1.2.9](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.2.8...v1.2.9)

## Fixed
- Issue with resource `fivetran_connector_schedule` when SyncFrequency is unknown.
- Table field in `destination_schema` for `share_point` connector is no longer required

## [1.2.8](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.2.7...v1.2.8)

## Fixed
- Issue with connector schema config columns update
- Issue with connector schema config columns' hashed value being required in the .tf file

## [1.2.7](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.2.6...v1.2.7)

## Fixed
- Issue with schema migration in `fivetran_dbt_project` resource

## Added
- Functionality to roll back changes when applying fails in resource `team_connector_membership`, `team_group_membership`, `team_user_membership`, `user_connector_membership`, `user_group_membership`

New connection services supported:
- Supported service: `bazaarvoice`
- Supported service: `betterworks`
- Supported service: `brightpearl`
- Supported service: `bubble`
- Supported service: `buildium`
- Supported service: `centra`
- Supported service: `playvox_workforce_management`
- Supported service: `prisma_cloud`
- Supported service: `productive`
- Supported service: `textus`
- Supported service: `walmart_dsp`

New connector config fields supported:
- Added field `fivetran_connector.config.snapshot_retention_period` for services: `onelake`, `adls`, `new_s3_datalake`.
- Added field `fivetran_connector.config.table_format` for services: `new_s3_datalake`.

## [1.2.6](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.2.5...v1.2.6)

## Fixed
- Issue with rewriting value in `token` field in `fivetran_proxy_agent` resource

## [1.2.5](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.2.4...v1.2.5)

**IMPORTANT**: Broken release, please don't use it

## [1.2.4](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.2.3...v1.2.4)

## Updated
- Documentation on using fields `fivetran_connector.networking_method` and `fivetran_destination.networking_method` has been clarified
- Added documentation on migration to version 1.1.18

New connection services supported:
- Supported service: `anvyl`
- Supported service: `boostr`
- Supported service: `cloudbeds`
- Supported service: `databricks_db`
- Supported service: `exact_online`
- Supported service: `factbird`
- Supported service: `invoiced`
- Supported service: `medallia_agile_research`
- Supported service: `rundeck`
- Supported service: `sigma_computing_source`
- Supported service: `smartrecruiters`
- Supported service: `splash`
- Supported service: `statistics_netherlands_cbs`
- Supported service: `teamtailor`
- Supported service: `xandr`
- Supported service: `zoho_inventory`

New connector config fields supported:
- Added field `fivetran_connector.config.service_account_username` for services: `mixpanel`.
- Added field `fivetran_connector.config.identifier` for services: `statistics_netherlands_cbs`.
- Added field `fivetran_connector.config.property_id` for services: `cloudbeds`.
- Added field `fivetran_connector.config.http_path` for services: `databricks_db`.
- Added field `fivetran_connector.config.x_key` for services: `medallia_agile_research`.
- Added field `fivetran_connector.config.type_name` for services: `akamai`, `bubbleio`.
- Added field `fivetran_connector.config.quota_project_id` for services: `bigquery_db`.
- Added field `fivetran_connector.config.skip_empty_reports` for services: `google_ads`.
- Added field `fivetran_connector.config.x_master_key` for services: `medallia_agile_research`.
- Added field `fivetran_connector.config.tenant_configs` for services: `reltio`.
- Added field `fivetran_connector.config.snc_source_name` for services: `sap_hana_db`.
- Added field `fivetran_connector.config.api_server` for services: `sigma_computing_source`.
- Added field `fivetran_connector.config.rollback_window` for services: `appsflyer`.
- Added field `fivetran_connector.config.private_token` for services: `eventbrite`.
- Added field `fivetran_connector.config.service_account_secret` for services: `mixpanel`.
- Added field `fivetran_connector.config.tenant_app_url` for services: `planful`.
- Added field `fivetran_connector.config.catalog` for services: `databricks_db`.
- Added field `fivetran_connector.config.access_id` for services: `planful`.
- Added field `fivetran_connector.config.max_api_requests_per_day` for services: `reltio`.
- Added field `fivetran_connector.config.snc_certificate_source` for services: `sap_hana_db`.
- Added field `fivetran_connector.config.api_key` for services: `elastic_cloud`, `es_self_hosted`.

New destination config fields supported:
- Added field `fivetran_connector.config.snapshot_retention_period` for services: `adls`, `new_s3_datalake`, `onelake`.
- Added field `fivetran_connector.config.table_format` for services: `new_s3_datalake`.

## [1.2.3](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.2.2...v1.2.3)

## Fixed

Issue with destination resource state migration error `error decoding object; expected 14 attributes, got 12` that occures on provider version upgrade.

## [1.2.2](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.2.1...v1.2.2)

## Fixed

Issue `panic: Can't convert value  to int` on version upgrade for some connectors.

## [1.2.1](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.2.0...v1.2.1)

## Fixed

Issue with upgrade `fivetran_connector` resource state on version upgrade.

## [1.2.0](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.27...v1.2.0)

## Added
- New resource `fivetran_local_processing_agent` that allows to manage Local Processing Agents.
- New data source `fivetran_local_processing_agent` that allows to retrieve details of the existing Local Processing Agent for a given identifier.
- New data source `fivetran_local_processing_agents` that allows to retrieve the list of existing Local Processing Agents available for the current account.

## Updated
Updates to support management of local processing agents:
- Resource `fivetran_connector` updates:
  - Added field `fivetran_connector.local_processing_agent_id`.

- Resource `fivetran_destination` updates:
  - Added field `fivetran_destination.local_processing_agent_id`.
  - Added field `fivetran_destination.networking_method`.

- Datasource `fivetran_connector` updates:
  - Added field `fivetran_connector.local_processing_agent_id`.

- Datasource `fivetran_destination` updates:
  - Added field `fivetran_destination.local_processing_agent_id`.
  - Added field `fivetran_destination.networking_method`.

- Resource `fivetran_connector_schema_config` reworked, added new validation logic and new field `validation_level`.
    - `fivetran_connector_schema_config.validation_level` allows to setup desired level of schema validation before apply
        - NONE: no validation needed, the fastest way to apply schema, especially for a newly created connector - it will use new [Create a Connector Schema Config](https://fivetran.com/docs/rest-api/connectors#createaconnectorschemaconfig) endpoint.
        - TABLES: validate only schemas and tables names. This level will require only schema reloading, without requests to retrieve columns for every configured table
        - COLUMNS: performs full configuration validation, but requires to make requests to the source to retrieve all columns for every table.
- Resource `fivetran_connector_schema_config` won't fail if some parts of schema were deleted from source and now able to handle such changes. 
    - Provider will show warnings in output if some configures schema element doesn't exist anymore in source schema.
    - Provider will fail on attempt to patch not existing schema, table or columns if appropriate `validation_level` specified and will prompt to update resource configuration.

## Fixed
- Remove Default value from `networking_method` field in `fivetran_connector`

## [1.1.26](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.25...v1.1.26)

## Added
- New resource `fivetran_proxy_agent` that allows to manage Proxy Agents.
- New data source `fivetran_proxy_agent` that allows to retrieve details of the existing Proxy Agent for a given identifier.
- New data source `fivetran_proxy_agents` that allows to retrieve the list of existing Proxy Agents available for the current account.

Updates to support management of proxies:
- Resource `fivetran_connector` updates:
    - Added field `fivetran_connector.proxy_agent_id`.
    - Added field `fivetran_connector.networking_method`.

- Datasource `fivetran_connector` updates:
    - Added field `fivetran_connector.proxy_agent_id`.
    - Added field `fivetran_connector.networking_method`.

New connection services supported:
- Supported service: `akamai`
- Supported service: `brave_ads`
- Supported service: `bubbleio`
- Supported service: `canvas_by_instructure`
- Supported service: `cin7core`
- Supported service: `clarity`
- Supported service: `cockroachdb`
- Supported service: `doorloop`
- Supported service: `freshsales`
- Supported service: `kevel`
- Supported service: `planful`
- Supported service: `rebound_returns`
- Supported service: `skillstx`
- Supported service: `smarthr`
- Supported service: `ticket_tailor`

New connector config fields supported:
- Added field `fivetran_connector.config.snc_certificate_source` for services: `sap_hana_db`.
- Added field `fivetran_connector.config.type_name` for services: `akamai`, `bubbleio`.
- Added field `fivetran_connector.config.rollback_window` for services: `appsflyer`.
- Added field `fivetran_connector.config.custom_tables.engaged_view_attribution_window` for services: `facebook_ads`.
- Added field `fivetran_connector.config.server_variable` for services: `myosh`.
- Added field `fivetran_connector.config.snc_source_name` for services: `sap_hana_db`.
- Added field `fivetran_connector.config.snc_fivetran_name` for services: `sap_hana_db`.

## [1.1.25](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.24...v1.1.25)

## Fixed

- Fix issue when provider tries to set readonly config fields to `null` on update for connector/destination.

## [1.1.24](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.23...v1.1.24)

## Fixed

Field `fivetran_connector.config.api_usage` handling issue (field is string, but should be handled as float)
Field `fivetran_connector.config.api_utilization_percentage` handling issue (field is string, but should be handled as float)

## [1.1.23](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.22...v1.1.23)

## Updated
- Migration to terraform-provider-framework finished.

## Added
New connection services supported:
- Supported service: `bizzabo`
- Supported service: `ebay`
- Supported service: `freshsuccess`
- Supported service: `lemlist`
- Supported service: `microsoft_dynamics_365_fno`
- Supported service: `myosh`
- Supported service: `picqer`
- Supported service: `proofpoint_security_awareness`
- Supported service: `solarwinds_service_desk`
- Supported service: `toast`
- Supported service: `tymeshift`
- Supported service: `veeqo`
- Supported service: `veevavault`
- Supported service: `vonage_contact_center`
- Supported service: `yougov_sport`

New connector config fields supported:
- Added field `fivetran_connector.config.api` for services: `freshsuccess`.
- Added field `fivetran_connector.config.db` for services: `myosh`.
- Added field `fivetran_connector.config.snc_certificate` for services: `sap_hana_db`.
- Added field `fivetran_connector.config.snc_mode` for services: `sap_hana_db`.
- Added field `fivetran_connector.config.snc_my_name` for services: `sap_hana_db`.
- Added field `fivetran_connector.config.toast_id` for services: `toast`.
- Added field `fivetran_connector.config.account_plan` for services: `tymeshift`.
- Added field `fivetran_connector.config.primary_key` for services: `care_quality_commission`.
- Added field `fivetran_connector.config.scope` for services: `ebay`.
- Added field `fivetran_connector.config.convert_dats_type_to_date` for services: `sap_hana_db`.

New destination config fields supported:
- Added field `fivetran_destination.config.oauth2_client_id` for services: `databricks`.
- Added field `fivetran_destination.config.oauth2_secret` for services: `databricks`.

## [1.1.22](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.21...v1.1.22)

## Fixed 
- Issue with empty string and list values in config. API doesn't return empty values in response, so we had inconsistent state after apply.
- Issue with disabled schemas: disabled schemas were added to state because of configured tables in upstream.

## [1.1.21](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.20...v1.1.21)

## Added
- Output warnings with test details in case if setup tests for instance (connector, destination or external_logger) are failing.
- New connector types supported:
    - Supported service: `7shifts`
    - Supported service: `commercetools`
    - Supported service: `gainsight_product_experience`
    - Supported service: `open_data_dc`
    - Supported service: `testrail`
    - Supported service: `totango`
- New connector config fields supported:
    - Added field `fivetran_connector.config.project_key` for services: `commercetools`.
    
## Fixed
- Issue with sensitive fields for different connectors (same field might be sensitive or not for different connector types)
- Issue with sensitive collections (`pats` for `github` connector)

## [1.1.20](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.19...v1.1.20)

## Fixed
- Issue with unknown services: no more panic.
- Issue with panic on omited `destination_schema` field for connector resource.
- Issue with missing or empty `config` field for connector resource.
- Issue with `fivetran_connector` resource import.

## Docs
- Added a guide about configuring dbt Project with a private repo.

## [1.1.19](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.18...v1.1.19)

## Added
- New resource `fivetran_user_connector_membership` that allows to manage User Connector memberships.
- New resource `fivetran_user_group_membership` that allows to manage User Group memberships.
- New data source `fivetran_user_connector_memberships` that allows to retrieve details of the existing user connector memebrships for a given identifier.
- New data source `fivetran_user_group_memberships` that allows to retrieve the list of existing user group memberships available for the current account.

## Updated
Resources:
- `fivetran_team`
- `fivetran_team_user_membership`
- `fivetran_team_connector_membership`
- `fivetran_team_group_membership`
- `fivetran_webhook`
- `fivetran_external_logging`
- `fivetran_group`
- `fivetran_group_users`
  migrated on `terraform-plugin-framework`

Datasources:
- `fivetran_team`
- `fivetran_teams`
- `fivetran_team_group_memberships`
- `fivetran_team_connector_memberships`
- `fivetran_team_group_memberships`
- `fivetran_webhook`
- `fivetran_webhooks`
- `fivetran_external_logging`
- `fivetran_connectors_metadata`
- `fivetran_roles`
- `fivetran_group`
- `fivetran_groups`
- `fivetran_group_connectors`
- `fivetran_group_users`
  migrated on `terraform-plugin-framework`

## [1.1.18](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.17...v1.1.18)

## Added
- Added field `fivetran_destination.daylight_saving_time_enabled` for shifting UTC offset with daylight savings time (US Only).

## Updated
- Schema updated for resource `fivetran_connector_schema_config`:
    - Field `schema` deprecated due to issue with types.SetTypable performance.
    - Field `schemas` of Map type added instead.
    - Field `schemas_json` added to apply settings directly from `.json` resource file.
- Resource `fivetran_connector_schema_config` behavior changed:
    - If no columns settings specified in `table.columns` no settings will be applied. If table enabled - columns won't be blocked automatically by BLOCK_ALL policy.
    - Settings for sub-elements won't be managed if root element disabled: for BLOCK_ALL policy for disabled schema no settings for tables/columns will be applied.
- Resource `fivetran_connector` schema updated:
    - Added field `fivetran_connector.config.authentication_method` for services: `adobe_analytics`.
    - Added field `fivetran_connector.config.client_public_certificate` for services: `aurora_postgres`, `azure_postgres`, `google_cloud_postgresql`, `heroku_postgres`, `postgres`, `postgres_rds`.
    - Added field `fivetran_connector.config.client_private_key` for services: `postgres_rds`, `aurora_postgres`, `azure_postgres`, `google_cloud_postgresql`, `heroku_postgres`, `postgres`.
    - Added field `fivetran_connector.config.api_password` for services: `duoplane`.
- Following new connector types supported:
    - Supported service: `absorb_lms`
    - Supported service: `chameleon`
    - Supported service: `donus`
    - Supported service: `duoplane`
    - Supported service: `eventsforce`
    - Supported service: `freshdesk_contact_center`
    - Supported service: `g2`
    - Supported service: `google_tasks`
    - Supported service: `instructure`
    - Supported service: `partnerize`
    - Supported service: `quora_ads`
    - Supported service: `quorum`
    - Supported service: `referralhero`
    - Supported service: `sap_success_factors`
    - Supported service: `sistrix`
    - Supported service: `web_scraper`

## [1.1.17](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.16...v1.1.17)

## Fixed
- Issue with too slow `connector_schema_config` resource while applying config 

## [1.1.16](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.15...v1.1.16)

## Fixed 
- Issue with panic in case if connector doesn't return `sync_mode` in schema response.
- Fix issue with connector import: config not imported into state.

## [1.1.15](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.13...v1.1.15)

## Fixed
- Issue with `run_setup_tests`, `trust_certificates` and `trust_fingerprints` fields
- Issue with `405` errors on resource update

## New supported connector service types
- Supported service: `adobe_workfront`
- Supported service: `azure_cosmos_for_mongo`
- Supported service: `callrail`
- Supported service: `clubspeed`
- Supported service: `datadog`
- Supported service: `electronic_tenant_solutions`
- Supported service: `firehydrant`
- Supported service: `fourkites`
- Supported service: `genesys`
- Supported service: `gmail`
- Supported service: `livechat_partner`
- Supported service: `mambu`
- Supported service: `revenuecat`
- Supported service: `ricochet360`
- Supported service: `rithum`
- Supported service: `sharetribe`
- Supported service: `sparkpost`
- Supported service: `starrez`
- Supported service: `teads`
- Supported service: `visit_by_ges`
- Supported service: `walmart_marketplace`

## Updated `config` schema for connector resource
- Added field `fivetran_connector.config.account_region` for services: `iterable`.
- Added field `fivetran_connector.config.tenant_name` for services: `mambu`.
- Added field `fivetran_connector.config.direct_capture_method` for services: `oracle_hva`, `oracle_sap_hva`.
- Added field `fivetran_connector.config.is_sftp_creds_available` for services: `salesforce_marketing_cloud`.
- Added field `fivetran_connector.config.legal_entity_id` for services: `younium`.
- Added field `fivetran_connector.config.organization_domain` for services: `adobe_workfront`.
- Added field `fivetran_connector.config.custom_url` for services: `dbt_cloud`.
- Added field `fivetran_connector.config.pats` for services: `github`.

## [1.1.14](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.13...v1.1.14)

## Skipped due to issues with publishing new versions to terraform registry

## [1.1.13](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.12...v1.1.13)

## Updated `config` schema for connector resource
- Added field `fivetran_connector.config.company_ids` for services: `cj_commission_detail`.
- Added field `fivetran_connector.config.target_entity_id` for services: `culture_amp`.
- Added field `fivetran_connector.config.url_format` for services: `fountain`.
- Added field `fivetran_connector.config.should_sync_events_with_deleted_profiles` for services: `klaviyo`.
- Added field `fivetran_connector.config.pull_archived_campaigns` for services: `outbrain`.
- Added field `fivetran_connector.config.store_id` for services: `reviewsio`.
- Added field `fivetran_connector.config.non_standard_escape_char` for services: `s3`.
- Added field `fivetran_connector.config.product` for services: `webconnex`.
- Added field `fivetran_connector.config.auth_environment` for services: `younium`.
- Added field `fivetran_connector.config.service_authentication` for services: `dsv`.
- Added field `fivetran_connector.config.subscription_key` for services: `dsv`.
- Added field `fivetran_connector.config.escape_char_options` for services: `s3`.

## [1.1.12](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.11...v1.1.12)

## Updated
- Destination Resource migrated on `terraform-plugin-framework`
- Destination Datasource migrated on `terraform-plugin-framework`

## Fixed
- Issue with `daily_sync_time` in `connector_schedule` resource
- Issue with fields in connector config that are not managed by configuration, but returned from upstream (non-nullable)
- Issue with object collection fields with sensitive sub-fields

## [1.1.11](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.10...v1.1.11)

## Added
New supported connector services
- Supported service: `6sense`
- Supported service: `acumatica`
- Supported service: `adobe_commerce`
- Supported service: `affinity`
- Supported service: `afterpay`
- Supported service: `aha`
- Supported service: `algolia`
- Supported service: `amazon_attribution`
- Supported service: `attio`
- Supported service: `aumni`
- Supported service: `auth0`
- Supported service: `autodesk_bim_360`
- Supported service: `avantlink`
- Supported service: `aws_cost`
- Supported service: `azure_boards`
- Supported service: `azure_devops`
- Supported service: `billing_platform`
- Supported service: `bitly`
- Supported service: `buildkite`
- Supported service: `business_central`
- Supported service: `campaignmonitor`
- Supported service: `castor_edc`
- Supported service: `ceridian_dayforce`
- Supported service: `chartmogul`
- Supported service: `checkout`
- Supported service: `checkr`
- Supported service: `chorusai`
- Supported service: `cimis`
- Supported service: `cj_commission_detail`
- Supported service: `close`
- Supported service: `coassemble`
- Supported service: `codefresh`
- Supported service: `column`
- Supported service: `concord`
- Supported service: `confluence`
- Supported service: `contrast_security`
- Supported service: `convex`
- Supported service: `copper`
- Supported service: `crowddev`
- Supported service: `cvent`
- Supported service: `d2l_brightspace`
- Supported service: `db2`
- Supported service: `db2i_sap_hva`
- Supported service: `drata`
- Supported service: `dropbox_sign`
- Supported service: `dsv`
- Supported service: `economic`
- Supported service: `expensify`
- Supported service: `ezofficeinventory`
- Supported service: `factorial`
- Supported service: `fone_dynamics`
- Supported service: `freightview`
- Supported service: `getfeedback`
- Supported service: `gitlab`
- Supported service: `google_business_profile`
- Supported service: `green_power_monitor`
- Supported service: `grepsr`
- Supported service: `grin`
- Supported service: `hana_sap_hva_b1`
- Supported service: `hana_sap_hva_ecc`
- Supported service: `hana_sap_hva_ecc_netweaver`
- Supported service: `hana_sap_hva_s4`
- Supported service: `hana_sap_hva_s4_netweaver`
- Supported service: `happyfox`
- Supported service: `helpshift`
- Supported service: `ilevel`
- Supported service: `incidentio`
- Supported service: `infobip`
- Supported service: `integrate`
- Supported service: `ironsource`
- Supported service: `ivanti`
- Supported service: `jotform`
- Supported service: `keypay`
- Supported service: `klarna`
- Supported service: `konnect_insights`
- Supported service: `learnupon`
- Supported service: `liftoff`
- Supported service: `linksquares`
- Supported service: `lob`
- Supported service: `maxio_chargify`
- Supported service: `maxio_saasoptics`
- Supported service: `megaphone`
- Supported service: `meltwater`
- Supported service: `microsoft_teams`
- Supported service: `mode`
- Supported service: `moloco`
- Supported service: `monday`
- Supported service: `nylas`
- Supported service: `oracle_business_intelligence_publisher`
- Supported service: `oracle_moat_analytics`
- Supported service: `ordway`
- Supported service: `paychex`
- Supported service: `persona`
- Supported service: `personio`
- Supported service: `pingdom`
- Supported service: `pinpoint`
- Supported service: `pinterest_organic`
- Supported service: `pipe17`
- Supported service: `pivotal_tracker`
- Supported service: `piwik_pro`
- Supported service: `planetscale`
- Supported service: `postmark`
- Supported service: `prive`
- Supported service: `rakutenadvertising`
- Supported service: `ramp`
- Supported service: `rarible`
- Supported service: `redshift_db`
- Supported service: `reltio`
- Supported service: `replyio`
- Supported service: `resource_management_by_smartsheet`
- Supported service: `revops`
- Supported service: `revx`
- Supported service: `ringover`
- Supported service: `rocketlane`
- Supported service: `rtb_house`
- Supported service: `safetyculture`
- Supported service: `sage_hr`
- Supported service: `sap_hana`
- Supported service: `sap_s4hana`
- Supported service: `sensor_tower`
- Supported service: `servicetitan`
- Supported service: `shopware`
- Supported service: `shortcut`
- Supported service: `shortio`
- Supported service: `simplecast`
- Supported service: `slab`
- Supported service: `spotify_ads`
- Supported service: `sprout`
- Supported service: `sql_server_sap_ecc_hva`
- Supported service: `standard_metrics`
- Supported service: `statsig`
- Supported service: `statuspage`
- Supported service: `swoogo`
- Supported service: `talkwalker`
- Supported service: `thinkific`
- Supported service: `transcend`
- Supported service: `ukg_pro`
- Supported service: `unicommerce`
- Supported service: `vitally`
- Supported service: `vonage`
- Supported service: `vts`
- Supported service: `vwo`
- Supported service: `wasabi_cloud_storage`
- Supported service: `wordpress`
- Supported service: `workday_financial_management`
- Supported service: `workday_strategic_sourcing`
- Supported service: `workflowmax`
- Supported service: `workramp`
- Supported service: `xray`
- Supported service: `xsolla`
- Supported service: `yahoo_dsp`
- Supported service: `yahoo_search_ads_yahoo_japan`
- Supported service: `yotpo`
- Supported service: `zoho_books`
- Supported service: `zoho_desk`
- Supported service: `zoom`

New connector config fields supported:
- Added field `fivetran_connector.config.client_host` for services: `ceridian_dayforce`.
- Added field `fivetran_connector.config.report_configs` for services: `yahoo_dsp`.
- Added field `fivetran_connector.config.personal_api_token` for services: `monday`.
- Added field `fivetran_connector.config.host_url` for services: `adobe_commerce`.
- Added field `fivetran_connector.config.organization_name` for services: `confluence`.
- Added field `fivetran_connector.config.agent_config_method` for services: `hana_sap_hva_s4_netweaver`, `hana_sap_hva_b1`, `hana_sap_hva_ecc`, `hana_sap_hva_ecc_netweaver`, `hana_sap_hva_s4`.
- Added field `fivetran_connector.config.system_id` for services: `hana_sap_hva_b1`, `hana_sap_hva_ecc`, `hana_sap_hva_ecc_netweaver`, `hana_sap_hva_s4`, `hana_sap_hva_s4_netweaver`.
- Added field `fivetran_connector.config.tenant_url` for services: `ivanti`, `reltio`.
- Added field `fivetran_connector.config.collection_address` for services: `rarible`.
- Added field `fivetran_connector.config.selected_event_types` for services: `salesforce_marketing_cloud`.
- Added field `fivetran_connector.config.customer_api_key` for services: `ukg_pro`.
- Added field `fivetran_connector.config.companies` for services: `business_central`.
- Added field `fivetran_connector.config.partner_user_secret` for services: `expensify`.
- Added field `fivetran_connector.config.sap_source_schema` for services: `hana_sap_hva_ecc_netweaver`, `hana_sap_hva_s4`, `hana_sap_hva_s4_netweaver`, `hana_sap_hva_b1`, `hana_sap_hva_ecc`.
- Added field `fivetran_connector.config.hana_mode` for services: `hana_sap_hva_b1`, `hana_sap_hva_ecc`, `hana_sap_hva_ecc_netweaver`, `hana_sap_hva_s4`, `hana_sap_hva_s4_netweaver`.
- Added field `fivetran_connector.config.token` for services: `mode`, `oracle_moat_analytics`.
- Added field `fivetran_connector.config.email_id` for services: `ordway`.
- Added field `fivetran_connector.config.sync_mode_advertiser` for services: `yahoo_dsp`.
- Added field `fivetran_connector.config.list_of_company_ids` for services: `cj_commission_detail`.
- Added field `fivetran_connector.config.dsv_service_auth` for services: `dsv`.
- Added field `fivetran_connector.config.workspace` for services: `mode`.
- Added field `fivetran_connector.config.project_access_token` for services: `rollbar`.
- Added field `fivetran_connector.config.x_user_email` for services: `workday_strategic_sourcing`.
- Added field `fivetran_connector.config.seats` for services: `yahoo_dsp`.
- Added field `fivetran_connector.config.agreement_grant_token` for services: `economic`.
- Added field `fivetran_connector.config.odbc_sys_ini_path` for services: `hana_sap_hva_ecc_netweaver`, `hana_sap_hva_s4`, `hana_sap_hva_s4_netweaver`, `hana_sap_hva_b1`, `hana_sap_hva_ecc`.
- Added field `fivetran_connector.config.company` for services: `ordway`.
- Added field `fivetran_connector.config.facility_codes` for services: `unicommerce`.
- Added field `fivetran_connector.config.workplace_id` for services: `moloco`.
- Added field `fivetran_connector.config.custom_reports.add_metric_variants` for services: `snapchat_ads`.
- Added field `fivetran_connector.config.app_secret_token` for services: `economic`.
- Added field `fivetran_connector.config.account_access_token` for services: `rollbar`.
- Added field `fivetran_connector.config.hostname` for services: `ukg_pro`.
- Added field `fivetran_connector.config.sync_mode_seat` for services: `yahoo_dsp`.
- Added field `fivetran_connector.config.dsv_subscription_key` for services: `dsv`.
- Added field `fivetran_connector.config.log_on_group` for services: `hana_sap_hva_b1`, `hana_sap_hva_ecc`, `hana_sap_hva_ecc_netweaver`, `hana_sap_hva_s4`, `hana_sap_hva_s4_netweaver`.
- Added field `fivetran_connector.config.snc_name` for services: `hana_sap_hva_ecc_netweaver`, `hana_sap_hva_s4`, `hana_sap_hva_s4_netweaver`, `hana_sap_hva_b1`, `hana_sap_hva_ecc`.
- Added field `fivetran_connector.config.brand_id` for services: `oracle_moat_analytics`.
- Added field `fivetran_connector.config.report_list` for services: `spotify_ads`.
- Added field `fivetran_connector.config.environment_name` for services: `business_central`.
- Added field `fivetran_connector.config.account_type` for services: `freightview`.
- Added field `fivetran_connector.config.snc_library_path` for services: `hana_sap_hva_ecc`, `hana_sap_hva_ecc_netweaver`, `hana_sap_hva_s4`, `hana_sap_hva_s4_netweaver`, `hana_sap_hva_b1`.
- Added field `fivetran_connector.config.service_name` for services: `hana_sap_hva_b1`, `hana_sap_hva_ecc`, `hana_sap_hva_ecc_netweaver`, `hana_sap_hva_s4`, `hana_sap_hva_s4_netweaver`.
- Added field `fivetran_connector.config.ecommerce_stores` for services: `mailchimp`.
- Added field `fivetran_connector.config.audience` for services: `auth0`.
- Added field `fivetran_connector.config.target_host` for services: `d2l_brightspace`.
- Added field `fivetran_connector.config.account_sid` for services: `fone_dynamics`.
- Added field `fivetran_connector.config.snc_partner_name` for services: `hana_sap_hva_ecc`, `hana_sap_hva_ecc_netweaver`, `hana_sap_hva_s4`, `hana_sap_hva_s4_netweaver`, `hana_sap_hva_b1`.
- Added field `fivetran_connector.config.backint_configuration_path` for services: `hana_sap_hva_ecc_netweaver`, `hana_sap_hva_s4`, `hana_sap_hva_s4_netweaver`, `hana_sap_hva_b1`, `hana_sap_hva_ecc`.
- Added field `fivetran_connector.config.advertisers_with_seat` for services: `yahoo_dsp`.
- Added field `fivetran_connector.config.x_api_key` for services: `workday_strategic_sourcing`.
- Added field `fivetran_connector.config.application_id` for services: `algolia`.
- Added field `fivetran_connector.config.partner_user_id` for services: `expensify`.
- Added field `fivetran_connector.config.backint_executable_path` for services: `hana_sap_hva_b1`, `hana_sap_hva_ecc`, `hana_sap_hva_ecc_netweaver`, `hana_sap_hva_s4`, `hana_sap_hva_s4_netweaver`.
- Added field `fivetran_connector.config.odbc_driver_manager_library_path` for services: `hana_sap_hva_s4_netweaver`, `hana_sap_hva_b1`, `hana_sap_hva_ecc`, `hana_sap_hva_ecc_netweaver`, `hana_sap_hva_s4`.
- Added field `fivetran_connector.config.user_token` for services: `konnect_insights`.
- Added field `fivetran_connector.config.report_keys` for services: `rakutenadvertising`.
- Added field `fivetran_connector.config.client_namespace` for services: `ceridian_dayforce`.
- Added field `fivetran_connector.config.blockchain` for services: `rarible`.
- Added field `fivetran_connector.config.x_user_token` for services: `workday_strategic_sourcing`.
- Added field `fivetran_connector.config.host_name` for services: `coassemble`.
- Added field `fivetran_connector.config.hana_backup_password` for services: `hana_sap_hva_ecc`, `hana_sap_hva_ecc_netweaver`, `hana_sap_hva_s4`, `hana_sap_hva_s4_netweaver`, `hana_sap_hva_b1`.
- Added field `fivetran_connector.config.account_token` for services: `konnect_insights`.

## [1.1.10](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.9...v1.1.10)

Hot-fix:
- Fixed import issues for connector, user and connector_schema_config resources.

## [1.1.9](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.8...v1.1.9)

Hot-fix:
- [Race conditions issue](https://github.com/fivetran/terraform-provider-fivetran/issues/241)

## [1.1.8](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.7...v1.1.8)

Hot-fixes for issues:
- [Concurrency issue](https://github.com/fivetran/terraform-provider-fivetran/issues/241)
- [Connector schedule sync_frequesncy issue](https://github.com/fivetran/terraform-provider-fivetran/issues/243)

## [1.1.7](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.6...v1.1.7)

- Resource `fivetran_external_logging` fields support:
    - Added field `fivetran_external_logging.config.project_id`.
- Deprecated data sources `fivetran_metadata_schemas`, `fivetran_metadata_tables`, `fivetran_metadata_columns` removed.

## [1.1.6](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.5...v1.1.6)

## Updated
- Internal refactoring (we are migrating from Terraform SDK to Terraform Plugin Framework)

## Added
- Following new `fivetran_connector.config` fields support:
    - Added field `fivetran_connector.config.business_accounts` for services: `reddit_ads`.
    - Added field `fivetran_connector.config.region_api_url` for services: `amazon_attribution`.
    - Added field `fivetran_connector.config.custom_payloads` for services: `google_cloud_function`, `aws_lambda`, `azure_function`.
    - Added field `fivetran_connector.config.reports.time_aggregation_granularity` for services: `google_analytics_4`.
    - Added field `fivetran_connector.config.refresh_token` for services: `ironsource`.
    - Added field `fivetran_connector.config.academy_id` for services: `workramp`.
    - Added field `fivetran_connector.config.api_environment` for services: `afterpay`.
    - Added field `fivetran_connector.config.region_token_url` for services: `amazon_attribution`.
    - Added field `fivetran_connector.config.region_auth_url` for services: `amazon_attribution`.
    - Added field `fivetran_connector.config.database_name` for services: `firebase`.
    - Added field `fivetran_connector.config.connection_name` for services: `appsflyer`.
    - Added field `fivetran_connector.config.server` for services: `castor_edc`.
    - Added field `fivetran_connector.config.auth_code` for services: `happyfox`.
- Connector `fivetran_connector.auth` fields support:
    - Added field `fivetran_connector.config.client_access.user_agent` for services: `google_ads`.
    - Added field `fivetran_connector.config.client_access.developer_token` for services: `google_ads`.

## [1.1.5](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.4...v1.1.5)

## Fixed 
- Issue with `fivetran_connector_schema_config` resource when column isn't excluded from schema.

## [1.1.4](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.3...v1.1.4)

## Added
- New datasource `fivetran_group_ssh_key` that provides public key from SSH key pair associated with the group.
- New datasource `fivetran_group_service_account` that provides Fivetran service account associated with the group.
- Connector `fivetran_connector.auth` fields support:
    - Added field `fivetran_connector.auth.custom_field_ids`.
    - Added field `fivetran_connector.auth.previous_refresh_token`.
    - Added field `fivetran_connector.auth.user_access_token`.
    - Added field `fivetran_connector.auth.consumer_secret`.
    - Added field `fivetran_connector.auth.consumer_key`.
    - Added field `fivetran_connector.auth.oauth_token`.
    - Added field `fivetran_connector.auth.oauth_token_secret`.
    - Added field `fivetran_connector.auth.role_arn`.
    - Added field `fivetran_connector.auth.aws_access_key`.
    - Added field `fivetran_connector.auth.aws_secret_key`.
    - Added field `fivetran_connector.auth.client_id`.
    - Added field `fivetran_connector.auth.key_id`.
    - Added field `fivetran_connector.auth.team_id`.
    - Added field `fivetran_connector.auth.client_secret`.
- Resource `fivetran_destination` updates:
    - Added field `fivetran_destination.config.workspace_name` for OneLake.
    - Added field `fivetran_destination.config.lakehouse_name` for OneLake.
- Connector services supported:
    - Supported service: `calabrio`
    - Supported service: `float`
    - Supported service: `globalmeet`
    - Supported service: `linear`
    - Supported service: `power_reviews_enterprise`
    - Supported service: `smartwaiver`
    - Supported service: `uppromote`
    - Supported service: `zenefits`

## [1.1.3](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.2...1.1.3)

## Fixed
- Issue `Invalid Provider Server Combination`.

## [1.1.2](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.1...v1.1.2)

## Fixed
- Issue with `fivetran_connector_schema_config` resource when table `sync_mode` field doesn't affect upstream. 

## Added
New connector service types supported:
- Supported service: `15five`
- Supported service: `appcues`
- Supported service: `attentive`
- Supported service: `awin`
- Supported service: `ballotready`
- Supported service: `brevo`
- Supported service: `buzzsprout`
- Supported service: `canny`
- Supported service: `care_quality_commission`
- Supported service: `circleci`
- Supported service: `customerio`
- Supported service: `dbt_cloud`
- Supported service: `deputy`
- Supported service: `flexport`
- Supported service: `forj_community`
- Supported service: `hopin`
- Supported service: `insightly`
- Supported service: `integral_ad_science`
- Supported service: `justcall`
- Supported service: `katana`
- Supported service: `launchdarkly`
- Supported service: `looker_source`
- Supported service: `loop`
- Supported service: `loopio`
- Supported service: `mention`
- Supported service: `mixmax`
- Supported service: `mountain`
- Supported service: `namely`
- Supported service: `navan`
- Supported service: `ometria`
- Supported service: `pagerduty`
- Supported service: `partnerstack_vendor`
- Supported service: `playvox`
- Supported service: `revel`
- Supported service: `rippling`
- Supported service: `security_journey`
- Supported service: `skilljar`
- Supported service: `smadex`
- Supported service: `stylight`
- Supported service: `toggl_track`
- Supported service: `trisolute`
- Supported service: `zoho_campaigns`

New connector config fields supported:
- Added field `fivetran_connector.config.limit_for_api_calls_to_external_activities_endpoint` for services: `pardot`.
- Added field `fivetran_connector.config.is_external_activities_endpoint_selected` for services: `pardot`.
- Added field `fivetran_connector.config.distributed_connector_cluster_size` for services: `cosmos`.
- Added field `fivetran_connector.config.custom_reports.granularity` for services: `snapchat_ads`.
- Added field `fivetran_connector.config.custom_reports.breakdown` for services: `snapchat_ads`.
- Added field `fivetran_connector.config.custom_reports.dimension` for services: `snapchat_ads`.
- Added field `fivetran_connector.config.custom_reports.sk_ad_metrics_fields` for services: `snapchat_ads`.
- Added field `fivetran_connector.config.custom_reports.breakout` for services: `snapchat_ads`.
- Added field `fivetran_connector.config.partner_code` for services: `care_quality_commission`.
- Added field `fivetran_connector.config.reports.filter_type` for services: `google_analytics_4`.
- Added field `fivetran_connector.config.app_key` for services: `loopio`.
- Added field `fivetran_connector.config.enable_data_extensions_syncing` for services: `salesforce_marketing_cloud`.
- Added field `fivetran_connector.config.reports.rollback_window` for services: `google_analytics_4`.
- Added field `fivetran_connector.config.api_utilization_percentage` for services: `kustomer`.
- Added field `fivetran_connector.config.api_key:api_secret` for services: `revel`.
- Added field `fivetran_connector.config.custom_reports.base_metrics_fields` for services: `snapchat_ads`.
- Added field `fivetran_connector.config.tenant` for services: `workday_hcm`.
- Added field `fivetran_connector.config.enable_distributed_connector_mode` for services: `cosmos`.


## [1.1.1](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.1.0...v1.1.1)

## Added
- Supports setting connector synchronization every minute. Added possible value 1 for the field `fivetran_connector_schedule.sync_frequency`. 
- New resource `fivetran_connector_certificates` that allows to manage the list of certificates approved for connector.
- New resource `fivetran_connector_fingerprints` that allows to manage the list of SSH fingerprints approved for connector.
- New resource `fivetran_destination_certificates` that allows to manage the list of certificates approved for destination.
- New resource `fivetran_destination_fingerprints` that allows to manage the list of SSH fingerprints approved for destination.
- New data source `fivetran_connector_certificates` that allows to retrieve the list of certificates approved for connector.
- New data source `fivetran_connector_fingerprints` that allows to retrieve the list of SSH fingerprints approved for connector.
- New data source `fivetran_destination_certificates` that allows to retrieve the list of certificates approved for destination.
- New data source `fivetran_destination_fingerprints` that allows to retrieve the list of SSH fingerprints approved for destination.
- New resource `fivetran_team` that allows to manage Teams.
- New resource `fivetran_team_connector_membership` that allows to manage Team Management Connector memberships.
- New resource `fivetran_team_group_membership` that allows to manage Team Management Group memberships.
- New resource `fivetran_team_user_membership` that allows to manage Team Management User memberships.
- New data source `fivetran_team` that allows to retrieve details of the existing team for a given identifier.
- New data source `fivetran_teams` that allows to retrieve the list of existing teams available for the current account.
- New data source `fivetran_team_connector_memberships` that allows to retrieve the list of existing connector memberships available for team.
- New data source `fivetran_team_group_memberships` that allows to retrieve the list of existing group memberships available for team.
- New data source `fivetran_team_user_memberships` that allows to retrieve the list of existing user memberships available for team.
- Resource `fivetran_connector` updates:
    - Added field `fivetran_connector.config.company_request_token` for services: `concur`.
    - Added field `fivetran_connector.config.company_uuid` for services: `concur`.
    - Added field `fivetran_connector.config.client` for services: `sap_hana_db`.
    - Added field `fivetran_connector.config.sysnr` for services: `sap_hana_db`.
    - Added field `fivetran_connector.config.pat_name` for services: `tableau_source`.
    - Added field `fivetran_connector.config.server_address` for services: `tableau_source`.
    - Added field `fivetran_connector.config.pat_secret` for services: `tableau_source`.

## [1.1.0](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.0.2...v1.1.0)

## Updated
- Reworked `fivetran_dbt_tranformation` resource: dbt_model_name and dbt_project_id are now used for resource creation instead of dbt_model_id
- Resource `fivetran_dbt_project` updated: it now checks if project was created and initialized correctly. Resource considered as succesfully created only in case if project received `READY` status in upstream. 

## Added
- New resource `fivetran_webhook` that allows to manage Webhooks.
- New data source `fivetran_webhook` that allows to retrieve details of the existing webhook for a given identifier.
- New data source `fivetran_webhooks` that allows to retrieve the list of existing webhooks available for the current account.
- Connector `fivetran_connector.config` fields support:
    - Added field `fivetran_connector.config.custom_field_ids` for services: `double_click_publishers`.
    - Added field `fivetran_connector.config.connecting_user_email` for services: `financial_force`, `salesforce`, `salesforce_sandbox`.
    - Added field `fivetran_connector.config.abs_connection_method` for services: `adobe_analytics_data_feed`.
    - Added field `fivetran_connector.config.abs_public_key` for services: `adobe_analytics_data_feed`.
    - Added field `fivetran_connector.config.abs_host_ip` for services: `adobe_analytics_data_feed`.
    - Added field `fivetran_connector.config.client_key` for services: `appfigures`.
    - Added field `fivetran_connector.config.signer_public_key` for services: `azure_blob_storage`, `s3`, `sftp`.
    - Added field `fivetran_connector.config.enable_archive_log_only` for services: `sql_server_hva`.
    - Added field `fivetran_connector.config.archive_log_path` for services: `sql_server_hva`.
    - Added field `fivetran_connector.config.webhook_key` for services: `xero`.
    - Added field `fivetran_connector.config.abs_host_user` for services: `adobe_analytics_data_feed`.
    - Added field `fivetran_connector.config.sandbox_account` for services: `gocardless`.
    - Added field `fivetran_connector.config.social_data_sync_timeframe` for services: `linkedin_company_pages`.
    - Added field `fivetran_connector.config.are_soap_credentials_provided` for services: `marketo`.
    - Added field `fivetran_connector.config.accounts_reddit_ads` for services: `reddit_ads`.
    - Added field `fivetran_connector.config.personal_access_token` for services: `harvest`.
    - Added field `fivetran_connector.config.custom_events` for services: `iterable`.
    - Added field `fivetran_connector.config.archive_log_format` for services: `sql_server_hva`.
    - Added field `fivetran_connector.config.base_currency` for services: `open_exchange_rates`.
    - Added field `fivetran_connector.config.abs_container_address` for services: `adobe_analytics_data_feed`.
    - Added field `fivetran_connector.config.api_id` for services: `aircall`.
    - Added field `fivetran_connector.config.connecting_user` for services: `financial_force`, `salesforce`, `salesforce_sandbox`.
    - Added field `fivetran_connector.config.custom_event_sync_mode` for services: `iterable`.
    - Added field `fivetran_connector.config.events` for services: `iterable`.

- New resource `fivetran_external_logging` that allows to manage Log Services.
- New data source `fivetran_metadata_schemas` that allows to retrieve schema-level metadata for an existing connector within your Fivetran account.
- New data source `fivetran_metadata_tables` that allows to retrieve table-level metadata for an existing connector within your Fivetran account.
- New data source `fivetran_metadata_columns` that allows to retrieve column-level metadata for an existing connector within your Fivetran account.
- New data source `fivetran_roles` that allows to retrieve a list of all predefined and custom roles within your Fivetran account

## [1.0.2](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.0.1...v1.0.2)

## Fixed 
- Issue with `connector_schema_config` resource: provider crashes with nil pointer error.

## Added
- New resource `fivetran_dbt_project` that allows to manage dbt Project.
- New data source `fivetran_dbt_projects` that allows to retrieve list of dbt Projects for your account.
- New data source `fivetran_dbt_project` that allows to retrieve dbt Project details.
- New data source `fivetran_dbt_models` that allows to retrieve dbt Models list for specified dbt Project.

## [1.0.1](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.0.0...v1.0.1)

## Added
- New resource `fivetran_dbt_transformation` that allows to manage dbt Transfomrations.
- New data source `fivetran_dbt_transformation` that allows to retrieve dbt Transfomration.

## Fixed 
Resource `fivetran_connector_schema_config` issue with table `sync_mode`:
- Non-empty `sync_mode` value for table causes non-empty plan after each apply

## [1.0.0](https://github.com/fivetran/terraform-provider-fivetran/compare/v1.0.0-pre...v1.0.0)

## Fixed
- Issue with rate limits: now rate limit exceeded error will be automatically handled with retry after back-off period

## [1.0.0-pre](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.7.3...v1.0.0-pre) 

## Fixed
- Resource `fivetran_connector` issue: auth values not applied.

## Added
Supported custom timeouts for the following operations:
- Resource `fivetran_connector`: Create (default: 30 minutes)
- Resource `fivetran_connector`: Update (default: 30 minutes)
- Resource `fivetran_destination`: Create (default: 30 minutes)
- Resource `fivetran_destination`: Update (default: 30 minutes)
- Resource `fivetran_connector_schema_config`: Create (default: 2 hours)
- Resource `fivetran_connector_schema_config`: Read   (default: 2 hours)
- Resource `fivetran_connector_schema_config`: Update (default: 2 hours)

Connector config fields support by Open API schema:
- Added field `fivetran_connector.config.account_name` for services: `talkdesk`.
- Added field `fivetran_connector.config.custom_reports.aggregate` for services: `tiktok_ads`.
- Added field `fivetran_connector.config.blob_sas_url` for services: `webhooks`.
- Added field `fivetran_connector.config.workspace_schema` for services: `snowflake_db`.
- Added field `fivetran_connector.config.keystore` for services: `aws_msk`.
- Added field `fivetran_connector.config.key_password` for services: `aws_msk`.
- Added field `fivetran_connector.config.report_timezone` for services: `criteo`.
- Added field `fivetran_connector.config.reports.aggregation` for services: `google_search_console`.
- Added field `fivetran_connector.config.sender_id` for services: `sage_intacct`.
- Added field `fivetran_connector.config.enable_tde` for services: `sql_server_hva`.
- Added field `fivetran_connector.config.custom_reports.report_type` for services: `tiktok_ads`.
- Added field `fivetran_connector.config.sasl_mechanism` for services: `apache_kafka`.
- Added field `fivetran_connector.config.custom_tables.level` for services: `facebook_ads`.
- Added field `fivetran_connector.config.packing_mode` for services: `firebase`, `mongo`, `mongo_sharded`.
- Added field `fivetran_connector.config.reports.segment_ids` for services: `google_analytics`.
- Added field `fivetran_connector.config.service_account_email` for services: `google_cloud_function`.
- Added field `fivetran_connector.config.phone_number` for services: `itunes_connect`.
- Added field `fivetran_connector.config.tde_certificate_name` for services: `sql_server_hva`.
- Added field `fivetran_connector.config.use_service_account` for services: `bigquery_db`.
- Added field `fivetran_connector.config.sync_pull_api` for services: `appsflyer`.
- Added field `fivetran_connector.config.instance_number` for services: `oracle_sap_hva_netweaver`.
- Added field `fivetran_connector.config.show_records_with_no_metrics` for services: `apple_search_ads`.
- Added field `fivetran_connector.config.advertisers_sync_mode` for services: `google_search_ads_360`.
- Added field `fivetran_connector.config.ad_analytics` for services: `linkedin_ads`.
- Added field `fivetran_connector.config.refresh_token_expires_at` for services: `pinterest_ads`.
- Added field `fivetran_connector.config.webhook_url` for services: `pipedrive`, `segment`.
- Added field `fivetran_connector.config.api_requests_per_minute` for services: `qualtrics`.
- Added field `fivetran_connector.config.sync_multiple_accounts` for services: `reddit_ads`.
- Added field `fivetran_connector.config.access_type` for services: `share_point`.
- Added field `fivetran_connector.config.forecast_id` for services: `clari`.
- Added field `fivetran_connector.config.token_authenticated_container` for services: `cosmos`.
- Added field `fivetran_connector.config.accounts_sync_mode` for services: `google_search_ads_360`.
- Added field `fivetran_connector.config.reports.attributes` for services: `google_search_ads_360`.
- Added field `fivetran_connector.config.table_name` for services: `airtable`.
- Added field `fivetran_connector.config.asb_ip` for services: `azure_service_bus`.
- Added field `fivetran_connector.config.token_id` for services: `chargedesk`, `mux`.
- Added field `fivetran_connector.config.account_sync_mode` for services: `itunes_connect`.
- Added field `fivetran_connector.config.salesforce_security_token` for services: `pardot`.
- Added field `fivetran_connector.config.is_private_link_required` for services: `aws_lambda`.
- Added field `fivetran_connector.config.app_id` for services: `open_exchange_rates`.
- Added field `fivetran_connector.config.enable_exports` for services: `braze`.
- Added field `fivetran_connector.config.sasl_scram256_secret` for services: `apache_kafka`.
- Added field `fivetran_connector.config.store_hash` for services: `big_commerce`.
- Added field `fivetran_connector.config.business_id` for services: `birdeye`.
- Added field `fivetran_connector.config.reports.filter_field_name` for services: `google_analytics_4`.
- Added field `fivetran_connector.config.service_account` for services: `google_drive`.
- Added field `fivetran_connector.config.subscription` for services: `retailnext`.
- Added field `fivetran_connector.config.support_connected_accounts_sync` for services: `stripe`, `stripe_test`.
- Added field `fivetran_connector.config.api_secret_key` for services: `alchemer`.
- Added field `fivetran_connector.config.enriched_export` for services: `optimizely`.
- Added field `fivetran_connector.config.reports.filter_value` for services: `google_analytics_4`.
- Added field `fivetran_connector.config.pgp_pass_phrase` for services: `azure_blob_storage`, `s3`, `sftp`.
- Added field `fivetran_connector.config.workspace_same_as_source` for services: `bigquery_db`.
- Added field `fivetran_connector.config.ad_unit_view` for services: `double_click_publishers`.
- Added field `fivetran_connector.config.folder` for services: `dropbox`.
- Added field `fivetran_connector.config.use_template_labels` for services: `mandrill`.
- Added field `fivetran_connector.config.pem_private_key` for services: `apple_search_ads`.
- Added field `fivetran_connector.config.sender_password` for services: `sage_intacct`.
- Added field `fivetran_connector.config.tde_private_key` for services: `sql_server_hva`.
- Added field `fivetran_connector.config.sasl_plain_key` for services: `apache_kafka`.
- Added field `fivetran_connector.config.template_labels` for services: `mandrill`.
- Added field `fivetran_connector.config.tenant_id` for services: `azure_sql_db`, `azure_sql_managed_db`.
- Added field `fivetran_connector.config.sap_schema` for services: `db2i_hva`.
- Added field `fivetran_connector.config.reports_linkedin_ads` for services: `linkedin_ads`.
- Added field `fivetran_connector.config.login` for services: `the_trade_desk`.
- Added field `fivetran_connector.config.attribution_window_size` for services: `tiktok_ads`.
- Added field `fivetran_connector.config.custom_reports.metrics` for services: `tiktok_ads`.
- Added field `fivetran_connector.config.app_ids_appsflyer` for services: `appsflyer`.
- Added field `fivetran_connector.config.schema_registry_credentials_source` for services: `apache_kafka`, `aws_msk`, `confluent_cloud`.
- Added field `fivetran_connector.config.custom_reports.dimensions` for services: `tiktok_ads`.
- Added field `fivetran_connector.config.base_id` for services: `airtable`.
- Added field `fivetran_connector.config.rollback_window_size` for services: `bingads`.
- Added field `fivetran_connector.config.base_domain` for services: `freshteam`.
- Added field `fivetran_connector.config.rest_api_limit` for services: `pardot`.
- Added field `fivetran_connector.config.survey_ids` for services: `qualaroo`.
- Added field `fivetran_connector.config.webhook_endpoint` for services: `appsflyer`.
- Added field `fivetran_connector.config.bearer_token` for services: `freshchat`, `orbit`, `productboard`, `ada`.
- Added field `fivetran_connector.config.service_account_key` for services: `firebase`.
- Added field `fivetran_connector.config.config_repository_url` for services: `snowplow`.
- Added field `fivetran_connector.config.line_separator` for services: `gcs`, `google_drive`, `box`, `dropbox`, `email`, `ftp`, `share_point`, `azure_blob_storage`, `kinesis`, `s3`, `sftp`.
- Added field `fivetran_connector.config.custom_tables.use_unified_attribution_setting` for services: `facebook_ads`.
- Added field `fivetran_connector.config.admin_api_key` for services: `splitio`.
- Added field `fivetran_connector.config.sasl_plain_secret` for services: `apache_kafka`.
- Added field `fivetran_connector.config.app_specific_password` for services: `itunes_connect`.
- Added field `fivetran_connector.config.use_customer_bucket` for services: `appsflyer`.
- Added field `fivetran_connector.config.use_pgp_encryption_options` for services: `sftp`, `azure_blob_storage`, `s3`.
- Added field `fivetran_connector.config.resource_token` for services: `cosmos`.
- Added field `fivetran_connector.config.application_key` for services: `dear`.
- Added field `fivetran_connector.config.reports.search_types` for services: `google_search_console`.
- Added field `fivetran_connector.config.s3_bucket` for services: `webhooks`.
- Added field `fivetran_connector.config.sasl_scram512_key` for services: `apache_kafka`, `aws_msk`.
- Added field `fivetran_connector.config.abs_prefix` for services: `braze`.
- Added field `fivetran_connector.config.tde_password` for services: `sql_server_hva`.
- Added field `fivetran_connector.config.site_address` for services: `teamwork`.
- Added field `fivetran_connector.config.sftp_public_key` for services: `adobe_analytics_data_feed`.
- Added field `fivetran_connector.config.client_cert` for services: `apache_kafka`, `heroku_kafka`.
- Added field `fivetran_connector.config.sasl_scram256_key` for services: `apache_kafka`.
- Added field `fivetran_connector.config.sasl_scram512_secret` for services: `apache_kafka`, `aws_msk`.
- Added field `fivetran_connector.config.schema_registry_key` for services: `apache_kafka`, `aws_msk`, `azure_service_bus`, `confluent_cloud`.
- Added field `fivetran_connector.config.pgp_secret_key` for services: `azure_blob_storage`, `s3`, `sftp`.
- Added field `fivetran_connector.config.s3_export_role_arn` for services: `braze`.
- Added field `fivetran_connector.config.filter` for services: `google_analytics`.
- Added field `fivetran_connector.config.ws_certificate` for services: `adp_workforce_now`.
- Added field `fivetran_connector.config.trusted_cert` for services: `apache_kafka`, `heroku_kafka`.
- Added field `fivetran_connector.config.data_set_name` for services: `bigquery_db`.
- Added field `fivetran_connector.config.token_authenticated_database` for services: `cosmos`.
- Added field `fivetran_connector.config.token_secret_key` for services: `mux`.
- Added field `fivetran_connector.config.business_unit_id` for services: `pardot`.
- Added field `fivetran_connector.config.custom_reports.table_name` for services: `tiktok_ads`.
- Added field `fivetran_connector.config.content_owner_id` for services: `youtube_analytics`.
- Added field `fivetran_connector.config.is_vendor` for services: `amazon_selling_partner`.
- Added field `fivetran_connector.config.report_format_type` for services: `workday`.
- Added field `fivetran_connector.config.keystore_password` for services: `aws_msk`.
- Added field `fivetran_connector.config.team_id` for services: `asana`.
- Added field `fivetran_connector.config.host_ip` for services: `azure_blob_storage`, `azure_service_bus`.
- Added field `fivetran_connector.config.namespace` for services: `azure_service_bus`.
- Added field `fivetran_connector.config.s3_export_folder` for services: `braze`.
- Added field `fivetran_connector.config.trust_store_type` for services: `heroku_kafka`.
- Added field `fivetran_connector.config.custom_reports` for services: `tiktok_ads`, `reddit_ads`.
- Added field `fivetran_connector.config.schema_registry_secret` for services: `apache_kafka`, `aws_msk`, `azure_service_bus`, `confluent_cloud`.
- Added field `fivetran_connector.config.sync_formula_fields` for services: `financial_force`, `salesforce`, `salesforce_sandbox`.
- Added field `fivetran_connector.config.site_name` for services: `microsoft_lists`.
- Added field `fivetran_connector.config.folder_path` for services: `one_drive`.
- Added field `fivetran_connector.config.is_sailthru_connect_enabled` for services: `sailthru`.
- Added field `fivetran_connector.config.is_custom_api_credentials` for services: `twitter_ads`.
- Added field `fivetran_connector.config.sync_metadata` for services: `facebook_ads`.
- Added field `fivetran_connector.config.is_auth2_enabled` for services: `apple_search_ads`.
- Added field `fivetran_connector.config.workspace_name` for services: `bigquery_db`, `snowflake_db`.
- Added field `fivetran_connector.config.currency` for services: `criteo`.
- Added field `fivetran_connector.config.log_journal` for services: `db2i_hva`.
- Added field `fivetran_connector.config.conversation_webhook_url` for services: `helpscout`.
- Added field `fivetran_connector.config.s3path` for services: `sailthru`.
- Added field `fivetran_connector.config.adobe_analytics_configurations.table` for services: `adobe_analytics`.
- Added field `fivetran_connector.config.container_address` for services: `azure_blob_storage`.
- Added field `fivetran_connector.config.host_user` for services: `azure_service_bus`, `azure_blob_storage`.
- Added field `fivetran_connector.config.key_store_type` for services: `heroku_kafka`.
- Added field `fivetran_connector.config.rfc_library_path` for services: `oracle_sap_hva_netweaver`.
- Added field `fivetran_connector.config.enable_enrichments` for services: `snowplow`.
- Added field `fivetran_connector.config.json_delivery_mode` for services: `ftp`, `google_drive`, `kinesis`, `sftp`, `share_point`, `azure_blob_storage`, `box`, `dropbox`, `email`, `gcs`, `s3`.
- Added field `fivetran_connector.config.encoded_public_key` for services: `apple_search_ads`.
- Added field `fivetran_connector.config.has_manage_permissions` for services: `azure_service_bus`.
- Added field `fivetran_connector.config.access_key_secret` for services: `s3`.
- Added field `fivetran_connector.config.instance_url` for services: `sap_business_by_design`.
- Added field `fivetran_connector.config.api_usage` for services: `zendesk`.
- Added field `fivetran_connector.config.client_cert_key` for services: `heroku_kafka`, `apache_kafka`.
- Added field `fivetran_connector.config.truststore` for services: `aws_msk`.
- Added field `fivetran_connector.config.auth_method` for services: `azure_sql_db`, `azure_sql_managed_db`, `webhooks`.
- Added field `fivetran_connector.config.list_sync_mode` for services: `google_analytics_4_export`.
- Added field `fivetran_connector.config.s3_role_arn` for services: `adjust`, `webhooks`.
- Added field `fivetran_connector.config.query_param_value` for services: `alchemer`, `birdeye`.
- Added field `fivetran_connector.config.log_journal_schema` for services: `db2i_hva`.
- Added field `fivetran_connector.config.company_key` for services: `khoros_care`.
- Added field `fivetran_connector.config.word_press_site_id_or_woocommerce_domain_name` for services: `woocommerce`.
- Added field `fivetran_connector.config.subscriber_name` for services: `azure_service_bus`.
- Added field `fivetran_connector.config.use_workspace` for services: `bigquery_db`, `snowflake_db`.
- Added field `fivetran_connector.config.s3_export_bucket` for services: `braze`.
- Added field `fivetran_connector.config.tde_certificate` for services: `sql_server_hva`.
- Added field `fivetran_connector.config.attribution_window` for services: `amazon_ads`.

## [0.7.3](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.7.2...v0.7.3) 

## Fixed
- State migration issue when switching on v0.7.2 from earlier versions:
    - Previously created configurations now can be upgraded to v0.7.3 directly
    - Newly created configurations with v0.7.2 could be also upgraded to v0.7.3

## [0.7.2](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.7.2-pre...v0.7.2) 

## Fixed
- Issue with drifting changes for `fivetran_connector.config.list_strategy` field
- Issue with re-creation of connectors that are using `destination_schema.prefix` field
- Supported config fields for CosmosDB and Snowflake DB connectors
- Supported missing fields for S3 source connector
- Supported `replica_id` in connector config for MySQL connectors
- Supported `short_code`, `site_id` and `customer_list_id` fields for Salesforce Commerce Cloud

## [0.7.2-pre](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.7.1...v0.7.2-pre)

## Added
- New `fivetran_connector_schedule` resource introduced
- `fivetran_destination.config.fivetran_role_arn` missing field added
- `fivetran_destination.config.prefix_path` missing field added
- `fivetran_destination.config.region` missing field added

## Fixed
- Run setup tests in update resource only if `run_setup_tests` = true is set
- Issue with drifting changes for `fivetran_connector.config.list_strategy` field
- Issue with re-creation of connectors that are using `destination_schema.prefix` field
- Supported config fields for CosmosDB and Snowflake DB connectors

## Breaking changes
- Resource `fivetran_connector` updated
    - Field `fivetran_connector.sync_frequency` moved to `fivetran_connector_schedule` resource
    - Field `fivetran_connector.paused` moved to `fivetran_connector_schedule` resource
    - Field `fivetran_connector.pause_after_trial` moved to `fivetran_connector_schedule` resource
    - Field `fivetran_connector.daily_sync_time` moved to `fivetran_connector_schedule` resource
    - Field `fivetran_connector.schedule_type` moved to `fivetran_connector_schedule` resource
    - Readonly field `fivetran_connector.status` removed
    - Readonly field `fivetran_connector.succeeded_at` removed
    - Readonly field `fivetran_connector.failed_at` removed
    - Readonly field `fivetran_connector.service_version` removed

## [0.7.1](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.7.0...v0.7.1)

Release identical to v0.6.19;

## [0.7.0](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.19...v0.7.0)

Release reverted due to unexpected issues; 

## [0.6.19](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.18...v0.6.19)

## Added
- `fivetran_connector.config.primary_keys` field support

## [0.6.18](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.17...v0.6.18)

## Added
- `fivetran_connector.config.support_nested_columns` field support
- `fivetran_connector.config.csv_definition` field support
- `fivetran_connector.config.export_storage_type` field support

## [0.6.17](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.16...v0.6.17)

## Added
- `fivetran_connector.config.company_id` field support
- `fivetran_connector.config.login_password` field support
- `fivetran_connector.config.environment` field support
- `fivetran_connector.config.properties` field support
- `fivetran_connector.config.is_public` bool field support
- `fivetran_connector.config.empty_header` bool field support
- `fivetran_connector.config.list_strategy` string field support

## [0.6.16](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.15...v0.6.16)

## Added
- `fivetran_connector.config.group_name` field support

## Fixed
- Issue with `fivetran_connector.config.packed_mode_tables` order
- All collections transformed into sets to avoid drifting changes caused by elements order.
- E2E tests updated 

## [0.6.15](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.14...v0.6.15)

## Added
- `fivetran_connector.config.is_single_table_mode` field support

## [0.6.14](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.13...v0.6.14)

## Added
- `fivetran_connector.config.domain_host_name` field support
- `fivetran_connector.config.access_key` field support
- `fivetran_connector.config.client_name` field support
- `fivetran_connector.config.domain_type` field support
- `fivetran_connector.config.connection_method` field support

## [0.6.13](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.12...v0.6.13)

## Added
- `fivetran_connector.config.packed_mode_tables` field support
- `fivetran_connector.config.organization` field support

## [0.6.12](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.11...v0.6.12)

## Added support for HVA connectors
- `fivetran_connector.config.pdb_name` missing field added
- `fivetran_connector.config.agent_host` missing field added
- `fivetran_connector.config.agent_port` missing field added
- `fivetran_connector.config.agent_user` missing field added
- `fivetran_connector.config.agent_password` missing field added
- `fivetran_connector.config.agent_public_cert` missing field added
- `fivetran_connector.config.agent_ora_home` missing field added
- `fivetran_connector.config.tns` missing field added
- `fivetran_connector.config.use_oracle_rac` missing field added
- `fivetran_connector.config.asm_option` missing field added
- `fivetran_connector.config.asm_user` missing field added
- `fivetran_connector.config.asm_password` missing field added
- `fivetran_connector.config.asm_oracle_home` missing field added
- `fivetran_connector.config.asm_tns` missing field added
- `fivetran_connector.config.sap_user` missing field added

## Fixed
- Issue with `fivetran_user.picture`: unable to set value to `null`
- Issue with `fivetran_user.phone`: unable to set value to `null`

## [0.6.11](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.10...v0.6.11)

## Added
- `fivetran_connector.config.sync_method` missing field added
- `fivetran_connector.config.is_account_level_connector` missing field added

## [0.6.10](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.9...v0.6.10)

## Fixed
- Issue: `fivetran_connector.config.pattern` was always set even if it doesn't have value

## Added
- `fivetran_connector.config.is_keypair` missing field added
- `fivetran_connector.config.share_url` missing field added
- `fivetran_connector.config.secrets_list` missing field added

## [0.6.9](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.8...v0.6.9)

## Fixed
- Issue: `fivetran_connector_schema_config` when updating an existing resource
- Issue: `connector_resource.config.use_api_keys` field type handling fixed
- Issue: `connector_resource.config.is_secure` field type handling fixed

## Added
- `fivetran_destination.config.catalog` missing field added

## Updated
- `connector_resource.config` is optional. Connector resource now can be created with empty config

## [0.6.8](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.7...v0.6.8)

## Fixed
- Issue: Unable to create `fivetran_connector_schema_config` resource for newly created connector. 
- Issue: `import` command fails on resource `fivetran_connector` with `Error: Plugin did not respond`.

## [0.6.7](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.6...v0.6.7)

## Fixed
- Make `fivetran_destination.run_setup_tests` optional with default value `false`

## [0.6.6](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.5...v0.6.6)

## Fixed
- Issue with plugin crash on `fivetran_destination` resource import

## [0.6.5](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.4...v0.6.5)

## Fixed
- Fixed reading `destination_resource.config.is_private_key_encrypted` field
- Fixed updating `daily_sync_time` field

## [0.6.4](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.3...v0.6.4)

## Added
- `destination_resource.config.role` missing field added (Snowflake)
- `destination_resource.config.is_private_key_encrypted` missing field added (Snowflake)
- `destination_resource.config.passphrase` missing field added (Snowflake)
- Documentation for `daily_sync_time` field added 

## [0.6.3](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.3...v0.6.2)

## Fixed 
- Importing resource `fivetran_connector_schema_config` issue 

## [0.6.2](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.2...v0.6.1)

## Fixed
- Issue with `daily_sync_time` when `sync_frequency` is set to 1440 

## Added
- Resource `fivetran_connector_schema_config` now supports `table.sync_mode`

## [0.6.1](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.1...v0.6.0)

## Fixed
- Added missing `destination_resource.public_key` readonly field
- Added missing `destination_resource.private_key` field
- Issue with `data_set_location` field when configuring `big_query` destination

## [0.6.0](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.6.0...v0.5.4)

## Added
- New resource `fivetran_connector_schema_config` added

## [0.5.4](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.5.4...v0.5.3) - 2022-07-20

## Fixed
- Added missing `connector_resource.config.token_key` field.
- Added missing `connector_resource.config.token_secret` field.

## [0.5.3](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.5.3...v0.5.2) - 2022-07-13

## Fixed
- Fix drifting for `connector_resource.config.function_trigger` field.
- Handle `connector_resource.config.function_trigger` as sensitive field.

## [0.5.2](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.5.2...v0.5.1) - 2022-07-06

## Fixed
- Added missing `connector_resource.config.pat` field (personal access token for github connector).

## [0.5.1](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.5.1...v0.5.0) - 2022-06-16

## Fixed
- Added missing `connector_resource.config.eu_region` field.
- Field `user_resource.role` is optional.
- Field `connector_resource.config.pattern` may have empty value.
- Fixed provider behavior in case of resource existing in state is missing in upstream infrastructure

## [0.5.0](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.4.5...v0.5.0) - 2022-06-15

## Breaking changes

- Resource `fivetran_group` separated to two resources `fivetran_group` and `fivetran_group_users` corresponding to dataSources
- Schema field `fivetran_group.creator` removed. 

### Migration from v0.4.5

For each group in configuration the following should be done:

```
v0.4.5:

# Example user
resource "fivetran_user" "user1" {
    email = "email1@domain.com"
    family_name = "User 1"
    given_name = "User Name 1"
    phone = "+123 45 678 8990"
    role = "Owner"
}

## fivetran_group
resource "fivetran_group" "group1" {
    name = "My Group 1"

    user {
        id = fivetran_user.user1.id
        role = "<Some Role>"
    }

}

v0.5.0:

# Example user
resource "fivetran_user" "user1" {
    email = "email1@domain.com"
    family_name = "User 1"
    given_name = "User Name 1"
    phone = "+123 45 678 8990"
    role = "Owner"
}

## fivetran_group
resource "fivetran_group" "group1" {
    name = "My Group 1"
}

resource "fivetran_group_users" "group1_users"{
    group_id = fivetran_group.group1.id

    user {
        id = fivetran_user.user1.id
        role = "<Some Role>"
    }
}

```

NOTE: please remove old `fivetran_group` resource form state and re-import it after provider version update to avoid state inconsistency.
To import group users just import `fivetran_group_users` resource with the same group id.

## Fixed
- Destination resource `trust_certificates`, `trust_fingerprints` and `run_setup_tests` properties don't have `ForceNew` attribute no more.

## [0.4.6](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.4.5...v0.4.6) - 2022-06-14

## Compatibility changes
- Handle `adwords` service migration to `google_ads` for existing connectors. 
- Deprecate the `adwords` service in favor of the new `google_ads` service. 

NOTE: All connector creation requests with the service `adwords` will now result in an error.

## [0.4.5](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.4.4...v0.4.5) - 2022-06-10

## Fixed
- Issue with `external_id` resource_connector config field.
- Added missing `connector_resource.config.publication_name` field.

## [0.4.4](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.4.3...v0.4.4) - 2022-06-01

## Documentation
- `connector_resource` documentation update with information about how to solve indirect dependency between connector and destination

## [0.4.3](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.4.2...v0.4.3) - 2022-05-24

## Fixed
- Issue with `update_method` connector config field (now it can be effectively updated)
- Issue with `connection_type` field isn't marked as readonly any more
- Type issue with `resource_destination.create_external_tables`
- Issue with `username` field mapping  

## [0.4.2](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.4.1...v0.4.2) - 2022-05-18

## Fixed
- Issue with `resource_connector.config.skip_before` response value type 
- Issue with `resource_connector.config.skip_after`  response value type

## [0.4.1](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.4.0...v0.4.1) - 2022-05-06

## Fixed
- Upgrading `go-getter` to 1.5.11 in order to address a [dependency security vulnerability](https://nvd.nist.gov/vuln/detail/CVE-2022-29810)

## [0.4.0](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.3.6...v0.4.0) - 2022-05-04

Considering this version as BETA.

## Breaking changes
- New `destination_schema` field for determining `schema`, `table` and `schema_prefix` outside `config` to prevent drifting changes.
- Changes in `destination_schema` leads to resource replacement

### Migration from v0.3.6

You should move the following fields in `connector_resource` configurations:
- `connector_resource.config.schema` -> `connector_resource.destination_schema.name`
- `connector_resource.config.table` -> `connector_resource.destination_schema.table`
- `connector_resource.config.schema_prefix` -> `connector_resource.destination_schema.schema_prefix`

The following field is now excluded from `connector_resource` schema:
- `connector_resource.schema` - replaced with `name` field

The following Computed field was added to `connector_resource` schema:
- `connector_resource.name` - this field contains resulting Fivetran Connector Name you can see on Fivetran Dashboard UI

Example:

```
v0.3.6 :
resource "fivetran_connector" "postgres" {
    group_id = fivetran_group.my_group.id
    service = "postgres"
    sync_frequency = 5
    paused = false
    pause_after_trial = false
    schema = "production_pg"
    config {
        schema_prefix = "production_pg"
        host = "123.456.789.012"
        port = "5432"
        user = "postgres"
        password = "IDontKnowThePassword"
        database = "prod"
        update_method = "XMIN"
    }
}

resource "fivetran_connector" "google_sheets" {
    group_id = fivetran_group.my_group.id
    service = "google_sheets"
    sync_frequency = 5
    paused = false
    pause_after_trial = false
    schema = "connector_schema_name.table_name"
    config {
        schema = "connector_schema_name"
        table = "table_name"
        sheet_id = "1Rmq_FN2kTNwWiT4adZKBxHBBlaHBLAHBLAH..."
        named_range = "Some Range Name"
    }
}

v0.4.0 :
resource "fivetran_connector" "postgres" {
    group_id = fivetran_group.my_group.id
    service = "postgres"
    sync_frequency = 5
    paused = false
    pause_after_trial = false
    destination_schema {
        prefix = "production_pg"
    } 
    config {
        host = "123.456.789.012"
        port = "5432"
        user = "postgres"
        password = "IDontKnowThePassword"
        database = "prod"
        update_method = "XMIN"
    }
}

resource "fivetran_connector" "google_sheets" {
    group_id = fivetran_group.my_group.id
    service = "google_sheets"
    sync_frequency = 5
    paused = false
    pause_after_trial = false
    destination_schema {
        name = "connector_schema_name"
        table = "table_name"
    }
    config {
        sheet_id = "1Rmq_FN2kTNwWiT4adZKBxHBBlaHBLAHBLAH..."
        named_range = "Some Range Name"
    }
}
```


## Fixed
- All sensitive fields marked as sensitive in connector_resource
- Minor connector resource fixes

## [0.3.6](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.3.5...v0.3.6) - 2022-04-26

## Fixed
- Fixed auth fields mapping in `client_access` schema

## [0.3.5](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.3.4...v0.3.5) - 2022-04-20

## Fixed
- `ConnectorConfigRequest.AlwaysEncrypted` missing field added
- `ConnectorConfigRequest.FolderId` missing field added

## [0.3.4](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.3.3...v0.3.4) - 2022-02-22

## Fixed
- `ConnectorConfigRequest.BaseUrl` missing field added
- `ConnectorConfigRequest.EntityId` missing field added
- `ConnectorConfigRequest.SoapUri` missing field added
- `ConnectorConfigRequest.UserId` missing field added
- `ConnectorConfigRequest.EncryptionKey` missing field added
- `ConnectorCreateRequest.DailySyncTime` missing field added

## [0.3.3](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.3.2...v0.3.3) - 2022-02-22

## Fixed
- `ConnectorConfigRequest.ApiType` missing field added

## [0.3.2](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.3.1...v0.3.2) - 2022-02-10

## Fixed
- `ConnectorConfigRequest.IsMultiEntityFeatureEnabled` missing field added

## [0.3.1](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.3.0...v0.3.1) - 2022-01-31

## Fixed
- `ConnectorConfigRequest.ConnectionType` missing field added

## [0.3.0](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.2.3...v0.3.0) - 2022-01-25

## Added
- E2E tests.
- GitHub actions workflow to run tests.

## Fixed
- `ConnectorConfigRequest.IsNewPackage` missing field added
- `ConnectorConfigRequest.AdobeAnalyticsConfigurations` missing field added
- Enabled Role management for users

## [0.2.3](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.2.2...v0.2.3) - 2022-01-10

## Fixed
- Crash on `terraform import fivetran_destination.name <group_id>`

## [0.2.2](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.2.1...v0.2.2) - 2021-12-31

## Fixed
- `cluster_id` field marked as optional in source destination schema.
- `cluster_region` field marked as optional in source destination schema.

## [0.2.1](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.2.0...v0.2.1) - 2021-12-13

## Fixed
- `cluster_id` missing field added to source destination schema.
- `cluster_region` missing field added to source destination schema.

## [0.2.0](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.1.2...v0.2.0) - 2021-11-10

## Added
- Custom User-Agent tag provided to track requests from terraform.


## [0.1.2](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.1.1...v0.1.2) - 2021-09-30

## Fixed
- `host` field added to resource connector config schema.

## [0.1.1](https://github.com/fivetran/terraform-provider-fivetran/compare/v0.1.0...v0.1.1) - 2021-09-28

## Fixed
- `secret_key` missing field added to source destination schema.

## [0.1.0](https://github.com/fivetran/terraform-provider-fivetran/releases/tag/v0.1.0) - 2021-07-27

Initial release. 

### Added

- Resources: `fivetran_user`, `fivetran_group`, `fivetran_destination`, `fivetran_connector`
- Data Sources: `fivetran_user`, `fivetran_users`, `fivetran_group`, `fivetran_groups`, `fivetran_group_connectors`, `fivetran_group_users`, `fivetran_destination`, `fivetran_connectors_metadata`, `fivetran_connector`
