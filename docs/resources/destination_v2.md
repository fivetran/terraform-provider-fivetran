---
page_title: "Resource: fivetran_destination_v2"
---

# Resource: fivetran_destination_v2

~> This resource is in [Public Preview](https://fivetran.com/docs/core-concepts#releasephases).

Manages a Fivetran destination. Unlike `fivetran_destination`, `config` is provided as a dynamic, service-specific object: its accepted fields, types, enum values, and readonly/immutable rules are resolved from destination metadata (`GET /v1/metadata/destination-types/{service}`) at plan time rather than from a fixed schema. Field names inside `config` are the same as in the Fivetran REST API.

Plan-time checks:
- Unknown `config` fields, wrong value types, and values outside an enum fail the plan.
- Readonly `config` fields (set by Fivetran, for example `public_key`) can't be configured.
- Changing an immutable `config` field plans a replacement of the destination.
- `region`, `networking_method`, `hybrid_deployment_agent_id`, and `private_link_id` produce a warning when the destination type doesn't list them as supported. The API applies account-level rules (for example allowed regions or the PrivateLink permission) at apply time.

The metadata request doesn't need account-level read permission, so an API key scoped to a group can manage the resource. Set the provider `skip_plan_time_validation = true` only if metadata can't be fetched and you need to bypass these checks temporarily.

## Example Usage

```hcl
variable "snowflake_password" {
    type      = string
    sensitive = true
}

resource "fivetran_destination_v2" "destination" {
    group_id         = fivetran_group.group.id
    service          = "snowflake"
    time_zone_offset = "0"
    region           = "GCP_US_EAST4"

    config = {
        host     = "your-account.snowflakecomputing.com"
        port     = 443
        database = "fivetran"
        auth     = "PASSWORD"
        user     = "fivetran_user"
        password = var.snowflake_password
    }
}
```

## Sensitive values

`config` is not marked sensitive as a whole, so plan output shows per-field changes. Pass secrets (for example `password`, `private_key`, `secret_key`) through variables declared with `sensitive = true` or wrap them in `sensitive()`; Terraform then redacts those values in plan output. A secret written as a literal string in `config` is shown in plan output.

Fields with `format: password` in destination metadata are never overwritten with the masked value returned by the API, so they don't produce a permanent diff.

Secrets set in `config` are stored in Terraform state. To keep them out of state, or to pass ephemeral values (for example from an `ephemeral` secret manager resource), set them in the write-only `config_secrets` attribute instead (Terraform 1.11 or later):

```hcl
ephemeral "google_secret_manager_secret_version" "snowflake_password" {
    secret = "snowflake-password"
}

resource "fivetran_destination_v2" "destination" {
    group_id         = fivetran_group.group.id
    service          = "snowflake"
    time_zone_offset = "0"

    config = {
        host     = "your-account.snowflakecomputing.com"
        port     = 443
        database = "fivetran"
        auth     = "PASSWORD"
        user     = "fivetran_user"
    }

    config_secrets = {
        password = ephemeral.google_secret_manager_secret_version.snowflake_password.secret_data
    }
    config_secrets_version = 1
}
```

- `config_secrets` accepts only fields with `format: password` in destination metadata. A field can't be set in both `config` and `config_secrets`.
- Terraform doesn't store `config_secrets`, so it can't detect when a secret changes. The values are sent on create and whenever `config_secrets_version` changes: increment it after rotating a secret.
- To move a secret from `config` to `config_secrets`, remove it from `config`, add it to `config_secrets` and increment `config_secrets_version`.

## Secrets from an External Secrets Manager

-> External Secrets Managers are in Private Preview. They are available on the Business Critical plan.

A destination can read secret fields from an External Secrets Manager (`fivetran_external_secrets_manager`) instead of storing them in Fivetran. Set `external_secrets_manager_id` and map each field to the key of its secret in `external_secrets_keys_config`. See the [AWS Secrets Manager guide](../guides/external_secrets_manager_setup) for a complete example.

```hcl
resource "fivetran_destination_v2" "destination" {
    service          = "snowflake"
    group_id         = "group_id"
    region           = "GCP_US_EAST4"
    time_zone_offset = "0"

    config = {
        host     = "account.snowflakecomputing.com"
        port     = 443
        user     = "fivetran"
        database = "fivetran"
    }

    external_secrets_manager_id = fivetran_external_secrets_manager.aws.id
    external_secrets_keys_config = {
        password = "arn:aws:secretsmanager:us-east-1:123456789012:secret:fivetran/snowflake/password"
    }
}
```

- A mapped field can't also be set in `config` or `config_secrets`. The API doesn't return mapped fields in `config`.
- While `external_secrets_manager_id` is set, every field that can be read from an External Secrets Manager and has a value must be mapped. Removing a field from `external_secrets_keys_config` clears it.
- To turn external secrets on for an existing destination, add both attributes and remove the mapped fields from `config` or `config_secrets`. To move the destination to another External Secrets Manager, change `external_secrets_manager_id`.
- To turn external secrets off, remove both attributes and set every previously mapped field in `config` or `config_secrets` in the same apply. Fields in `config_secrets` are sent in that apply without a version change.
- After `terraform import`, `external_secrets_manager_id` and `external_secrets_keys_config` are read from the destination.

## Import

```shell
terraform import fivetran_destination_v2.destination <destination_id>
```

The API doesn't return secrets, so after import add the sensitive fields to `config` or `config_secrets` in the resource block. Readonly fields are not tracked in state after import. Import also stores defaults that Fivetran added and you may never have set. If a field like that isn't in your configuration, it stays in state and isn't sent to the API, so the plan doesn't show it as removed. If the same plan changes other `config` fields, the plan does show it as removed and warns about it: the apply stops tracking it but leaves its value on the destination unchanged. To clear an imported field, set it to `null` in `config`.

## Migrating from `fivetran_destination`

The two resources have different state shapes, so `terraform state mv` doesn't apply. To move an existing destination without recreating it:

1. Back up state with `terraform state pull > backup.tfstate`.
2. Add a `fivetran_destination_v2` block. Write `config = { ... }` (attribute syntax) with the API field names; nested blocks become nested objects.
3. Remove the old resource from state: `terraform state rm fivetran_destination.destination`.
4. Import it into the new resource: `terraform import fivetran_destination_v2.destination <destination_id>`.
5. Remove the old `fivetran_destination` block and run `terraform plan` to check that no changes are planned apart from secrets you re-added.

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `config` (Dynamic) Service-specific destination configuration. The accepted fields are defined by destination metadata at runtime.
- `group_id` (String) The unique identifier for the Group within the Fivetran system. Changing this forces the destination to be replaced.
- `service` (String) The destination service type (e.g., `snowflake`, `big_query`, `databricks`). Changing this forces the destination to be replaced.
- `time_zone_offset` (String) Determines the time zone for the Fivetran sync schedule. Possible values: -11 to +12.

### Optional

> **NOTE**: [Write-only arguments](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments) are supported in Terraform 1.11 and later.

- `config_secrets` (Dynamic, Sensitive, [Write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments)) Write-only secret config fields (fields with `format: password` in destination metadata, for example `password` or `private_key`). Accepts ephemeral values and is never stored in state. Values are sent on create and whenever `config_secrets_version` changes. Requires Terraform 1.11 or later.
- `config_secrets_version` (Number) Change this value to send the current `config_secrets` to Fivetran, for example after rotating a secret.
- `daylight_saving_time_enabled` (Boolean) Shift the sync schedule to account for daylight saving time (for `time_zone_offset` values that observe DST).
- `external_secrets_keys_config` (Map of String) Maps `config` or `config_secrets` field names to the keys of the secrets in the External Secrets Manager that hold their values; for AWS Secrets Manager, the key is the secret name or ARN. Requires `external_secrets_manager_id`. A field can't be set both here and in `config` or `config_secrets`. While external secrets are on, the fields that can be read from an External Secrets Manager can only be set here; a field removed from this map is cleared. The API doesn't return these fields in `config`.
- `external_secrets_manager_id` (String) The ID of the External Secrets Manager (`fivetran_external_secrets_manager`) the destination reads the fields in `external_secrets_keys_config` from. Requires `external_secrets_keys_config`. Setting it turns external secrets on, changing it moves the destination to another External Secrets Manager, and removing it turns external secrets off: every field in the previous `external_secrets_keys_config` must then be set in `config` or `config_secrets`.
- `hybrid_deployment_agent_id` (String) The hybrid deployment agent ID that refers to the controller created for the group the destination belongs to.
- `networking_method` (String) The networking method for the destination. Possible values: `Directly`, `SshTunnel`, `ProxyAgent`, `PrivateLink`.
- `private_link_id` (String) The private link ID. Required when `networking_method` is `PrivateLink` and the destination supports self-service PrivateLink.
- `proxy_agent_id` (String) The ID of the proxy agent to use. Required when `networking_method` is `ProxyAgent`.
- `region` (String) Data processing location. This is where Fivetran will operate and run computation on data. If not set, the API default region is used.
- `run_setup_tests` (Boolean) Whether to run setup tests when creating or updating the destination. Defaults to `true`, matching the API.
- `trust_certificates` (Boolean) Specifies whether Fivetran should trust certificates automatically. Defaults to `false`.
- `trust_fingerprints` (Boolean) Specifies whether Fivetran should trust SSH fingerprints automatically. Defaults to `false`.

### Read-Only

- `id` (String) The unique identifier for the destination within the Fivetran system.
- `setup_status` (String) Destination setup status. Possible values: `incomplete`, `connected`, `broken`.
