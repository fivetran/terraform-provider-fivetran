package resources

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strings"
	"sync"
	"testing"

	fivetran "github.com/fivetran/go-fivetran"
	"github.com/fivetran/go-fivetran/metadata"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core/model"
	fivetranSchema "github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core/schema"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestValidateDynamicObjectAcceptsKnownFields(t *testing.T) {
	t.Parallel()

	var diags diag.Diagnostics
	validateDynamicObject(map[string]interface{}{
		"schema":  "app",
		"enabled": true,
		"count":   int64(3),
		"mode":    "AllAccounts",
		"nested": map[string]interface{}{
			"table": "events",
		},
		"reports": []interface{}{
			map[string]interface{}{"report_type": "campaign"},
		},
	}, &metadata.Property{
		Properties: map[string]*metadata.Property{
			"schema":  {Type: "string"},
			"enabled": {Type: "boolean"},
			"count":   {Type: "integer"},
			"mode":    {Type: "string", Enum: []string{"AllAccounts", "SpecificAccounts"}},
			"nested": {
				Type: "object",
				Properties: map[string]*metadata.Property{
					"table": {Type: "string"},
				},
			},
			"reports": {
				Type: "array",
				Items: &metadata.Property{
					Type: "object",
					Properties: map[string]*metadata.Property{
						"report_type": {Type: "string"},
					},
				},
			},
		},
	}, path.Root("config"), &diags)

	if diags.HasError() {
		t.Fatalf("unexpected validation errors: %v", diags)
	}
}

func TestValidateDynamicObjectRejectsUnknownField(t *testing.T) {
	t.Parallel()

	var diags diag.Diagnostics
	validateDynamicObject(
		map[string]interface{}{"dog": "good_boy"},
		&metadata.Property{Properties: map[string]*metadata.Property{"schema": {Type: "string"}}},
		path.Root("config"),
		&diags,
	)

	if diags.ErrorsCount() != 1 {
		t.Fatalf("errors = %d, want 1: %v", diags.ErrorsCount(), diags)
	}
}

func TestValidateDynamicObjectRejectsWrongType(t *testing.T) {
	t.Parallel()

	var diags diag.Diagnostics
	validateDynamicObject(
		map[string]interface{}{"schema": true},
		&metadata.Property{Properties: map[string]*metadata.Property{"schema": {Type: "string"}}},
		path.Root("config"),
		&diags,
	)

	if diags.ErrorsCount() != 1 {
		t.Fatalf("errors = %d, want 1: %v", diags.ErrorsCount(), diags)
	}
}

func TestValidateDynamicObjectRejectsInvalidEnum(t *testing.T) {
	t.Parallel()

	var diags diag.Diagnostics
	validateDynamicObject(
		map[string]interface{}{"sync_mode": "Nope"},
		&metadata.Property{Properties: map[string]*metadata.Property{
			"sync_mode": {Type: "string", Enum: []string{"AllAccounts", "SpecificAccounts"}},
		}},
		path.Root("config"),
		&diags,
	)

	if diags.ErrorsCount() != 1 {
		t.Fatalf("errors = %d, want 1: %v", diags.ErrorsCount(), diags)
	}
}

func TestValidateDynamicObjectEnumDiagnosticRedactsConfigSecrets(t *testing.T) {
	t.Parallel()

	const suppliedValue = "rejected-secret-token"
	const redactedDetail = "Value is not allowed. Allowed values: AllAccounts, SpecificAccounts."
	const plainDetail = `Value "rejected-secret-token" is not allowed. Allowed values: AllAccounts, SpecificAccounts.`
	enum := &metadata.Property{Type: "string", Enum: []string{"AllAccounts", "SpecificAccounts"}}
	tests := []struct {
		name       string
		root       path.Path
		value      interface{}
		prop       *metadata.Property
		wantPath   path.Path
		wantDetail string
	}{
		{
			name: "config preserves supplied value", root: path.Root("config"),
			value: suppliedValue, prop: enum,
			wantPath: path.Root("config").AtName("field"), wantDetail: plainDetail,
		},
		{
			name: "auth preserves supplied value", root: path.Root("auth"),
			value: suppliedValue, prop: enum,
			wantPath: path.Root("auth").AtName("field"), wantDetail: plainDetail,
		},
		{
			name: "config_secrets redacts supplied value", root: configSecretsPath,
			value: suppliedValue, prop: enum,
			wantPath: configSecretsPath.AtName("field"), wantDetail: redactedDetail,
		},
		{
			name: "nested secret object", root: configSecretsPath,
			value:    map[string]interface{}{"mode": suppliedValue},
			prop:     &metadata.Property{Type: "object", Properties: map[string]*metadata.Property{"mode": enum}},
			wantPath: configSecretsPath.AtName("field").AtName("mode"), wantDetail: redactedDetail,
		},
		{
			name: "secret array item", root: configSecretsPath,
			value: []interface{}{suppliedValue}, prop: &metadata.Property{Type: "array", Items: enum},
			wantPath: configSecretsPath.AtName("field").AtListIndex(0), wantDetail: redactedDetail,
		},
		{
			name: "secret object inside array", root: configSecretsPath,
			value: []interface{}{map[string]interface{}{"mode": suppliedValue}},
			prop: &metadata.Property{Type: "array", Items: &metadata.Property{
				Type: "object", Properties: map[string]*metadata.Property{"mode": enum},
			}},
			wantPath: configSecretsPath.AtName("field").AtListIndex(0).AtName("mode"), wantDetail: redactedDetail,
		},
		{
			name: "auth_secrets redacts supplied value", root: authSecretsPath,
			value: suppliedValue, prop: enum,
			wantPath: authSecretsPath.AtName("field"), wantDetail: redactedDetail,
		},
		{
			name: "nested auth_secrets object", root: authSecretsPath,
			value:    map[string]interface{}{"mode": suppliedValue},
			prop:     &metadata.Property{Type: "object", Properties: map[string]*metadata.Property{"mode": enum}},
			wantPath: authSecretsPath.AtName("field").AtName("mode"), wantDetail: redactedDetail,
		},
		{
			name: "nested auth_secrets name does not redact ordinary auth", root: path.Root("auth").AtName("auth_secrets"),
			value: suppliedValue, prop: enum,
			wantPath: path.Root("auth").AtName("auth_secrets").AtName("field"), wantDetail: plainDetail,
		},
		{
			name: "nested config_secrets name does not redact ordinary config", root: path.Root("config").AtName("config_secrets"),
			value: suppliedValue, prop: enum,
			wantPath: path.Root("config").AtName("config_secrets").AtName("field"), wantDetail: plainDetail,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var diags diag.Diagnostics
			validateDynamicObject(map[string]interface{}{"field": tt.value}, &metadata.Property{
				Properties: map[string]*metadata.Property{"field": tt.prop},
			}, tt.root, &diags)
			assertErrorCount(t, diags, 1)
			assertWarningCount(t, diags, 0)
			if diags[0].Summary() != "Invalid Dynamic Field Value" || diags[0].Detail() != tt.wantDetail {
				t.Fatalf("unexpected enum diagnostic: %v", diags[0])
			}
			diagnostic, ok := diags[0].(diag.DiagnosticWithPath)
			if !ok || !diagnostic.Path().Equal(tt.wantPath) {
				t.Fatalf("unexpected diagnostic path: %v", diags[0])
			}
		})
	}
}

func TestValidateDynamicValueTypes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		prop       *metadata.Property
		value      interface{}
		wantErrors int
	}{
		{name: "string accepts string", prop: &metadata.Property{Type: "string"}, value: "app"},
		{name: "string rejects bool", prop: &metadata.Property{Type: "string"}, value: true, wantErrors: 1},
		{name: "string rejects int", prop: &metadata.Property{Type: "string"}, value: int64(1), wantErrors: 1},
		{name: "string rejects object", prop: &metadata.Property{Type: "string"}, value: map[string]interface{}{"schema": "app"}, wantErrors: 1},
		{name: "integer accepts int64", prop: &metadata.Property{Type: "integer"}, value: int64(3)},
		{name: "integer accepts exact float64", prop: &metadata.Property{Type: "integer"}, value: float64(3)},
		{name: "integer rejects non-integer float64", prop: &metadata.Property{Type: "integer"}, value: float64(3.5), wantErrors: 1},
		{name: "integer rejects positive infinity", prop: &metadata.Property{Type: "integer"}, value: math.Inf(1), wantErrors: 1},
		{name: "integer rejects negative infinity", prop: &metadata.Property{Type: "integer"}, value: math.Inf(-1), wantErrors: 1},
		{name: "integer rejects NaN", prop: &metadata.Property{Type: "integer"}, value: math.NaN(), wantErrors: 1},
		// A string that parses as the declared type is accepted and sent as that type.
		{name: "integer accepts integer string", prop: &metadata.Property{Type: "integer"}, value: "3"},
		{name: "integer rejects non-integer string", prop: &metadata.Property{Type: "integer"}, value: "3.5", wantErrors: 1},
		{name: "integer rejects string", prop: &metadata.Property{Type: "integer"}, value: "three", wantErrors: 1},
		{name: "number accepts int64", prop: &metadata.Property{Type: "number"}, value: int64(3)},
		{name: "number accepts float64", prop: &metadata.Property{Type: "number"}, value: float64(3.5)},
		{name: "number rejects positive infinity", prop: &metadata.Property{Type: "number"}, value: math.Inf(1), wantErrors: 1},
		{name: "number rejects negative infinity", prop: &metadata.Property{Type: "number"}, value: math.Inf(-1), wantErrors: 1},
		{name: "number rejects NaN", prop: &metadata.Property{Type: "number"}, value: math.NaN(), wantErrors: 1},
		{name: "number accepts number string", prop: &metadata.Property{Type: "number"}, value: "3.5"},
		{name: "number rejects string", prop: &metadata.Property{Type: "number"}, value: "three", wantErrors: 1},
		{name: "number rejects bool", prop: &metadata.Property{Type: "number"}, value: true, wantErrors: 1},
		{name: "boolean accepts bool", prop: &metadata.Property{Type: "boolean"}, value: true},
		{name: "boolean accepts boolean string", prop: &metadata.Property{Type: "boolean"}, value: "true"},
		{name: "boolean rejects string", prop: &metadata.Property{Type: "boolean"}, value: "yes", wantErrors: 1},
		{name: "null rejects non-nullable field", prop: &metadata.Property{Type: "string"}, value: nil, wantErrors: 1},
		{name: "null accepts nullable field", prop: &metadata.Property{Type: "string", Nullable: true}, value: nil},
		{name: "empty metadata type is tolerated", prop: &metadata.Property{Type: ""}, value: map[string]interface{}{"schema": "app"}},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var diags diag.Diagnostics
			validateDynamicValue(tt.value, tt.prop, path.Root("config").AtName("field"), true, &diags)
			assertErrorCount(t, diags, tt.wantErrors)
			assertWarningCount(t, diags, 0)
		})
	}
}

func TestValidateDynamicValueCollections(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		prop       *metadata.Property
		value      interface{}
		wantErrors int
	}{
		{
			name:  "array accepts valid item types",
			prop:  &metadata.Property{Type: "array", Items: &metadata.Property{Type: "string"}},
			value: []interface{}{"one", "two"},
		},
		{
			name:       "array rejects non-array value",
			prop:       &metadata.Property{Type: "array", Items: &metadata.Property{Type: "string"}},
			value:      "not-array",
			wantErrors: 1,
		},
		{
			name:       "array rejects invalid item type",
			prop:       &metadata.Property{Type: "array", Items: &metadata.Property{Type: "string"}},
			value:      []interface{}{"one", true},
			wantErrors: 1,
		},
		{
			name:  "array with nil items skips item validation",
			prop:  &metadata.Property{Type: "array"},
			value: []interface{}{"one", true, map[string]interface{}{"nested": "value"}},
		},
		{
			name: "object accepts nested map",
			prop: &metadata.Property{Type: "object", Properties: map[string]*metadata.Property{
				"table": {Type: "string"},
			}},
			value: map[string]interface{}{"table": "events"},
		},
		{
			name:       "object rejects non-object value",
			prop:       &metadata.Property{Type: "object", Properties: map[string]*metadata.Property{"table": {Type: "string"}}},
			value:      "not-object",
			wantErrors: 1,
		},
		{
			name:       "nested object rejects unknown field",
			prop:       &metadata.Property{Type: "object", Properties: map[string]*metadata.Property{"table": {Type: "string"}}},
			value:      map[string]interface{}{"dog": "good_boy"},
			wantErrors: 1,
		},
		{
			name:       "nested object rejects wrong field type",
			prop:       &metadata.Property{Type: "object", Properties: map[string]*metadata.Property{"table": {Type: "string"}}},
			value:      map[string]interface{}{"table": true},
			wantErrors: 1,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var diags diag.Diagnostics
			validateDynamicValue(tt.value, tt.prop, path.Root("config").AtName("field"), true, &diags)
			assertErrorCount(t, diags, tt.wantErrors)
			assertWarningCount(t, diags, 0)
		})
	}
}

func TestValidateDynamicObjectRejectsUnknownMetadataType(t *testing.T) {
	t.Parallel()

	var diags diag.Diagnostics
	validateDynamicObject(
		map[string]interface{}{"schema": "app"},
		&metadata.Property{Properties: map[string]*metadata.Property{
			"schema": {Type: "wat"},
		}},
		path.Root("config"),
		&diags,
	)

	if diags.ErrorsCount() != 1 {
		t.Fatalf("errors = %d, want 1: %v", diags.ErrorsCount(), diags)
	}
}

func TestValidateDynamicObjectFieldStatuses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		fieldStatus  string
		wantWarnings int
	}{
		{name: "missing status"},
		{name: "general availability", fieldStatus: core.FieldStatusGeneralAvailability},
		{name: "private preview", fieldStatus: core.FieldStatusPrivatePreview, wantWarnings: 1},
		{name: "development", fieldStatus: core.FieldStatusDevelopment, wantWarnings: 1},
		{name: "sunset", fieldStatus: core.FieldStatusSunset, wantWarnings: 1},
		{name: "unknown status", fieldStatus: "some_future_status", wantWarnings: 1},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var diags diag.Diagnostics
			validateDynamicObject(
				map[string]interface{}{"field": "value"},
				&metadata.Property{Properties: map[string]*metadata.Property{
					"field": {Type: "string", FieldStatus: tt.fieldStatus},
				}},
				path.Root("config"),
				&diags,
			)

			assertErrorCount(t, diags, 0)
			assertWarningCount(t, diags, tt.wantWarnings)
		})
	}
}

func TestValidateDynamicObjectWarnsForNonGAFieldStatus(t *testing.T) {
	t.Parallel()

	var diags diag.Diagnostics
	validateDynamicObject(
		map[string]interface{}{"preview_field": "value"},
		&metadata.Property{Properties: map[string]*metadata.Property{
			"preview_field": {Type: "string", FieldStatus: "private_preview"},
		}},
		path.Root("config"),
		&diags,
	)

	if diags.HasError() {
		t.Fatalf("unexpected validation errors: %v", diags)
	}
	if diags.WarningsCount() != 1 {
		t.Fatalf("warnings = %d, want 1: %v", diags.WarningsCount(), diags)
	}
}

func TestConnectionV2ValidateConfigEarlyReturns(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		service types.String
		config  map[string]interface{}
		auth    map[string]interface{}
	}{
		{
			name:    "null config and auth skips metadata fetch",
			service: types.StringValue("google_ads"),
		},
		{
			name:    "empty config and auth skips metadata fetch",
			service: types.StringValue("google_ads"),
			config:  map[string]interface{}{},
			auth:    map[string]interface{}{},
		},
		{
			name:    "null service skips metadata fetch",
			service: types.StringNull(),
			config:  map[string]interface{}{"schema": "app"},
		},
		{
			name:    "unknown service skips metadata fetch",
			service: types.StringUnknown(),
			config:  map[string]interface{}{"schema": "app"},
		},
		{
			name:    "empty service skips metadata fetch",
			service: types.StringValue(""),
			config:  map[string]interface{}{"schema": "app"},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := configuredConnectionV2ForValidation(t, false, &sync.Map{})
			req := connectionV2ValidateConfigRequestWithService(t, tt.service, tt.config, tt.auth)

			var resp resource.ValidateConfigResponse
			r.ValidateConfig(context.Background(), req, &resp)

			assertNoDiagnostics(t, resp.Diagnostics)
		})
	}
}

func TestConnectionV2ValidateConfigSkipsUnknownNestedValue(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	cache := &sync.Map{}
	cache.Store("google_ads", &metadata.ConnectorMetadata{
		Config: metadata.Property{Properties: map[string]*metadata.Property{
			"schema": {Type: "string"},
		}},
	})

	configObject, diags := types.ObjectValue(
		map[string]attr.Type{"schema": types.StringType},
		map[string]attr.Value{"schema": types.StringUnknown()},
	)
	if diags.HasError() {
		t.Fatalf("config object diagnostics: %v", diags)
	}

	r := configuredConnectionV2ForValidation(t, false, cache)
	req := connectionV2ValidateConfigRequestWithDynamic(
		t,
		types.StringValue("google_ads"),
		types.DynamicValue(configObject),
		types.DynamicNull(),
	)

	var resp resource.ValidateConfigResponse
	r.ValidateConfig(ctx, req, &resp)

	assertNoDiagnostics(t, resp.Diagnostics)
}

func TestConnectionV2ValidateConfigUsesMetadataCache(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	cache := &sync.Map{}
	cache.Store("google_ads", &metadata.ConnectorMetadata{
		Config: metadata.Property{Properties: map[string]*metadata.Property{
			"schema":    {Type: "string"},
			"sync_mode": {Type: "string", Enum: []string{"AllAccounts", "SpecificAccounts"}},
		}},
		Auth: metadata.Property{Properties: map[string]*metadata.Property{
			"refresh_token": {Type: "string"},
		}},
	})

	r := configuredConnectionV2ForValidation(t, false, cache)
	req := connectionV2ValidateConfigRequest(t, "google_ads",
		map[string]interface{}{"schema": "app", "sync_mode": "AllAccounts"},
		map[string]interface{}{"refresh_token": "secret"},
	)

	var resp resource.ValidateConfigResponse
	r.ValidateConfig(ctx, req, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected validation errors: %v", resp.Diagnostics)
	}
}

func TestConnectionV2ValidateConfigReportsMetadataFetchFailure(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	client := fivetran.New("key", "secret")
	client.SetHttpClient(errorHTTPClient{})

	r := configuredConnectionV2ForValidationWithClient(t, false, &sync.Map{}, client)
	req := connectionV2ValidateConfigRequest(t, "google_ads",
		map[string]interface{}{"schema": "app"},
		nil,
	)

	var resp resource.ValidateConfigResponse
	r.ValidateConfig(ctx, req, &resp)

	if resp.Diagnostics.ErrorsCount() != 1 {
		t.Fatalf("errors = %d, want 1: %v", resp.Diagnostics.ErrorsCount(), resp.Diagnostics)
	}
}

func TestConnectionV2ValidateConfigSkipsMetadataFetchForEmptyDynamicObjects(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	r := configuredConnectionV2ForValidation(t, false, &sync.Map{})
	req := connectionV2ValidateConfigRequest(t, "google_ads",
		map[string]interface{}{},
		map[string]interface{}{},
	)

	var resp resource.ValidateConfigResponse
	r.ValidateConfig(ctx, req, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected validation errors: %v", resp.Diagnostics)
	}
}

func TestConnectionV2ValidateConfigSkipsWhenUnconfiguredAndUncached(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	r := configuredConnectionV2ForValidation(t, false, &sync.Map{})
	req := connectionV2ValidateConfigRequest(t, "google_ads",
		map[string]interface{}{"schema": "app"},
		nil,
	)

	var resp resource.ValidateConfigResponse
	r.ValidateConfig(ctx, req, &resp)

	if resp.Diagnostics.ErrorsCount() != 0 {
		t.Fatalf("errors = %d, want 0: %v", resp.Diagnostics.ErrorsCount(), resp.Diagnostics)
	}
}

func TestConnectionV2ValidateConfigRejectsContinuousSyncWithManualSchedule(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := configuredConnectionV2ForValidation(t, true, &sync.Map{})

	manualRequest := connectionV2ValidateConfigRequestWithSchedule(
		t,
		types.Int64Value(0),
		types.StringValue("manual"),
	)
	var manualResponse resource.ValidateConfigResponse
	r.ValidateConfig(ctx, manualRequest, &manualResponse)
	assertErrorCount(t, manualResponse.Diagnostics, 1)
	if manualResponse.Diagnostics[0].Summary() != "Continuous Sync Requires Automatic Scheduling" {
		t.Fatalf("unexpected diagnostic: %v", manualResponse.Diagnostics[0])
	}

	autoRequest := connectionV2ValidateConfigRequestWithSchedule(
		t,
		types.Int64Value(0),
		types.StringValue("auto"),
	)
	var autoResponse resource.ValidateConfigResponse
	r.ValidateConfig(ctx, autoRequest, &autoResponse)
	assertNoDiagnostics(t, autoResponse.Diagnostics)

	unknownFrequencyRequest := connectionV2ValidateConfigRequestWithSchedule(
		t,
		types.Int64Unknown(),
		types.StringValue("manual"),
	)
	var unknownFrequencyResponse resource.ValidateConfigResponse
	r.ValidateConfig(ctx, unknownFrequencyRequest, &unknownFrequencyResponse)
	assertNoDiagnostics(t, unknownFrequencyResponse.Diagnostics)
}

func TestConnectionV2ValidateConfigRejectsDailyTimeForContinuousSyncWhenPlanTimeValidationSkipped(t *testing.T) {
	t.Parallel()

	r := configuredConnectionV2ForValidation(t, true, &sync.Map{})
	req := connectionV2ValidateConfigRequestWithScheduleAndDailySyncTime(
		t,
		types.Int64Value(0),
		types.StringValue("auto"),
		types.StringValue("12:00"),
	)

	var resp resource.ValidateConfigResponse
	r.ValidateConfig(context.Background(), req, &resp)

	assertErrorCount(t, resp.Diagnostics, 1)
	if resp.Diagnostics[0].Summary() != "Invalid Daily Sync Time" {
		t.Fatalf("unexpected diagnostic: %v", resp.Diagnostics[0])
	}
}

func TestValidateDailySyncTimeRequiresFrequency1440(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		syncFrequency types.Int64
		wantErrors    int
	}{
		{name: "zero frequency", syncFrequency: types.Int64Value(0), wantErrors: 1},
		{name: "positive non-daily frequency", syncFrequency: types.Int64Value(60), wantErrors: 1},
		{name: "daily frequency", syncFrequency: types.Int64Value(1440)},
		{name: "unknown frequency is deferred", syncFrequency: types.Int64Unknown()},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			data := model.ConnectionV2ResourceModel{
				SyncFrequency: tt.syncFrequency,
				DailySyncTime: types.StringValue("12:00"),
			}
			var diags diag.Diagnostics
			validateDailySyncTime(data, data, &diags)
			assertErrorCount(t, diags, tt.wantErrors)
		})
	}
}

func TestValidateDailySyncTimeRejectsExplicitEmptyAndDefersUnknown(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		configuredTime types.String
		plannedTime    types.String
		syncFrequency  types.Int64
		wantErrors     int
	}{
		{name: "empty with continuous frequency", configuredTime: types.StringValue(""), syncFrequency: types.Int64Value(0), wantErrors: 1},
		{name: "empty with daily frequency", configuredTime: types.StringValue(""), syncFrequency: types.Int64Value(1440), wantErrors: 1},
		{name: "valid daily time", configuredTime: types.StringValue("12:00"), syncFrequency: types.Int64Value(1440)},
		{name: "omitted configuration ignores inherited empty value", configuredTime: types.StringNull(), plannedTime: types.StringValue(""), syncFrequency: types.Int64Value(1440)},
		{name: "unknown expression resolves empty", configuredTime: types.StringUnknown(), plannedTime: types.StringValue(""), syncFrequency: types.Int64Value(1440), wantErrors: 1},
		{name: "unknown expression remains unknown", configuredTime: types.StringUnknown(), plannedTime: types.StringUnknown(), syncFrequency: types.Int64Value(1440)},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			configured := model.ConnectionV2ResourceModel{SyncFrequency: tt.syncFrequency, DailySyncTime: tt.configuredTime}
			planned := model.ConnectionV2ResourceModel{SyncFrequency: tt.syncFrequency, DailySyncTime: tt.plannedTime}
			var diags diag.Diagnostics
			validateDailySyncTime(configured, planned, &diags)
			assertErrorCount(t, diags, tt.wantErrors)
		})
	}
}

func TestConnectionV2ScheduleValidationIgnoresInheritedValues(t *testing.T) {
	t.Parallel()

	configured := model.ConnectionV2ResourceModel{
		SyncFrequency: types.Int64Null(),
		ScheduleType:  types.StringNull(),
		DailySyncTime: types.StringNull(),
	}
	planned := model.ConnectionV2ResourceModel{
		SyncFrequency: types.Int64Value(0),
		ScheduleType:  types.StringValue("manual"),
		DailySyncTime: types.StringValue("03:00"),
	}

	var diags diag.Diagnostics
	validateConnectionV2Schedule(configured, planned, &diags)
	assertNoDiagnostics(t, diags)
}

func TestConnectionV2ScheduleValidationChecksResolvedConfiguredValues(t *testing.T) {
	t.Parallel()

	configured := model.ConnectionV2ResourceModel{
		SyncFrequency: types.Int64Unknown(),
		ScheduleType:  types.StringNull(),
		DailySyncTime: types.StringValue("12:00"),
	}
	planned := model.ConnectionV2ResourceModel{
		SyncFrequency: types.Int64Value(0),
		ScheduleType:  types.StringValue("auto"),
		DailySyncTime: types.StringValue("12:00"),
	}

	var diags diag.Diagnostics
	validateConnectionV2Schedule(configured, planned, &diags)
	assertErrorCount(t, diags, 1)
	if diags[0].Summary() != "Invalid Daily Sync Time" {
		t.Fatalf("unexpected diagnostic: %v", diags[0])
	}
}

func TestConnectionV2ValidateConfigReportsUnexpectedMetadataCacheType(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	cache := &sync.Map{}
	cache.Store("google_ads", "not metadata")

	r := configuredConnectionV2ForValidation(t, false, cache)
	req := connectionV2ValidateConfigRequest(t, "google_ads",
		map[string]interface{}{"schema": "app"},
		nil,
	)

	var resp resource.ValidateConfigResponse
	r.ValidateConfig(ctx, req, &resp)

	if resp.Diagnostics.ErrorsCount() != 1 {
		t.Fatalf("errors = %d, want 1: %v", resp.Diagnostics.ErrorsCount(), resp.Diagnostics)
	}
}

func TestConnectionV2ValidateConfigReportsMetadataValidationErrors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	cache := &sync.Map{}
	cache.Store("google_ads", &metadata.ConnectorMetadata{
		Config: metadata.Property{Properties: map[string]*metadata.Property{
			"sync_mode": {Type: "string", Enum: []string{"AllAccounts", "SpecificAccounts"}},
		}},
	})

	r := configuredConnectionV2ForValidation(t, false, cache)
	req := connectionV2ValidateConfigRequest(t, "google_ads",
		map[string]interface{}{"dog": "good_boy", "sync_mode": true},
		nil,
	)

	var resp resource.ValidateConfigResponse
	r.ValidateConfig(ctx, req, &resp)

	if resp.Diagnostics.ErrorsCount() != 2 {
		t.Fatalf("errors = %d, want 2: %v", resp.Diagnostics.ErrorsCount(), resp.Diagnostics)
	}

	// Allowed values are checked in ModifyPlan, where an unchanged value can be told apart from a
	// new one (validateDynamicEnums).
	req = connectionV2ValidateConfigRequest(t, "google_ads", map[string]interface{}{"sync_mode": "Nope"}, nil)
	resp = resource.ValidateConfigResponse{}
	r.ValidateConfig(ctx, req, &resp)
	if resp.Diagnostics.ErrorsCount() != 0 {
		t.Fatalf("errors = %d, want 0: %v", resp.Diagnostics.ErrorsCount(), resp.Diagnostics)
	}
}

func TestConnectionV2ValidateConfigOverlapDoesNotRequireMetadata(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name           string
		skip           bool
		unknownService bool
		auth           bool // config and secrets are auth and auth_secrets
		config         map[string]interface{}
		secrets        map[string]interface{}
		wantErrors     int
	}{
		{name: "overlap with validation enabled", config: map[string]interface{}{"password": "plain-secret"}, secrets: map[string]interface{}{"password": "write-only-secret"}, wantErrors: 1},
		{name: "overlap with validation disabled", skip: true, config: map[string]interface{}{"password": "plain-secret"}, secrets: map[string]interface{}{"password": "write-only-secret"}, wantErrors: 1},
		{name: "equal values still conflict", skip: true, config: map[string]interface{}{"password": "write-only-secret"}, secrets: map[string]interface{}{"password": "write-only-secret"}, wantErrors: 1},
		{name: "unknown service still conflicts", unknownService: true, config: map[string]interface{}{"password": "plain-secret"}, secrets: map[string]interface{}{"password": "write-only-secret"}, wantErrors: 1},
		{name: "disjoint fields skip metadata", skip: true, config: map[string]interface{}{"host": "db.example.com"}, secrets: map[string]interface{}{"password": "write-only-secret"}},
		{name: "auth overlap with validation enabled", auth: true, config: map[string]interface{}{"client_secret": "plain-secret"}, secrets: map[string]interface{}{"client_secret": "write-only-secret"}, wantErrors: 1},
		{name: "auth overlap with validation disabled", auth: true, skip: true, config: map[string]interface{}{"client_secret": "plain-secret"}, secrets: map[string]interface{}{"client_secret": "write-only-secret"}, wantErrors: 1},
		{name: "auth unknown service still conflicts", auth: true, unknownService: true, config: map[string]interface{}{"client_secret": "plain-secret"}, secrets: map[string]interface{}{"client_secret": "write-only-secret"}, wantErrors: 1},
		{name: "auth disjoint fields skip metadata", auth: true, skip: true, config: map[string]interface{}{"client_id": "id"}, secrets: map[string]interface{}{"client_secret": "write-only-secret"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			httpClient := &overlapValidationHTTPClient{}
			client := fivetran.New("key", "secret")
			client.SetHttpClient(httpClient)
			r := configuredConnectionV2ForValidationWithClient(t, tc.skip, &sync.Map{}, client)
			config, auth := tc.config, map[string]interface{}(nil)
			if tc.auth {
				config, auth = nil, tc.config
			}
			req := connectionV2ValidateConfigRequest(t, "postgres", config, auth)
			var data model.ConnectionV2ResourceModel
			if diags := req.Config.Get(ctx, &data); diags.HasError() {
				t.Fatal(diags)
			}
			secrets, diags := core.MapToDynamic(ctx, tc.secrets)
			if diags.HasError() {
				t.Fatal(diags)
			}
			if tc.auth {
				data.AuthSecrets = secrets
				data.AuthSecretsVersion = types.Int64Value(1)
			} else {
				data.ConfigSecrets = secrets
				data.ConfigSecretsVersion = types.Int64Value(1)
			}
			if tc.unknownService {
				data.Service = types.StringUnknown()
			}
			req.Config.Raw = connectionV2TerraformValue(t, data)
			var resp resource.ValidateConfigResponse
			r.ValidateConfig(ctx, req, &resp)
			assertErrorCount(t, resp.Diagnostics, tc.wantErrors)
			assertWarningCount(t, resp.Diagnostics, 0)
			for _, diagnostic := range resp.Diagnostics {
				if diagnostic.Summary() != "Conflicting Dynamic Field" {
					t.Fatalf("unexpected diagnostic: %v", diagnostic)
				}
				if strings.Contains(diagnostic.Detail(), "plain-secret") || strings.Contains(diagnostic.Detail(), "write-only-secret") {
					t.Fatal("overlap diagnostic disclosed a field value")
				}
			}
			if httpClient.requests != 0 {
				t.Fatalf("local validation made %d API requests", httpClient.requests)
			}
		})
	}
}

type overlapValidationHTTPClient struct{ requests int }

func (c *overlapValidationHTTPClient) Do(*http.Request) (*http.Response, error) {
	c.requests++
	return nil, errors.New("unexpected metadata request")
}

func configuredConnectionV2ForValidation(t *testing.T, skip bool, cache *sync.Map) *connectionV2 {
	t.Helper()

	return configuredConnectionV2ForValidationWithClient(t, skip, cache, nil)
}

func configuredConnectionV2ForValidationWithClient(t *testing.T, skip bool, cache *sync.Map, client *fivetran.Client) *connectionV2 {
	t.Helper()

	r := &connectionV2{}
	var resp resource.ConfigureResponse
	r.Configure(context.Background(), resource.ConfigureRequest{
		ProviderData: &core.ProviderResourceData{
			Client:                 client,
			MetadataCache:          cache,
			SkipPlanTimeValidation: skip,
		},
	}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configure diagnostics: %v", resp.Diagnostics)
	}
	return r
}

type errorHTTPClient struct{}

func (errorHTTPClient) Do(*http.Request) (*http.Response, error) {
	return nil, errors.New("metadata unavailable")
}

func connectionV2ValidateConfigRequest(t *testing.T, service string, config, auth map[string]interface{}) resource.ValidateConfigRequest {
	t.Helper()
	return connectionV2ValidateConfigRequestWithService(t, types.StringValue(service), config, auth)
}

func connectionV2ValidateConfigRequestWithService(t *testing.T, service types.String, config, auth map[string]interface{}) resource.ValidateConfigRequest {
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

	return connectionV2ValidateConfigRequestWithDynamic(t, service, configValue, authValue)
}

func connectionV2ValidateConfigRequestWithDynamic(t *testing.T, service types.String, configValue, authValue types.Dynamic) resource.ValidateConfigRequest {
	t.Helper()
	ctx := context.Background()

	data := model.ConnectionV2ResourceModel{
		Id:                       types.StringNull(),
		Name:                     types.StringNull(),
		ConnectedBy:              types.StringNull(),
		CreatedAt:                types.StringNull(),
		GroupId:                  types.StringValue("group_id"),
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

	var object types.Object
	diags := tfsdk.ValueFrom(ctx, data, types.ObjectType{AttrTypes: model.ConnectionV2ResourceModelAttrTypes()}, &object)
	if diags.HasError() {
		t.Fatalf("ValueFrom diagnostics: %v", diags)
	}

	raw, err := object.ToTerraformValue(ctx)
	if err != nil {
		t.Fatalf("converting config to Terraform value: %v", err)
	}

	return resource.ValidateConfigRequest{
		Config: tfsdk.Config{
			Raw:    raw,
			Schema: fivetranSchema.ConnectionV2ResourceSchema(),
		},
	}
}

func connectionV2ValidateConfigRequestWithSchedule(
	t *testing.T,
	syncFrequency types.Int64,
	scheduleType types.String,
) resource.ValidateConfigRequest {
	return connectionV2ValidateConfigRequestWithScheduleAndDailySyncTime(
		t, syncFrequency, scheduleType, types.StringNull())
}

func connectionV2ValidateConfigRequestWithScheduleAndDailySyncTime(
	t *testing.T,
	syncFrequency types.Int64,
	scheduleType types.String,
	dailySyncTime types.String,
) resource.ValidateConfigRequest {
	t.Helper()
	ctx := context.Background()
	req := connectionV2ValidateConfigRequest(t, "google_ads", nil, nil)

	var data model.ConnectionV2ResourceModel
	diags := req.Config.Get(ctx, &data)
	if diags.HasError() {
		t.Fatalf("reading validation config: %v", diags)
	}
	data.SyncFrequency = syncFrequency
	data.ScheduleType = scheduleType
	data.DailySyncTime = dailySyncTime

	var object types.Object
	diags = tfsdk.ValueFrom(ctx, data, types.ObjectType{AttrTypes: model.ConnectionV2ResourceModelAttrTypes()}, &object)
	if diags.HasError() {
		t.Fatalf("ValueFrom diagnostics: %v", diags)
	}
	raw, err := object.ToTerraformValue(ctx)
	if err != nil {
		t.Fatalf("converting config to Terraform value: %v", err)
	}
	req.Config.Raw = raw
	return req
}

func assertNoDiagnostics(t *testing.T, diags diag.Diagnostics) {
	t.Helper()
	if diags.HasError() || diags.WarningsCount() > 0 {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
}

func assertErrorCount(t *testing.T, diags diag.Diagnostics, want int) {
	t.Helper()
	if diags.ErrorsCount() != want {
		t.Fatalf("errors = %d, want %d: %v", diags.ErrorsCount(), want, diags)
	}
}

func assertWarningCount(t *testing.T, diags diag.Diagnostics, want int) {
	t.Helper()
	if diags.WarningsCount() != want {
		t.Fatalf("warnings = %d, want %d: %v", diags.WarningsCount(), want, diags)
	}
}
