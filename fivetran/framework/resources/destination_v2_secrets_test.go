package resources

import (
	"context"
	"reflect"
	"testing"

	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core/model"
	fivetranSchema "github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func withConfigSecrets(t *testing.T, data model.DestinationV2ResourceModel, secrets map[string]interface{}) model.DestinationV2ResourceModel {
	t.Helper()
	value, diags := core.MapToDynamic(context.Background(), secrets)
	if diags.HasError() {
		t.Fatalf("config_secrets dynamic diagnostics: %v", diags)
	}
	data.ConfigSecrets = value
	return data
}

func TestDestinationV2ValidateConfigAcceptsSecretFieldInConfigSecrets(t *testing.T) {
	t.Parallel()

	r := configuredDestinationV2(t, false, destinationV2CacheWith("snowflake", snowflakeDestinationMetadata()), nil)
	data := withConfigSecrets(t,
		destinationV2Model(t, "snowflake", "group_id", map[string]interface{}{"host": "h"}),
		map[string]interface{}{"password": "secret"})
	data.ConfigSecretsVersion = types.Int64Value(1)

	var resp resource.ValidateConfigResponse
	r.ValidateConfig(context.Background(), destinationV2ValidateConfigRequest(t, data), &resp)

	assertNoDiagnostics(t, resp.Diagnostics)
}

// Without config_secrets_version, a rotated secret could never be sent.
func TestDestinationV2ValidateConfigWarnsWithoutConfigSecretsVersion(t *testing.T) {
	t.Parallel()

	r := configuredDestinationV2(t, false, destinationV2CacheWith("snowflake", snowflakeDestinationMetadata()), nil)
	data := withConfigSecrets(t,
		destinationV2Model(t, "snowflake", "group_id", map[string]interface{}{"host": "h"}),
		map[string]interface{}{"password": "secret"})

	var resp resource.ValidateConfigResponse
	r.ValidateConfig(context.Background(), destinationV2ValidateConfigRequest(t, data), &resp)

	assertErrorCount(t, resp.Diagnostics, 0)
	assertWarningCount(t, resp.Diagnostics, 1)
	assertDiagnosticPath(t, resp.Diagnostics, path.Root("config_secrets_version"))
}

// A field set in both config and config_secrets is a local error, reported even without metadata
// and when plan-time validation is skipped.
func TestDestinationV2ValidateConfigRejectsOverlapWithoutMetadata(t *testing.T) {
	t.Parallel()

	for _, skip := range []bool{false, true} {
		r := configuredDestinationV2(t, skip, nil, nil)
		data := withConfigSecrets(t,
			destinationV2Model(t, "snowflake", "group_id", map[string]interface{}{"password": "a"}),
			map[string]interface{}{"password": "b"})
		data.ConfigSecretsVersion = types.Int64Value(1)

		var resp resource.ValidateConfigResponse
		r.ValidateConfig(context.Background(), destinationV2ValidateConfigRequest(t, data), &resp)

		assertErrorCount(t, resp.Diagnostics, 1)
		assertDiagnosticPath(t, resp.Diagnostics, path.Root("config_secrets").AtName("password"))
	}
}

// destinationV2ModifyPlanUpdateRequest is an update plan whose configuration holds secrets, which
// Terraform plans as null because config_secrets is write-only.
func destinationV2ModifyPlanUpdateRequest(t *testing.T, plan, state model.DestinationV2ResourceModel, secrets map[string]interface{}) resource.ModifyPlanRequest {
	t.Helper()
	req := destinationV2ModifyPlanRequest(t, plan, state)
	config := plan
	if secrets != nil {
		config = withConfigSecrets(t, plan, secrets)
	}
	req.Config = tfsdk.Config{Raw: destinationV2TerraformValue(t, config), Schema: fivetranSchema.DestinationV2ResourceSchema()}
	return req
}

// An immutable secret moved from config to config_secrets is compared with its tracked value: a
// different value recreates the destination, the same value doesn't.
func TestDestinationV2ModifyPlanMovedImmutableSecret(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		secret      string
		wantReplace bool
	}{
		{name: "same value", secret: "key", wantReplace: false},
		{name: "different value", secret: "rotated", wantReplace: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := configuredDestinationV2(t, false, destinationV2CacheWith("snowflake", snowflakeDestinationMetadata()), nil)
			state := destinationV2Model(t, "snowflake", "group_id", map[string]interface{}{"host": "h", "private_key": "key"})
			plan := destinationV2Model(t, "snowflake", "group_id", map[string]interface{}{"host": "h"})
			req := destinationV2ModifyPlanUpdateRequest(t, plan, state, map[string]interface{}{"private_key": tt.secret})

			var resp resource.ModifyPlanResponse
			r.ModifyPlan(context.Background(), req, &resp)

			assertErrorCount(t, resp.Diagnostics, 0)
			if tt.wantReplace {
				assertRequiresReplacePaths(t, resp.RequiresReplace, []path.Path{path.Root("config_secrets")})
				assertDiagnosticPath(t, resp.Diagnostics, path.Root("config_secrets").AtName("private_key"))
			} else {
				assertRequiresReplacePaths(t, resp.RequiresReplace, nil)
			}
		})
	}
}

// Import leaves secrets out of state, so an immutable secret added to config afterwards can't be
// compared and must not recreate the destination.
func TestDestinationV2ModifyPlanUntrackedImmutableSecretDoesNotReplace(t *testing.T) {
	t.Parallel()

	r := configuredDestinationV2(t, false, destinationV2CacheWith("snowflake", snowflakeDestinationMetadata()), nil)
	state := destinationV2Model(t, "snowflake", "group_id", map[string]interface{}{"host": "h"})
	plan := destinationV2Model(t, "snowflake", "group_id", map[string]interface{}{"host": "h", "private_key": "key"})
	req := destinationV2ModifyPlanUpdateRequest(t, plan, state, nil)

	var resp resource.ModifyPlanResponse
	r.ModifyPlan(context.Background(), req, &resp)

	assertErrorCount(t, resp.Diagnostics, 0)
	assertRequiresReplacePaths(t, resp.RequiresReplace, nil)
	assertDiagnosticContains(t, resp.Diagnostics, "Immutable Secret Not Compared")
	assertDiagnosticContains(t, resp.Diagnostics, "destination")
}

// A tracked immutable field other than a secret still recreates the destination when it changes.
func TestDestinationV2ModifyPlanChangedImmutableFieldReplaces(t *testing.T) {
	t.Parallel()

	r := configuredDestinationV2(t, false, destinationV2CacheWith("snowflake", snowflakeDestinationMetadata()), nil)
	state := destinationV2Model(t, "snowflake", "group_id", map[string]interface{}{"database": "a"})
	plan := destinationV2Model(t, "snowflake", "group_id", map[string]interface{}{"database": "b"})
	req := destinationV2ModifyPlanUpdateRequest(t, plan, state, nil)

	var resp resource.ModifyPlanResponse
	r.ModifyPlan(context.Background(), req, &resp)

	assertRequiresReplacePaths(t, resp.RequiresReplace, []path.Path{path.Root("config").AtName("database")})
}

func TestDestinationV2ValidateConfigRejectsInvalidConfigSecrets(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		config   map[string]interface{}
		secrets  map[string]interface{}
		wantPath path.Path
	}{
		{
			name:     "non-secret field",
			config:   map[string]interface{}{"port": 443},
			secrets:  map[string]interface{}{"host": "h"},
			wantPath: path.Root("config_secrets").AtName("host"),
		},
		{
			name:     "field set in both config and config_secrets",
			config:   map[string]interface{}{"password": "a"},
			secrets:  map[string]interface{}{"password": "b"},
			wantPath: path.Root("config_secrets").AtName("password"),
		},
		{
			name:     "unknown field",
			config:   map[string]interface{}{"host": "h"},
			secrets:  map[string]interface{}{"pasword": "typo"},
			wantPath: path.Root("config_secrets").AtName("pasword"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := configuredDestinationV2(t, false, destinationV2CacheWith("snowflake", snowflakeDestinationMetadata()), nil)
			data := withConfigSecrets(t, destinationV2Model(t, "snowflake", "group_id", tt.config), tt.secrets)

			var resp resource.ValidateConfigResponse
			r.ValidateConfig(context.Background(), destinationV2ValidateConfigRequest(t, data), &resp)

			assertErrorCount(t, resp.Diagnostics, 1)
			assertDiagnosticPath(t, resp.Diagnostics, tt.wantPath)
		})
	}
}

func TestDestinationV2ModifyPlanCountsConfigSecretsAsRequiredFields(t *testing.T) {
	t.Parallel()

	meta := snowflakeDestinationMetadata()
	meta.Config.Required = []string{"host", "password"}
	r := configuredDestinationV2(t, false, destinationV2CacheWith("snowflake", meta), nil)

	// Terraform plans write-only attributes as null; their values are only in the config.
	plan := destinationV2Model(t, "snowflake", "group_id", map[string]interface{}{"host": "h"})
	req := destinationV2ModifyPlanCreateRequest(t, plan)
	req.Config = tfsdk.Config{
		Raw:    destinationV2TerraformValue(t, withConfigSecrets(t, plan, map[string]interface{}{"password": "secret"})),
		Schema: fivetranSchema.DestinationV2ResourceSchema(),
	}

	var resp resource.ModifyPlanResponse
	r.ModifyPlan(context.Background(), req, &resp)

	assertNoDiagnostics(t, resp.Diagnostics)
}

func TestDestinationV2ModifyPlanSkipsRequiredFieldsWhileConfigSecretsUnknown(t *testing.T) {
	t.Parallel()

	meta := snowflakeDestinationMetadata()
	meta.Config.Required = []string{"host", "password"}
	r := configuredDestinationV2(t, false, destinationV2CacheWith("snowflake", meta), nil)

	plan := destinationV2Model(t, "snowflake", "group_id", map[string]interface{}{"host": "h"})
	config := plan
	config.ConfigSecrets = types.DynamicUnknown()
	req := destinationV2ModifyPlanCreateRequest(t, plan)
	req.Config = tfsdk.Config{Raw: destinationV2TerraformValue(t, config), Schema: fivetranSchema.DestinationV2ResourceSchema()}

	var resp resource.ModifyPlanResponse
	r.ModifyPlan(context.Background(), req, &resp)

	assertNoDiagnostics(t, resp.Diagnostics)
}

func TestMergeConfigSecretsDoesNotModifyConfig(t *testing.T) {
	t.Parallel()

	config := map[string]interface{}{"host": "h"}
	merged := mergeConfigSecrets(config, map[string]interface{}{"password": "secret"})

	if want := map[string]interface{}{"host": "h", "password": "secret"}; !reflect.DeepEqual(merged, want) {
		t.Fatalf("merged config: got %v, want %v", merged, want)
	}
	if want := map[string]interface{}{"host": "h"}; !reflect.DeepEqual(config, want) {
		t.Fatalf("config was modified: got %v, want %v", config, want)
	}
}
