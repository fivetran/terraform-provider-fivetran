---
page_title: "Resource: fivetran_connection_v2"
---

# Resource: fivetran_connection_v2

~> This resource is in [Beta](https://fivetran.com/docs/core-concepts#releasephases).

Manages a Fivetran connection. Unlike `fivetran_connector`/`fivetran_connection`, `config` and `auth` are provided as dynamic, service-specific objects: their accepted fields, types, and required/readonly/immutable rules are resolved from connector metadata at plan time rather than from a fixed schema. This means the same resource works across services (e.g. `s3`, `postgres`, `fivetran_log`) without a per-service Terraform schema.

Plan-time checks fetch the connector metadata (`GET /v1/metadata/connector-types/{service}`). This request doesn't need account-level read permission, so an API key scoped to a group or a connection can plan the resource. If the request fails, the plan fails; set the provider `skip_plan_time_validation = true` only to bypass these checks temporarily.

For detailed information about the required `config` and `auth` fields for each service type, see the [Fivetran API documentation](https://registry.terraform.io/providers/fivetran/fivetran/latest/docs/resources/connection_v2).

Pause state is managed separately via `fivetran_connection_v2_pause_state`; this resource does not expose a `paused` attribute. **New connections are always created paused.** To start syncing, add a linked `fivetran_connection_v2_pause_state` resource with `paused = false`.

## Example Usage

```hcl
resource "fivetran_connection_v2" "connection" {
    service  = "fivetran_log"
    group_id = "group_id"

    config = {
        schema = "my_schema"
    }
}

# The connection above is created paused. Unpause it to start syncing:
resource "fivetran_connection_v2_pause_state" "pause_state" {
    connection_id = fivetran_connection_v2.connection.id
    paused        = false
}
```

## Fields that force replacement

Changing any of these fields replaces the connection: Terraform deletes it in Fivetran and creates a new one. The new connection is created paused, has a new ID, and syncs its data again from the start.

- `group_id`. To move a connection to another destination, Terraform replaces it.
- `service`.
- `destination_schema_names`.
- `connect_card_config.redirect_uri`, `connect_card_config.hide_setup_guide` and `connect_card_config.all_fields`.
- `config` and `auth` fields that connector metadata marks as immutable, such as `schema_prefix` for database connectors. The plan names each such field.

After `terraform import`, check the first plan before you apply it. A value that differs from the imported one, for example a `group_id` from another environment, plans a replacement. To stop Terraform from deleting connections by mistake while you migrate, set `prevent_destroy`; a plan that would replace the connection then fails instead:

```hcl
resource "fivetran_connection_v2" "connection" {
    # ...

    lifecycle {
        prevent_destroy = true
    }
}
```

## Secrets in config

~> `config_secrets` and `config_secrets_version` are in [Public Preview](https://fivetran.com/docs/core-concepts#releasephases).

Fields set in `config` are stored in the Terraform state. To keep secret fields such as passwords out of the plan and state, set them in the write-only `config_secrets` attribute instead. It accepts [ephemeral values](https://developer.hashicorp.com/terraform/language/resources/ephemeral), for example from a secrets manager, and requires Terraform 1.11 or later.

```hcl
ephemeral "google_secret_manager_secret_version" "db_password" {
    secret = "fivetran-db-password"
}

resource "fivetran_connection_v2" "connection" {
    service                  = "postgres"
    group_id                 = "group_id"
    destination_schema_names = "FIVETRAN_NAMING"

    config = {
        host = "db.example.com"
        port = 5432
        user = "fivetran"
    }

    config_secrets = {
        password = ephemeral.google_secret_manager_secret_version.db_password.secret_data
    }
    config_secrets_version = 1
}
```

- The `config_secrets` fields are merged with `config` when the connection is created or updated. Setting the same field in both is an error.
- Terraform doesn't store `config_secrets`, so it can't detect that a value changed. To send new values, for example after rotating a password, change `config_secrets_version`.
- To move a field from `config` to `config_secrets`, remove it from `config` and add it to `config_secrets`. The next apply removes it from state and sends mutable values to the API, without changing `config_secrets_version`.
- Immutable and read-only fields are excluded from update PATCH requests, including during migration and later version changes. Moving an unchanged immutable field only removes its stored value. Changing an immutable field during migration requires replacing the connection. After migration, changing its write-only value cannot be detected; changing `config_secrets_version` does not update immutable fields.
- After `terraform import`, secret fields are stored as the masked value the API returns (`******`), so Terraform can't verify them. Setting the real value of an immutable secret, in `config` or by moving it to `config_secrets`, updates the connection in place instead of replacing it, with a warning. A different value isn't sent to the API.
- To manage the secrets of an imported connection, set them in `config_secrets` together with `config_secrets_version`. The imported state has no version, so the first apply sends the mutable values, and the secrets are never stored in state. A secret left in `config` is imported as the masked value, so the first plan updates the connection in place to send it. Later plans compare it with the stored value.
- If all fields move to `config_secrets`, you can omit `config` entirely. The next apply removes the migrated fields from the current state. Previous state snapshots and backups are not modified.
- Removing a field from `config_secrets` doesn't clear it in Fivetran.

## Secrets in auth

~> `auth_secrets` and `auth_secrets_version` are in [Public Preview](https://fivetran.com/docs/core-concepts#releasephases).

Fields set in `auth` are stored in the Terraform state. To keep secret fields such as client secrets and refresh tokens out of the plan and state, set them in the write-only `auth_secrets` attribute instead. It works like `config_secrets`, accepts [ephemeral values](https://developer.hashicorp.com/terraform/language/resources/ephemeral), and requires Terraform 1.11 or later. The accepted fields depend on the service.

```hcl
ephemeral "google_secret_manager_secret_version" "client_secret" {
    secret = "fivetran-client-secret"
}

ephemeral "google_secret_manager_secret_version" "refresh_token" {
    secret = "fivetran-refresh-token"
}

resource "fivetran_connection_v2" "connection" {
    service  = "service_name"
    group_id = "group_id"

    config = {
        schema = "my_schema"
    }

    auth_secrets = {
        client_access = {
            client_id     = "my_client_id"
            client_secret = ephemeral.google_secret_manager_secret_version.client_secret.secret_data
        }
        refresh_token = ephemeral.google_secret_manager_secret_version.refresh_token.secret_data
    }
    auth_secrets_version = 1
}
```

- The `auth_secrets` fields are merged with `auth` when the connection is created or updated. Setting the same top-level field in both is an error, so a nested object such as `client_access` must be set entirely in one of them.
- Terraform doesn't store `auth_secrets`, so it can't detect that a value changed. To send new values, for example after rotating a token, change `auth_secrets_version`.
- To move a field from `auth` to `auth_secrets`, remove it from `auth` and add it to `auth_secrets`. The next apply removes it from state and sends mutable values to the API, without changing `auth_secrets_version`.
- Immutable and read-only fields are excluded from update PATCH requests, including during migration and later version changes. Moving an unchanged immutable field only removes its stored value. Changing an immutable field during migration requires replacing the connection. After migration, changing its write-only value cannot be detected; changing `auth_secrets_version` does not update immutable fields.
- The API never returns `auth`, so after `terraform import` neither `auth` nor `auth_secrets` is known to Terraform. For an imported connection, set the credentials in `auth_secrets`:
  - To keep the credentials the connection already has, leave out `auth_secrets_version`. The first plan after import shows no changes and nothing is sent. Set `auth_secrets_version` later to send the values, for example after rotating a token.
  - To replace them, set `auth_secrets_version` together with `auth_secrets`. The first apply sends the mutable values because the version changes from unset.
- Mutable fields set in `auth` on an imported connection always plan an in-place update on the first plan after import, because the imported state has no `auth`, and the apply sends them to the API. Make sure they match the connection's current credentials, or move them to `auth_secrets` as described above. Immutable fields set in `auth` are never sent in an update, so they don't change the connection's credentials.
- Removing a field from `auth_secrets` doesn't clear it in Fivetran.

## Secrets from an External Secrets Manager

-> External Secrets Managers are in Private Preview. They are available on the Business Critical plan.

A connection can read secret fields from an External Secrets Manager (`fivetran_external_secrets_manager`) instead of storing them in Fivetran. Set `external_secrets_manager_id` and map each field to the key of its secret in `external_secrets_keys_config`. See the [AWS Secrets Manager guide](../guides/external_secrets_manager_setup) for a complete example.

```hcl
resource "fivetran_connection_v2" "connection" {
    service                  = "postgres"
    group_id                 = "group_id"
    destination_schema_names = "FIVETRAN_NAMING"

    config = {
        host = "db.example.com"
        port = 5432
        user = "fivetran"
    }

    external_secrets_manager_id = fivetran_external_secrets_manager.aws.id
    external_secrets_keys_config = {
        password = "arn:aws:secretsmanager:us-east-1:123456789012:secret:fivetran/postgres/password"
    }
}
```

- A mapped field can't also be set in `config`, `config_secrets`, `auth` or `auth_secrets`. The API doesn't return mapped fields in `config`.
- While `external_secrets_manager_id` is set, every field that can be read from an External Secrets Manager and has a value must be mapped. Removing a field from `external_secrets_keys_config` clears it.
- To turn external secrets on for an existing connection, add both attributes and remove the mapped fields from `config` or `config_secrets`. To move the connection to another External Secrets Manager, change `external_secrets_manager_id`.
- To turn external secrets off, remove both attributes and set every previously mapped field in `config`, `config_secrets`, `auth` or `auth_secrets` in the same apply. Fields in the secrets attributes are sent in that apply without a version change.
- After `terraform import`, `external_secrets_manager_id` and `external_secrets_keys_config` are read from the connection.

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `destination_schema_names` (String) Defines how schema names appear in the destination. Supported values: `FIVETRAN_NAMING`, `SOURCE_NAMING`. Changing this forces the connection to be replaced.
- `group_id` (String) The unique identifier for the Group (Destination) within the Fivetran system. Changing this forces the connection to be replaced.
- `service` (String) The connection service type (e.g., `postgres`, `mysql`, `s3`, `snowflake`). Changing this forces the connection to be replaced.

### Optional

> **NOTE**: [Write-only arguments](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments) are supported in Terraform 1.11 and later.

- `auth` (Dynamic, Sensitive) Service-specific authorization configuration. The accepted fields are defined by connector metadata at runtime.
- `auth_secrets` (Dynamic, Sensitive, [Write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments)) Write-only service-specific authorization fields, merged with `auth` when sent to the API. Accepts ephemeral values and is never stored in the plan or state. A field must not be set in both `auth` and `auth_secrets`. Mutable fields are sent on migration from `auth` or when `auth_secrets_version` changes. Immutable and read-only fields are excluded from updates. Requires Terraform 1.11 or later. See [Secrets in auth](#secrets-in-auth).
- `auth_secrets_version` (Number) Version of `auth_secrets`. Change it to send the current mutable `auth_secrets` values to the API.
- `config` (Dynamic) Service-specific connection configuration. The accepted fields are defined by connector metadata at runtime.
- `config_secrets` (Dynamic, Sensitive, [Write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments)) Write-only service-specific connection configuration fields, merged with `config` when sent to the API. Accepts ephemeral values and is never stored in the plan or state. A field must not be set in both `config` and `config_secrets`. Mutable fields are sent on migration from `config` or when `config_secrets_version` changes. Immutable and read-only fields are excluded from updates. Requires Terraform 1.11 or later. See [Secrets in config](#secrets-in-config).
- `config_secrets_version` (Number) Version of `config_secrets`. Change it to send the current mutable `config_secrets` values to the API.
- `connect_card_config` (Attributes) Configuration for the interactive Connect Card setup flow. (see [below for nested schema](#nestedatt--connect_card_config))
- `daily_sync_time` (String) Sync start time. Only used when `sync_frequency` is `1440`. Can't be set together with `schedule`, which is the recommended way to set the schedule.
- `data_checks` (Boolean) Specifies whether data validation is enabled for the connection.
- `data_delay_sensitivity` (String) The level of data delay notification threshold. Possible values: `LOW`, `NORMAL`, `HIGH`, `CUSTOM`, `SYNC_FREQUENCY`.
- `data_delay_threshold` (Number) Custom sync delay notification threshold in minutes. Only used when `data_delay_sensitivity` is `CUSTOM`.
- `destination_configuration` (Attributes) Destination-specific configuration for the connection. (see [below for nested schema](#nestedatt--destination_configuration))
- `external_secrets_keys_config` (Map of String) Maps `config`, `config_secrets`, `auth` or `auth_secrets` field names to the keys of the secrets in the External Secrets Manager that hold their values; for AWS Secrets Manager, the key is the secret name or ARN. Requires `external_secrets_manager_id`. A field can't be set both here and in `config`, `config_secrets`, `auth` or `auth_secrets`. While external secrets are on, the fields that can be read from an External Secrets Manager can only be set here; a field removed from this map is cleared. The API doesn't return these fields in `config`.
- `external_secrets_manager_id` (String) The ID of the External Secrets Manager (`fivetran_external_secrets_manager`) the connection reads the fields in `external_secrets_keys_config` from. Requires `external_secrets_keys_config`. Setting it turns external secrets on, changing it moves the connection to another External Secrets Manager, and removing it turns external secrets off: every field in the previous `external_secrets_keys_config` must then be set in `config`, `config_secrets`, `auth` or `auth_secrets`.
- `hybrid_deployment_agent_id` (String) The hybrid deployment agent ID for the group the connection belongs to.
- `networking_method` (String) The networking method for the connection. Possible values: `Directly`, `SshTunnel`, `ProxyAgent`, `PrivateLink`.
- `pause_after_trial` (Boolean) Whether the connection should be paused after the free trial period has ended.
- `private_link_id` (String) The private link ID. Required when `networking_method` is `PrivateLink`.
- `proxy_agent_id` (String) The ID of the proxy agent to use. Required when `networking_method` is `ProxyAgent`.
- `run_setup_tests` (Boolean) Whether to run setup tests when creating or updating the connection.
- `schedule` (Attributes) The connection schedule configuration. This is the recommended way to set the schedule. It can't be set together with `sync_frequency` or `daily_sync_time`, because both would set the schedule in the same update. (see [below for nested schema](#nestedatt--schedule))
- `schedule_type` (String) The connection schedule configuration type. Supported values: `auto`, `manual`.
- `sync_frequency` (Number) The connection sync frequency in minutes. Can't be set together with `schedule`, which is the recommended way to set the schedule.
- `trust_certificates` (Boolean) Whether Fivetran should trust certificates automatically.
- `trust_fingerprints` (Boolean) Whether Fivetran should trust SSH fingerprints automatically.

### Read-Only

- `connected_by` (String) The unique identifier of the user who created the connection in your account.
- `created_at` (String) The timestamp of the time the connection was created in your account.
- `failed_at` (String) The timestamp of the time the connection sync failed last time.
- `id` (String) The unique identifier for the connection within the Fivetran system.
- `name` (String) The connection's name.
- `service_version` (String) The connection type version within the Fivetran system.
- `status` (Attributes) The current connection status (setup state, sync state, tasks, and warnings). (see [below for nested schema](#nestedatt--status))
- `succeeded_at` (String) The timestamp of the time the connection sync succeeded last time.

<a id="nestedatt--connect_card_config"></a>
### Nested Schema for `connect_card_config`

Optional:

- `all_fields` (Boolean) Whether Connect Card should show all setup fields.
- `hide_setup_guide` (Boolean) Whether to hide the setup guide in the Connect Card flow.
- `redirect_uri` (String, Sensitive) URI where the Connect Card flow redirects after setup.


<a id="nestedatt--destination_configuration"></a>
### Nested Schema for `destination_configuration`

Optional:

- `virtual_warehouse` (String) Destination virtual warehouse used by the connection.


<a id="nestedatt--schedule"></a>
### Nested Schema for `schedule`

Optional:

- `cron` (String) The cron expression for the sync schedule. Required when `schedule_type` is `CRON`.
- `days_of_week` (Set of String) The days of the week to run syncs, with `schedule_type` `INTERVAL` or `TIME_OF_DAY`. Supported values: `MONDAY`, `TUESDAY`, `WEDNESDAY`, `THURSDAY`, `FRIDAY`, `SATURDAY`, `SUNDAY`. It can't be empty: to sync every day, list all seven days.
- `interval` (Number) The interval in minutes between syncs. Required when `schedule_type` is `INTERVAL`.
- `schedule_type` (String) The schedule type. Supported values: `INTERVAL`, `TIME_OF_DAY`, `CRON`, `MANUAL`. Required when `schedule` is set.
- `time_of_day` (String) The time of day to start syncs, in whole hours from `00:00` to `23:00`. Required when `schedule_type` is `TIME_OF_DAY`. Fivetran starts the sync at an offset of up to 60 minutes within this hour and returns that actual start time; Terraform treats a start time within the configured hour as the configured time.


<a id="nestedatt--status"></a>
### Nested Schema for `status`

Read-Only:

- `is_historical_sync` (Boolean) Whether the connection should be triggered to re-sync all historical data on the next scheduled sync.
- `setup_state` (String) The current setup state of the connection.
- `sync_state` (String) The current sync state of the connection.
- `tasks` (Attributes Set) The collection of tasks for the connection. (see [below for nested schema](#nestedatt--status--tasks))
- `update_state` (String) The current data update state of the connection.
- `warnings` (Attributes Set) The collection of warnings for the connection. (see [below for nested schema](#nestedatt--status--warnings))

<a id="nestedatt--status--tasks"></a>
### Nested Schema for `status.tasks`

Read-Only:

- `code` (String) Code.
- `message` (String) Message.


<a id="nestedatt--status--warnings"></a>
### Nested Schema for `status.warnings`

Read-Only:

- `code` (String) Code.
- `message` (String) Message.
