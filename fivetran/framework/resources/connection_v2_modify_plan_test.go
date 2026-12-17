package resources

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"

	fivetran "github.com/fivetran/go-fivetran"
	"github.com/fivetran/go-fivetran/metadata"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core/model"
	fivetranSchema "github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestConnectionV2ModifyPlanRequiresReplaceForImmutableDynamicFields(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		planConfig   map[string]interface{}
		stateConfig  map[string]interface{}
		planAuth     map[string]interface{}
		stateAuth    map[string]interface{}
		meta         *metadata.ConnectorMetadata
		wantPaths    []path.Path
		wantWarnings int
	}{
		{
			name:        "config immutable field changed",
			planConfig:  map[string]interface{}{"schema": "new"},
			stateConfig: map[string]interface{}{"schema": "old"},
			meta: &metadata.ConnectorMetadata{Config: metadata.Property{Properties: map[string]*metadata.Property{
				"schema": {Type: "string", Immutable: true},
			}}},
			wantPaths:    []path.Path{path.Root("config").AtName("schema")},
			wantWarnings: 1,
		},
		{
			name:        "config mutable field changed",
			planConfig:  map[string]interface{}{"schema": "new"},
			stateConfig: map[string]interface{}{"schema": "old"},
			meta: &metadata.ConnectorMetadata{Config: metadata.Property{Properties: map[string]*metadata.Property{
				"schema": {Type: "string"},
			}}},
		},
		{
			name:      "auth immutable field changed",
			planAuth:  map[string]interface{}{"refresh_token": "new"},
			stateAuth: map[string]interface{}{"refresh_token": "old"},
			meta: &metadata.ConnectorMetadata{Auth: metadata.Property{Properties: map[string]*metadata.Property{
				"refresh_token": {Type: "string", Immutable: true},
			}}},
			wantPaths:    []path.Path{path.Root("auth").AtName("refresh_token")},
			wantWarnings: 1,
		},
		{
			name:        "nested immutable field changed",
			planConfig:  map[string]interface{}{"client_access": map[string]interface{}{"client_id": "new"}},
			stateConfig: map[string]interface{}{"client_access": map[string]interface{}{"client_id": "old"}},
			meta: &metadata.ConnectorMetadata{Config: metadata.Property{Properties: map[string]*metadata.Property{
				"client_access": {
					Type: "object",
					Properties: map[string]*metadata.Property{
						"client_id": {Type: "string", Immutable: true},
					},
				},
			}}},
			wantPaths:    []path.Path{path.Root("config").AtName("client_access").AtName("client_id")},
			wantWarnings: 1,
		},
		{
			name:        "multiple immutable fields changed",
			planConfig:  map[string]interface{}{"schema": "new", "table": "new"},
			stateConfig: map[string]interface{}{"schema": "old", "table": "old"},
			meta: &metadata.ConnectorMetadata{Config: metadata.Property{Properties: map[string]*metadata.Property{
				"schema": {Type: "string", Immutable: true},
				"table":  {Type: "string", Immutable: true},
			}}},
			wantPaths: []path.Path{
				path.Root("config").AtName("schema"),
				path.Root("config").AtName("table"),
			},
			wantWarnings: 2,
		},
		{
			name:        "unchanged immutable field",
			planConfig:  map[string]interface{}{"schema": "same"},
			stateConfig: map[string]interface{}{"schema": "same"},
			meta: &metadata.ConnectorMetadata{Config: metadata.Property{Properties: map[string]*metadata.Property{
				"schema": {Type: "string", Immutable: true},
			}}},
		},
		{
			// Import stores the API placeholder, so the real value can't be compared.
			name:        "immutable field imported masked",
			planConfig:  map[string]interface{}{"client_access": map[string]interface{}{"client_secret": "real"}},
			stateConfig: map[string]interface{}{"client_access": map[string]interface{}{"client_secret": core.MaskedValue}},
			meta: &metadata.ConnectorMetadata{Config: metadata.Property{Properties: map[string]*metadata.Property{
				"client_access": {
					Type: "object",
					Properties: map[string]*metadata.Property{
						"client_secret": {Type: "string", Format: "password", Immutable: true},
					},
				},
			}}},
			wantWarnings: 1,
		},
		{
			name:        "immutable field imported masked and still masked",
			planConfig:  map[string]interface{}{"schema": core.MaskedValue},
			stateConfig: map[string]interface{}{"schema": core.MaskedValue},
			meta: &metadata.ConnectorMetadata{Config: metadata.Property{Properties: map[string]*metadata.Property{
				"schema": {Type: "string", Immutable: true},
			}}},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cache := &sync.Map{}
			cache.Store("google_ads", tt.meta)

			r := configuredConnectionV2ForValidation(t, false, cache)
			req := connectionV2ModifyPlanRequest(t,
				connectionV2ModifyPlanModel(t, "google_ads", "group_id", tt.planConfig, tt.planAuth),
				connectionV2ModifyPlanModel(t, "google_ads", "group_id", tt.stateConfig, tt.stateAuth),
			)

			var resp resource.ModifyPlanResponse
			r.ModifyPlan(context.Background(), req, &resp)

			assertErrorCount(t, resp.Diagnostics, 0)
			assertWarningCount(t, resp.Diagnostics, tt.wantWarnings)
			assertRequiresReplacePaths(t, resp.RequiresReplace, tt.wantPaths)
		})
	}
}

func TestConnectionV2ModifyPlanRejectsUnknownDailyTimeResolvedToEmpty(t *testing.T) {
	t.Parallel()

	plan := connectionV2ModifyPlanModel(t, "google_ads", "group_id", map[string]interface{}{"schema": "app"}, nil)
	plan.SyncFrequency = types.Int64Value(1440)
	plan.DailySyncTime = types.StringValue("")
	configured := plan
	configured.DailySyncTime = types.StringUnknown()

	req := connectionV2ModifyPlanCreateRequest(t, plan)
	req.Config.Raw = connectionV2TerraformValue(t, configured)

	r := configuredConnectionV2ForValidation(t, false, &sync.Map{})
	var resp resource.ModifyPlanResponse
	r.ModifyPlan(context.Background(), req, &resp)

	assertErrorCount(t, resp.Diagnostics, 1)
	if resp.Diagnostics[0].Summary() != "Invalid Daily Sync Time" {
		t.Fatalf("unexpected diagnostic: %v", resp.Diagnostics[0])
	}
}

func TestConnectionV2ModifyPlanMovedImmutableSecrets(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name        string
		stateValues map[string]interface{}
		secret      string
		wantReplace bool
		wantWarning bool
	}{
		{name: "unchanged migration", stateValues: map[string]interface{}{"host": "old"}, secret: "old"},
		{name: "changed migration", stateValues: map[string]interface{}{"host": "old"}, secret: "new", wantReplace: true},
		{name: "already write-only", stateValues: map[string]interface{}{}, secret: "old"},
		{name: "imported masked migration", stateValues: map[string]interface{}{"host": core.MaskedValue}, secret: "real", wantWarning: true},
	} {
		for _, auth := range []bool{false, true} {
			name, secretsPath := "config_secrets/"+tc.name, configSecretsPath
			if auth {
				name, secretsPath = "auth_secrets/"+tc.name, authSecretsPath
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				ctx := context.Background()
				cache := &sync.Map{}
				slot := metadata.Property{
					Required: []string{"host"}, Properties: map[string]*metadata.Property{
						"host": {Type: "string", Immutable: true},
					},
				}
				meta := &metadata.ConnectorMetadata{Config: slot}
				if auth {
					meta = &metadata.ConnectorMetadata{Auth: slot}
				}
				cache.Store("postgres", meta)
				r := configuredConnectionV2ForValidation(t, false, cache)
				var plan, state model.ConnectionV2ResourceModel
				if auth {
					plan = connectionV2ModifyPlanModel(t, "postgres", "group_id", nil, map[string]interface{}{})
					state = connectionV2ModifyPlanModel(t, "postgres", "group_id", nil, tc.stateValues)
				} else {
					plan = connectionV2ModifyPlanModel(t, "postgres", "group_id", map[string]interface{}{}, nil)
					state = connectionV2ModifyPlanModel(t, "postgres", "group_id", tc.stateValues, nil)
				}
				req := connectionV2ModifyPlanRequest(t, plan, state)
				config := plan
				secrets, diags := core.MapToDynamic(ctx, map[string]interface{}{"host": tc.secret})
				if diags.HasError() {
					t.Fatal(diags)
				}
				if auth {
					config.AuthSecrets = secrets
				} else {
					config.ConfigSecrets = secrets
				}
				req.Config = tfsdk.Config{Raw: connectionV2TerraformValue(t, config), Schema: req.Plan.Schema}
				resp := resource.ModifyPlanResponse{Plan: req.Plan}
				r.ModifyPlan(ctx, req, &resp)
				assertErrorCount(t, resp.Diagnostics, 0)
				if tc.wantReplace {
					assertRequiresReplacePaths(t, resp.RequiresReplace, []path.Path{secretsPath})
					assertWarningCount(t, resp.Diagnostics, 1)
				} else {
					assertRequiresReplacePaths(t, resp.RequiresReplace, nil)
					wantWarnings := 0
					if tc.wantWarning {
						wantWarnings = 1
						assertDiagnosticContains(t, resp.Diagnostics, "Immutable Field Imported Masked")
					}
					assertWarningCount(t, resp.Diagnostics, wantWarnings)
				}
			})
		}
	}
}

func TestConnectionV2ModifyPlanWarnsForRootReplacementFields(t *testing.T) {
	t.Parallel()

	cache := &sync.Map{}
	cache.Store("postgres", &metadata.ConnectorMetadata{})

	r := configuredConnectionV2ForValidation(t, false, cache)
	req := connectionV2ModifyPlanRequest(t,
		connectionV2ModifyPlanModel(t, "postgres", "new_group", nil, nil),
		connectionV2ModifyPlanModel(t, "google_ads", "old_group", nil, nil),
	)

	var resp resource.ModifyPlanResponse
	r.ModifyPlan(context.Background(), req, &resp)

	assertErrorCount(t, resp.Diagnostics, 0)
	assertWarningCount(t, resp.Diagnostics, 2)
	if len(resp.RequiresReplace) != 0 {
		t.Fatalf("resource-level ModifyPlan should not duplicate schema-level root RequiresReplace paths, got %v", resp.RequiresReplace)
	}
	assertDiagnosticContains(t, resp.Diagnostics, "service")
	assertDiagnosticContains(t, resp.Diagnostics, "group_id")
}

func TestConnectionV2ModifyPlanValidatesRequiredFieldsOnCreate(t *testing.T) {
	t.Parallel()

	cache := &sync.Map{}
	cache.Store("google_ads", &metadata.ConnectorMetadata{
		Config: metadata.Property{
			Required: []string{"schema", "table"},
			Properties: map[string]*metadata.Property{
				"schema": {Type: "string"},
				"table":  {Type: "string"},
			},
		},
		Auth: metadata.Property{
			Required: []string{"refresh_token"},
			Properties: map[string]*metadata.Property{
				"refresh_token": {Type: "string"},
			},
		},
	})

	r := configuredConnectionV2ForValidation(t, false, cache)
	req := connectionV2ModifyPlanCreateRequest(t,
		connectionV2ModifyPlanModel(t, "google_ads", "group_id",
			map[string]interface{}{"schema": "app"},
			map[string]interface{}{},
		),
	)

	var resp resource.ModifyPlanResponse
	r.ModifyPlan(context.Background(), req, &resp)

	assertErrorCount(t, resp.Diagnostics, 2)
	assertWarningCount(t, resp.Diagnostics, 0)
}

// A wholly unknown secrets object, e.g. jsondecode of an ephemeral value deferred until apply,
// may hold any required field, so only the other slot is checked.
func TestConnectionV2ModifyPlanDefersRequiredFieldsForUnknownSecrets(t *testing.T) {
	t.Parallel()
	for _, auth := range []bool{false, true} {
		name := "config_secrets"
		if auth {
			name = "auth_secrets"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			cache := &sync.Map{}
			cache.Store("google_ads", &metadata.ConnectorMetadata{
				Config: metadata.Property{
					Required:   []string{"schema"},
					Properties: map[string]*metadata.Property{"schema": {Type: "string"}},
				},
				Auth: metadata.Property{
					Required:   []string{"refresh_token"},
					Properties: map[string]*metadata.Property{"refresh_token": {Type: "string"}},
				},
			})
			r := configuredConnectionV2ForValidation(t, false, cache)
			plan := connectionV2ModifyPlanModel(t, "google_ads", "group_id", map[string]interface{}{}, map[string]interface{}{})
			req := connectionV2ModifyPlanCreateRequest(t, plan)
			config := plan
			if auth {
				config.AuthSecrets = types.DynamicUnknown()
			} else {
				config.ConfigSecrets = types.DynamicUnknown()
			}
			req.Config = tfsdk.Config{Raw: connectionV2TerraformValue(t, config), Schema: req.Plan.Schema}

			var resp resource.ModifyPlanResponse
			r.ModifyPlan(context.Background(), req, &resp)

			// The slot without unknown secrets is still validated.
			assertErrorCount(t, resp.Diagnostics, 1)
			want := `"schema"`
			if !auth {
				want = `"refresh_token"`
			}
			assertDiagnosticContains(t, resp.Diagnostics, want)
		})
	}
}

func TestConnectionV2ModifyPlanAcceptsRequiredFieldsOnCreate(t *testing.T) {
	t.Parallel()

	cache := &sync.Map{}
	cache.Store("google_ads", &metadata.ConnectorMetadata{
		Config: metadata.Property{
			Required: []string{"schema"},
			Properties: map[string]*metadata.Property{
				"schema": {Type: "string"},
			},
		},
	})

	r := configuredConnectionV2ForValidation(t, false, cache)
	req := connectionV2ModifyPlanCreateRequest(t,
		connectionV2ModifyPlanModel(t, "google_ads", "group_id", map[string]interface{}{"schema": "app"}, nil),
	)

	var resp resource.ModifyPlanResponse
	r.ModifyPlan(context.Background(), req, &resp)

	assertNoDiagnostics(t, resp.Diagnostics)
	if len(resp.RequiresReplace) != 0 {
		t.Fatalf("create should not request replacement paths, got %v", resp.RequiresReplace)
	}
}

func TestConnectionV2ModifyPlanDoesNotValidateRequiredFieldsOnUpdate(t *testing.T) {
	t.Parallel()

	cache := &sync.Map{}
	cache.Store("google_ads", &metadata.ConnectorMetadata{
		Config: metadata.Property{
			Required: []string{"schema"},
			Properties: map[string]*metadata.Property{
				"schema": {Type: "string"},
			},
		},
	})

	r := configuredConnectionV2ForValidation(t, false, cache)
	req := connectionV2ModifyPlanRequest(t,
		connectionV2ModifyPlanModel(t, "google_ads", "group_id", map[string]interface{}{}, nil),
		connectionV2ModifyPlanModel(t, "google_ads", "group_id", map[string]interface{}{"schema": "app"}, nil),
	)

	var resp resource.ModifyPlanResponse
	r.ModifyPlan(context.Background(), req, &resp)

	assertNoDiagnostics(t, resp.Diagnostics)
	if len(resp.RequiresReplace) != 0 {
		t.Fatalf("omitting a required field on update should not request replacement, got %v", resp.RequiresReplace)
	}
}

func TestConnectionV2ModifyPlanValidatesRequiredFieldsOnRootReplacement(t *testing.T) {
	t.Parallel()

	cache := &sync.Map{}
	cache.Store("postgres", &metadata.ConnectorMetadata{
		Config: metadata.Property{
			Required: []string{"schema"},
			Properties: map[string]*metadata.Property{
				"schema": {Type: "string"},
			},
		},
	})

	r := configuredConnectionV2ForValidation(t, false, cache)
	req := connectionV2ModifyPlanRequest(t,
		connectionV2ModifyPlanModel(t, "postgres", "group_id", nil, nil),
		connectionV2ModifyPlanModel(t, "google_ads", "group_id", map[string]interface{}{"schema": "existing"}, nil),
	)

	var resp resource.ModifyPlanResponse
	r.ModifyPlan(context.Background(), req, &resp)

	assertErrorCount(t, resp.Diagnostics, 1)
	assertWarningCount(t, resp.Diagnostics, 1)
	assertDiagnosticContains(t, resp.Diagnostics, "schema")
	assertDiagnosticContains(t, resp.Diagnostics, "service")
	if len(resp.RequiresReplace) != 0 {
		t.Fatalf("resource-level ModifyPlan should not duplicate schema-level root RequiresReplace paths, got %v", resp.RequiresReplace)
	}
}

func TestConnectionV2ModifyPlanValidatesRequiredFieldsOnImmutableReplacement(t *testing.T) {
	t.Parallel()

	cache := &sync.Map{}
	cache.Store("google_ads", &metadata.ConnectorMetadata{
		Config: metadata.Property{
			Required: []string{"schema"},
			Properties: map[string]*metadata.Property{
				"account_name": {Type: "string", Immutable: true},
				"schema":       {Type: "string"},
			},
		},
	})

	r := configuredConnectionV2ForValidation(t, false, cache)
	req := connectionV2ModifyPlanRequest(t,
		connectionV2ModifyPlanModel(t, "google_ads", "group_id", map[string]interface{}{"account_name": "new"}, nil),
		connectionV2ModifyPlanModel(t, "google_ads", "group_id", map[string]interface{}{"account_name": "old", "schema": "existing"}, nil),
	)

	var resp resource.ModifyPlanResponse
	r.ModifyPlan(context.Background(), req, &resp)

	assertErrorCount(t, resp.Diagnostics, 1)
	assertWarningCount(t, resp.Diagnostics, 1)
	assertDiagnosticContains(t, resp.Diagnostics, "schema")
	assertRequiresReplacePaths(t, resp.RequiresReplace, []path.Path{path.Root("config").AtName("account_name")})
}

func TestConnectionV2ModifyPlanReportsMetadataFetchFailure(t *testing.T) {
	t.Parallel()

	client := fivetran.New("key", "secret")
	client.SetHttpClient(modifyPlanErrorHTTPClient{})

	r := configuredConnectionV2ForValidationWithClient(t, false, &sync.Map{}, client)
	req := connectionV2ModifyPlanRequest(t,
		connectionV2ModifyPlanModel(t, "google_ads", "group_id", map[string]interface{}{"schema": "new"}, nil),
		connectionV2ModifyPlanModel(t, "google_ads", "group_id", map[string]interface{}{"schema": "old"}, nil),
	)

	var resp resource.ModifyPlanResponse
	r.ModifyPlan(context.Background(), req, &resp)

	assertErrorCount(t, resp.Diagnostics, 1)
}

func TestConnectionV2ModifyPlanSkipPlanTimeValidationBypassesMetadataChecks(t *testing.T) {
	t.Parallel()

	r := configuredConnectionV2ForValidation(t, true, nil)
	req := connectionV2ModifyPlanRequest(t,
		connectionV2ModifyPlanModel(t, "google_ads", "group_id", map[string]interface{}{"schema": "new"}, nil),
		connectionV2ModifyPlanModel(t, "google_ads", "group_id", map[string]interface{}{"schema": "old"}, nil),
	)

	var resp resource.ModifyPlanResponse
	r.ModifyPlan(context.Background(), req, &resp)

	assertNoDiagnostics(t, resp.Diagnostics)
	if len(resp.RequiresReplace) != 0 {
		t.Fatalf("skip_plan_time_validation should bypass metadata-driven replacement checks, got %v", resp.RequiresReplace)
	}
}

func TestConnectionV2ModifyPlanValidatesSchedulingValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		configuredFields func(*model.ConnectionV2ResourceModel)
		plannedFields    func(*model.ConnectionV2ResourceModel)
		stateFields      func(*model.ConnectionV2ResourceModel)
		wantDiagnostic   string
	}{
		{
			name: "omitted fields inherited from state are ignored",
			configuredFields: func(config *model.ConnectionV2ResourceModel) {
				config.SyncFrequency = types.Int64Null()
				config.ScheduleType = types.StringNull()
				config.DailySyncTime = types.StringNull()
			},
			plannedFields: func(plan *model.ConnectionV2ResourceModel) {
				plan.SyncFrequency = types.Int64Value(0)
				plan.ScheduleType = types.StringValue("manual")
				plan.DailySyncTime = types.StringValue("03:00")
			},
			stateFields: func(state *model.ConnectionV2ResourceModel) {
				state.SyncFrequency = types.Int64Value(0)
				state.ScheduleType = types.StringValue("manual")
				state.DailySyncTime = types.StringValue("03:00")
			},
		},
		{
			name: "explicit zero uses stored manual schedule type",
			configuredFields: func(config *model.ConnectionV2ResourceModel) {
				config.SyncFrequency = types.Int64Value(0)
				config.ScheduleType = types.StringNull()
			},
			plannedFields: func(plan *model.ConnectionV2ResourceModel) {
				plan.SyncFrequency = types.Int64Value(0)
				plan.ScheduleType = types.StringValue("manual")
			},
			stateFields: func(state *model.ConnectionV2ResourceModel) {
				state.SyncFrequency = types.Int64Value(0)
				state.ScheduleType = types.StringValue("manual")
			},
			wantDiagnostic: "Continuous Sync Requires Automatic Scheduling",
		},
		{
			name: "resolved zero rejects configured daily time even when plan time validation is skipped",
			configuredFields: func(config *model.ConnectionV2ResourceModel) {
				config.SyncFrequency = types.Int64Unknown()
				config.ScheduleType = types.StringValue("auto")
				config.DailySyncTime = types.StringValue("12:00")
			},
			plannedFields: func(plan *model.ConnectionV2ResourceModel) {
				plan.SyncFrequency = types.Int64Value(0)
				plan.ScheduleType = types.StringValue("auto")
				plan.DailySyncTime = types.StringValue("12:00")
			},
			stateFields: func(state *model.ConnectionV2ResourceModel) {
				state.SyncFrequency = types.Int64Value(60)
				state.ScheduleType = types.StringValue("auto")
			},
			wantDiagnostic: "Invalid Daily Sync Time",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			configured := connectionV2ModifyPlanModel(t, "google_ads", "group_id", nil, nil)
			plan := connectionV2ModifyPlanModel(t, "google_ads", "group_id", nil, nil)
			state := connectionV2ModifyPlanModel(t, "google_ads", "group_id", nil, nil)
			tt.configuredFields(&configured)
			tt.plannedFields(&plan)
			tt.stateFields(&state)

			req := connectionV2ModifyPlanRequest(t, plan, state)
			req.Config.Raw = connectionV2TerraformValue(t, configured)
			r := configuredConnectionV2ForValidation(t, true, &sync.Map{})
			var resp resource.ModifyPlanResponse
			r.ModifyPlan(context.Background(), req, &resp)

			if tt.wantDiagnostic == "" {
				assertNoDiagnostics(t, resp.Diagnostics)
				return
			}
			assertErrorCount(t, resp.Diagnostics, 1)
			assertDiagnosticContains(t, resp.Diagnostics, tt.wantDiagnostic)
		})
	}
}

func TestConnectionV2ModifyPlanSkipsDeleteAndUnknownService(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		req  resource.ModifyPlanRequest
	}{
		{
			name: "delete",
			req: connectionV2ModifyPlanDeleteRequest(t,
				connectionV2ModifyPlanModel(t, "google_ads", "group_id", map[string]interface{}{"schema": "app"}, nil),
			),
		},
		{
			name: "unknown service",
			req: connectionV2ModifyPlanRequest(t,
				connectionV2ModifyPlanModelWithService(t, types.StringUnknown(), "group_id", map[string]interface{}{"schema": "new"}, nil),
				connectionV2ModifyPlanModel(t, "google_ads", "group_id", map[string]interface{}{"schema": "old"}, nil),
			),
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := configuredConnectionV2ForValidation(t, false, &sync.Map{})
			var resp resource.ModifyPlanResponse
			r.ModifyPlan(context.Background(), tt.req, &resp)

			assertNoDiagnostics(t, resp.Diagnostics)
			if len(resp.RequiresReplace) != 0 {
				t.Fatalf("unexpected replacement paths: %v", resp.RequiresReplace)
			}
		})
	}
}

type modifyPlanErrorHTTPClient struct{}

func (modifyPlanErrorHTTPClient) Do(*http.Request) (*http.Response, error) {
	return nil, errors.New("metadata unavailable")
}

func connectionV2ModifyPlanModel(t *testing.T, service, groupID string, config, auth map[string]interface{}) model.ConnectionV2ResourceModel {
	t.Helper()
	return connectionV2ModifyPlanModelWithService(t, types.StringValue(service), groupID, config, auth)
}

func connectionV2ModifyPlanModelWithService(t *testing.T, service types.String, groupID string, config, auth map[string]interface{}) model.ConnectionV2ResourceModel {
	t.Helper()
	ctx := context.Background()

	configValue := types.DynamicNull()
	if config != nil {
		var diags diag.Diagnostics
		configValue, diags = core.MapToDynamic(ctx, config)
		if diags.HasError() {
			t.Fatalf("config dynamic diagnostics: %v", diags)
		}
	}

	authValue := types.DynamicNull()
	if auth != nil {
		var diags diag.Diagnostics
		authValue, diags = core.MapToDynamic(ctx, auth)
		if diags.HasError() {
			t.Fatalf("auth dynamic diagnostics: %v", diags)
		}
	}

	return model.ConnectionV2ResourceModel{
		Id:                       types.StringValue("connection_id"),
		Name:                     types.StringNull(),
		ConnectedBy:              types.StringNull(),
		CreatedAt:                types.StringNull(),
		GroupId:                  types.StringValue(groupID),
		Service:                  service,
		Config:                   configValue,
		Auth:                     authValue,
		SucceededAt:              types.StringNull(),
		FailedAt:                 types.StringNull(),
		ServiceVersion:           types.StringNull(),
		SyncFrequency:            types.Int64Null(),
		ScheduleType:             types.StringNull(),
		PauseAfterTrial:          types.BoolNull(),
		DailySyncTime:            types.StringNull(),
		ConnectCardConfig:        types.ObjectNull(model.ConnectionV2ConnectCardConfigAttrTypes()),
		DestinationSchemaNames:   types.StringNull(),
		DestinationConfiguration: types.ObjectNull(model.ConnectionV2DestinationConfigurationAttrTypes()),
		ProxyAgentId:             types.StringNull(),
		NetworkingMethod:         types.StringNull(),
		HybridDeploymentAgentId:  types.StringNull(),
		PrivateLinkId:            types.StringNull(),
		DataDelaySensitivity:     types.StringNull(),
		DataDelayThreshold:       types.Int64Null(),
		RunSetupTests:            types.BoolNull(),
		TrustCertificates:        types.BoolNull(),
		TrustFingerprints:        types.BoolNull(),
		Status:                   types.ObjectNull(model.ConnectionV2StatusAttrTypes()),
		Schedule:                 types.ObjectNull(model.ConnectionV2ScheduleAttrTypes()),
	}
}

func connectionV2ModifyPlanRequest(t *testing.T, plan, state model.ConnectionV2ResourceModel) resource.ModifyPlanRequest {
	t.Helper()
	schema := fivetranSchema.ConnectionV2ResourceSchema()
	return resource.ModifyPlanRequest{
		Config: tfsdk.Config{
			Raw:    connectionV2TerraformValue(t, plan),
			Schema: schema,
		},
		Plan: tfsdk.Plan{
			Raw:    connectionV2TerraformValue(t, plan),
			Schema: schema,
		},
		State: tfsdk.State{
			Raw:    connectionV2TerraformValue(t, state),
			Schema: schema,
		},
	}
}

func connectionV2ModifyPlanCreateRequest(t *testing.T, plan model.ConnectionV2ResourceModel) resource.ModifyPlanRequest {
	t.Helper()
	schema := fivetranSchema.ConnectionV2ResourceSchema()
	return resource.ModifyPlanRequest{
		Config: tfsdk.Config{
			Raw:    connectionV2TerraformValue(t, plan),
			Schema: schema,
		},
		Plan: tfsdk.Plan{
			Raw:    connectionV2TerraformValue(t, plan),
			Schema: schema,
		},
		State: tfsdk.State{
			Raw:    connectionV2NullTerraformValue(t),
			Schema: schema,
		},
	}
}

func connectionV2ModifyPlanDeleteRequest(t *testing.T, state model.ConnectionV2ResourceModel) resource.ModifyPlanRequest {
	t.Helper()
	schema := fivetranSchema.ConnectionV2ResourceSchema()
	return resource.ModifyPlanRequest{
		Plan: tfsdk.Plan{
			Raw:    connectionV2NullTerraformValue(t),
			Schema: schema,
		},
		State: tfsdk.State{
			Raw:    connectionV2TerraformValue(t, state),
			Schema: schema,
		},
	}
}

func connectionV2TerraformValue(t *testing.T, data model.ConnectionV2ResourceModel) tftypes.Value {
	t.Helper()
	ctx := context.Background()

	var object types.Object
	diags := tfsdk.ValueFrom(ctx, data, types.ObjectType{AttrTypes: model.ConnectionV2ResourceModelAttrTypes()}, &object)
	if diags.HasError() {
		t.Fatalf("ValueFrom diagnostics: %v", diags)
	}

	raw, err := object.ToTerraformValue(ctx)
	if err != nil {
		t.Fatalf("converting model to Terraform value: %v", err)
	}
	return raw
}

func connectionV2NullTerraformValue(t *testing.T) tftypes.Value {
	t.Helper()
	ctx := context.Background()
	schema := fivetranSchema.ConnectionV2ResourceSchema()
	return tftypes.NewValue(schema.Type().TerraformType(ctx), nil)
}

func assertRequiresReplacePaths(t *testing.T, got path.Paths, want []path.Path) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("requires replace paths = %v, want %v", got, want)
	}
	for _, p := range want {
		if !got.Contains(p) {
			t.Fatalf("requires replace paths = %v, missing %s", got, p.String())
		}
	}
}

func assertDiagnosticContains(t *testing.T, diags diag.Diagnostics, text string) {
	t.Helper()
	for _, d := range diags {
		if strings.Contains(d.Detail(), text) || strings.Contains(d.Summary(), text) {
			return
		}
	}
	t.Fatalf("diagnostics %v did not contain %q", diags, text)
}

// Set-typed fields (see core.IsSetTypedField) come back from the API in an arbitrary order. A reorder
// of an immutable one must not force a replacement, since that triggers a historical resync.
func TestConnectionV2ModifyPlanSetTypedImmutableFields(t *testing.T) {
	t.Parallel()

	stringArray := func(immutable bool) *metadata.Property {
		return &metadata.Property{Type: "array", Immutable: immutable, Items: &metadata.Property{Type: "string"}}
	}
	customTablesMeta := func(item *metadata.Property) *metadata.ConnectorMetadata {
		return &metadata.ConnectorMetadata{Config: metadata.Property{Properties: map[string]*metadata.Property{
			"custom_tables": {Type: "array", Items: &metadata.Property{
				Type: "object",
				Properties: map[string]*metadata.Property{
					"table_name":          {Type: "string"},
					"attribution_windows": item,
				},
			}},
		}}}
	}
	customTables := func(windows ...interface{}) map[string]interface{} {
		return map[string]interface{}{"custom_tables": []interface{}{
			map[string]interface{}{"table_name": "t1", "attribution_windows": windows},
		}}
	}

	tests := []struct {
		name        string
		service     string
		planConfig  map[string]interface{}
		stateConfig map[string]interface{}
		meta        *metadata.ConnectorMetadata
		wantPaths   []path.Path
	}{
		{
			name:        "top-level immutable set reordered",
			service:     "facebook_ads",
			planConfig:  map[string]interface{}{"accounts": []interface{}{"a", "b", "c"}},
			stateConfig: map[string]interface{}{"accounts": []interface{}{"c", "a", "b"}},
			meta: &metadata.ConnectorMetadata{Config: metadata.Property{Properties: map[string]*metadata.Property{
				"accounts": stringArray(true),
			}}},
		},
		{
			name:        "top-level immutable set changed",
			service:     "facebook_ads",
			planConfig:  map[string]interface{}{"accounts": []interface{}{"a", "b"}},
			stateConfig: map[string]interface{}{"accounts": []interface{}{"a", "c"}},
			meta: &metadata.ConnectorMetadata{Config: metadata.Property{Properties: map[string]*metadata.Property{
				"accounts": stringArray(true),
			}}},
			wantPaths: []path.Path{path.Root("config").AtName("accounts")},
		},
		{
			name:        "top-level immutable list of another service reordered",
			service:     "google_ads",
			planConfig:  map[string]interface{}{"accounts": []interface{}{"a", "b"}},
			stateConfig: map[string]interface{}{"accounts": []interface{}{"b", "a"}},
			meta: &metadata.ConnectorMetadata{Config: metadata.Property{Properties: map[string]*metadata.Property{
				"accounts": stringArray(true),
			}}},
			wantPaths: []path.Path{path.Root("config").AtName("accounts")},
		},
		{
			name:        "nested immutable set reordered",
			service:     "facebook_ads",
			planConfig:  customTables("CLICK_1D", "CLICK_7D", "VIEW_1D"),
			stateConfig: customTables("VIEW_1D", "CLICK_1D", "CLICK_7D"),
			meta:        customTablesMeta(stringArray(true)),
		},
		{
			name:        "nested immutable set changed",
			service:     "facebook_ads",
			planConfig:  customTables("CLICK_1D", "CLICK_7D"),
			stateConfig: customTables("CLICK_1D", "VIEW_1D"),
			meta:        customTablesMeta(stringArray(true)),
			wantPaths: []path.Path{
				path.Root("config").AtName("custom_tables").AtListIndex(0).AtName("attribution_windows"),
			},
		},
		{
			name:        "set with immutable items reordered",
			service:     "facebook_ads",
			planConfig:  customTables("CLICK_1D", "CLICK_7D", "VIEW_1D"),
			stateConfig: customTables("VIEW_1D", "CLICK_7D", "CLICK_1D"),
			meta: customTablesMeta(&metadata.Property{
				Type:  "array",
				Items: &metadata.Property{Type: "string", Immutable: true},
			}),
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cache := &sync.Map{}
			cache.Store(tt.service, tt.meta)

			r := configuredConnectionV2ForValidation(t, false, cache)
			req := connectionV2ModifyPlanRequest(t,
				connectionV2ModifyPlanModel(t, tt.service, "group_id", tt.planConfig, nil),
				connectionV2ModifyPlanModel(t, tt.service, "group_id", tt.stateConfig, nil),
			)

			var resp resource.ModifyPlanResponse
			r.ModifyPlan(context.Background(), req, &resp)

			assertErrorCount(t, resp.Diagnostics, 0)
			assertWarningCount(t, resp.Diagnostics, len(tt.wantPaths))
			assertRequiresReplacePaths(t, resp.RequiresReplace, tt.wantPaths)
		})
	}
}
