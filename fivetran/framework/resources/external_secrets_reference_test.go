package resources

import (
	"context"
	"reflect"
	"sync"
	"testing"

	"github.com/fivetran/go-fivetran/metadata"
	fivetranSchema "github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core/schema"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func esmKeysValue(t *testing.T, keys map[string]string) types.Map {
	t.Helper()
	elements := make(map[string]attr.Value, len(keys))
	for name, key := range keys {
		elements[name] = types.StringValue(key)
	}
	value, diags := types.MapValue(types.StringType, elements)
	if diags.HasError() {
		t.Fatalf("map diagnostics: %v", diags)
	}
	return value
}

// The API merges external_secrets_keys_config also when the External Secrets Manager changes, so a
// field removed in the same update must still be cleared.
func TestPlanExternalSecretsUpdateClearsRemovedFieldOnManagerChange(t *testing.T) {
	t.Parallel()
	update := planExternalSecretsUpdate(
		types.StringValue("esm_2"), esmKeysValue(t, map[string]string{"password": "p"}),
		types.StringValue("esm_1"), esmKeysValue(t, map[string]string{"password": "p", "tunnel_password": "t"}),
	)
	if !update.changed || update.managerId != "esm_2" {
		t.Fatalf("expected a manager change to esm_2, got %+v", update)
	}
	if !reflect.DeepEqual(update.keys, map[string]string{"password": "p"}) {
		t.Fatalf("expected every mapped field to be sent, got %v", update.keys)
	}
	if !reflect.DeepEqual(update.cleared, []string{"tunnel_password"}) {
		t.Fatalf("expected tunnel_password to be cleared, got %v", update.cleared)
	}
}

func esmConnectionMetadataCache() *sync.Map {
	cache := &sync.Map{}
	cache.Store("postgres", &metadata.ConnectorMetadata{
		Config: metadata.Property{
			Required: []string{"host", "password"},
			Properties: map[string]*metadata.Property{
				"host":     {Type: "string"},
				"password": {Type: "string"},
			},
		},
		Auth: metadata.Property{
			Required:   []string{"client_secret"},
			Properties: map[string]*metadata.Property{"client_secret": {Type: "string"}},
		},
	})
	return cache
}

// Turning external secrets off while config or auth is wholly unknown until apply: the values may
// be there, so the missing-values check is left to the API.
func TestConnectionV2ModifyPlanDefersTurnOffCheckForUnknownSections(t *testing.T) {
	t.Parallel()
	for _, section := range []string{"config", "auth", "none"} {
		t.Run(section, func(t *testing.T) {
			t.Parallel()
			r := configuredConnectionV2ForValidation(t, false, esmConnectionMetadataCache())
			state := connectionV2ModifyPlanModel(t, "postgres", "group_id", map[string]interface{}{"host": "h"}, nil)
			state.ExternalSecretsManagerId = types.StringValue("esm_1")
			state.ExternalSecretsKeysConfig = esmKeysValue(t, map[string]string{"password": "k"})
			plan := connectionV2ModifyPlanModel(t, "postgres", "group_id", map[string]interface{}{"host": "h"}, nil)
			switch section {
			case "config":
				plan.Config = types.DynamicUnknown()
			case "auth":
				plan.Auth = types.DynamicUnknown()
			}
			req := connectionV2ModifyPlanRequest(t, plan, state)
			req.Config = tfsdk.Config{Raw: connectionV2TerraformValue(t, plan), Schema: req.Plan.Schema}

			var resp resource.ModifyPlanResponse
			r.ModifyPlan(context.Background(), req, &resp)

			if section == "none" {
				assertDiagnosticContains(t, resp.Diagnostics, "Removing external_secrets_manager_id turns external secrets off")
				return
			}
			for _, d := range resp.Diagnostics {
				if d.Summary() == "Missing Values for External Secret Fields" {
					t.Fatalf("unexpected diagnostic: %s", d.Detail())
				}
			}
		})
	}
}

// A wholly unknown external_secrets_keys_config may hold any required field, so the required-field
// check is left to the API.
func TestConnectionV2ModifyPlanDefersRequiredFieldsForUnknownKeysConfig(t *testing.T) {
	t.Parallel()
	r := configuredConnectionV2ForValidation(t, false, esmConnectionMetadataCache())
	plan := connectionV2ModifyPlanModel(t, "postgres", "group_id", map[string]interface{}{"host": "h"}, nil)
	plan.ExternalSecretsManagerId = types.StringValue("esm_1")
	plan.ExternalSecretsKeysConfig = types.MapUnknown(types.StringType)
	req := connectionV2ModifyPlanCreateRequest(t, plan)
	req.Config = tfsdk.Config{Raw: connectionV2TerraformValue(t, plan), Schema: req.Plan.Schema}

	var resp resource.ModifyPlanResponse
	r.ModifyPlan(context.Background(), req, &resp)

	assertNoDiagnostics(t, resp.Diagnostics)
}

func TestDestinationV2ModifyPlanDefersTurnOffCheckForUnknownConfig(t *testing.T) {
	t.Parallel()
	for _, unknown := range []bool{true, false} {
		name := "known"
		if unknown {
			name = "unknown"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := configuredDestinationV2(t, false, destinationV2CacheWith("snowflake", snowflakeDestinationMetadata()), nil)
			state := destinationV2Model(t, "snowflake", "group_id", map[string]interface{}{"host": "h"})
			state.ExternalSecretsManagerId = types.StringValue("esm_1")
			state.ExternalSecretsKeysConfig = esmKeysValue(t, map[string]string{"password": "k"})
			plan := destinationV2Model(t, "snowflake", "group_id", map[string]interface{}{"host": "h"})
			if unknown {
				plan.Config = types.DynamicUnknown()
			}
			req := destinationV2ModifyPlanRequest(t, plan, state)
			req.Config = tfsdk.Config{Raw: destinationV2TerraformValue(t, plan), Schema: fivetranSchema.DestinationV2ResourceSchema()}

			var resp resource.ModifyPlanResponse
			r.ModifyPlan(context.Background(), req, &resp)

			if !unknown {
				assertDiagnosticContains(t, resp.Diagnostics, "Removing external_secrets_manager_id turns external secrets off")
				return
			}
			assertNoDiagnostics(t, resp.Diagnostics)
		})
	}
}

func TestDestinationV2ModifyPlanDefersRequiredFieldsForUnknownKeysConfig(t *testing.T) {
	t.Parallel()
	meta := snowflakeDestinationMetadata()
	meta.Config.Required = []string{"host", "password"}
	r := configuredDestinationV2(t, false, destinationV2CacheWith("snowflake", meta), nil)
	plan := destinationV2Model(t, "snowflake", "group_id", map[string]interface{}{"host": "h"})
	plan.ExternalSecretsManagerId = types.StringValue("esm_1")
	plan.ExternalSecretsKeysConfig = types.MapUnknown(types.StringType)
	req := destinationV2ModifyPlanCreateRequest(t, plan)
	req.Config = tfsdk.Config{Raw: destinationV2TerraformValue(t, plan), Schema: fivetranSchema.DestinationV2ResourceSchema()}

	var resp resource.ModifyPlanResponse
	r.ModifyPlan(context.Background(), req, &resp)

	assertNoDiagnostics(t, resp.Diagnostics)
}
