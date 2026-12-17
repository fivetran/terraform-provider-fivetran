package resources

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/fivetran/go-fivetran/metadata"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core/model"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var _ resource.ResourceWithValidateConfig = &connectionV2{}

func (r *connectionV2) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data model.ConnectionV2ResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	validateConnectionV2Schedule(data, data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Overlap is a local configuration error, independent of service metadata.
	configMap, configDiags := core.DynamicToMapPreserveUnknown(ctx, data.Config)
	resp.Diagnostics.Append(configDiags...)
	secretsMap := configSecretsMap(ctx, data.ConfigSecrets, true, &resp.Diagnostics)
	authMap, authDiags := core.DynamicToMapPreserveUnknown(ctx, data.Auth)
	resp.Diagnostics.Append(authDiags...)
	authSecretsMap := configSecretsMap(ctx, data.AuthSecrets, true, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	validateConnectionV2SecretsOverlap(configMap, secretsMap, path.Root("config"), configSecretsPath, &resp.Diagnostics)
	validateConnectionV2SecretsOverlap(authMap, authSecretsMap, path.Root("auth"), authSecretsPath, &resp.Diagnostics)
	if resp.Diagnostics.HasError() || r.GetSkipPlanTimeValidation() {
		return
	}

	if data.Service.IsNull() || data.Service.IsUnknown() || data.Service.ValueString() == "" {
		return
	}

	if len(secretsMap) > 0 && data.ConfigSecretsVersion.IsNull() {
		resp.Diagnostics.AddAttributeWarning(
			path.Root("config_secrets_version"),
			"Missing Config Secrets Version",
			"config_secrets is only sent to the API on create and when config_secrets_version changes. Set config_secrets_version to be able to rotate the secret values later.",
		)
	}
	if len(authSecretsMap) > 0 && data.AuthSecretsVersion.IsNull() {
		resp.Diagnostics.AddAttributeWarning(
			path.Root("auth_secrets_version"),
			"Missing Auth Secrets Version",
			"auth_secrets is only sent to the API on create and when auth_secrets_version changes. Set auth_secrets_version to be able to rotate the secret values later.",
		)
	}
	if len(configMap) == 0 && len(authMap) == 0 && len(secretsMap) == 0 && len(authSecretsMap) == 0 {
		return
	}

	meta, err := r.connectorMetadata(ctx, data.Service.ValueString())
	if err != nil {
		if errors.Is(err, errUnconfiguredClient) {
			return
		}
		resp.Diagnostics.AddError(
			"Unable to Validate Connection V2 Configuration",
			fmt.Sprintf("Unable to fetch metadata for service %q. Terraform cannot safely validate dynamic config/auth fields without metadata. Fix metadata access or set provider skip_plan_time_validation = true to bypass this check temporarily. Original error: %v", data.Service.ValueString(), err),
		)
		return
	}

	// Allowed values in config and auth are checked in ModifyPlan (validateDynamicEnums), where an
	// unchanged value can be told apart from a new one. The secrets attributes are write-only and
	// have no prior value, so they are checked here.
	validateDynamicObjectWithoutEnums(configMap, &meta.Config, path.Root("config"), &resp.Diagnostics)
	validateDynamicObject(secretsMap, &meta.Config, configSecretsPath, &resp.Diagnostics)
	validateDynamicObjectWithoutEnums(authMap, &meta.Auth, path.Root("auth"), &resp.Diagnostics)
	validateDynamicObject(authSecretsMap, &meta.Auth, authSecretsPath, &resp.Diagnostics)
}

func validateConnectionV2Schedule(configured, planned model.ConnectionV2ResourceModel, diags *diag.Diagnostics) {
	validateDailySyncTime(configured, planned, diags)
	if diags.HasError() {
		return
	}
	validateConnectionV2ContinuousSyncSchedule(configured, planned, diags)
}

func validateConnectionV2ContinuousSyncSchedule(
	configured, planned model.ConnectionV2ResourceModel,
	diags *diag.Diagnostics,
) {
	// An omitted Optional+Computed frequency may be carried over from state. It does not
	// represent a request to enable continuous sync, so validate it only when it is configured.
	if configured.SyncFrequency.IsNull() {
		return
	}

	syncFrequency := configured.SyncFrequency
	if syncFrequency.IsUnknown() {
		syncFrequency = planned.SyncFrequency
	}
	if syncFrequency.IsNull() || syncFrequency.IsUnknown() || syncFrequency.ValueInt64() != 0 {
		return
	}

	scheduleType := configured.ScheduleType
	if scheduleType.IsNull() || scheduleType.IsUnknown() {
		scheduleType = planned.ScheduleType
	}
	if !scheduleType.IsNull() && !scheduleType.IsUnknown() && scheduleType.ValueString() == "manual" {
		diags.AddAttributeError(
			path.Root("sync_frequency"),
			"Continuous Sync Requires Automatic Scheduling",
			`sync_frequency = 0 requires schedule_type = "auto". Manual schedules have no sync frequency; omit sync_frequency to keep a manual schedule.`,
		)
		return
	}

	schedule := configured.Schedule
	if schedule.IsUnknown() {
		schedule = planned.Schedule
	}
	hasSchedule := !schedule.IsNull() && !schedule.IsUnknown()

	dailySyncTime := configured.DailySyncTime
	if dailySyncTime.IsUnknown() {
		dailySyncTime = planned.DailySyncTime
	}
	hasDailySyncTime := !dailySyncTime.IsNull() && !dailySyncTime.IsUnknown()
	if !hasSchedule && !hasDailySyncTime {
		return
	}

	diags.AddAttributeError(
		path.Root("sync_frequency"),
		"Invalid Continuous Sync Schedule",
		`sync_frequency = 0 cannot be combined with schedule or daily_sync_time. Remove the other scheduling field to request continuous sync.`,
	)
}

func validateDailySyncTime(configured, planned model.ConnectionV2ResourceModel, diags *diag.Diagnostics) {
	dailySyncTime := configured.DailySyncTime
	if dailySyncTime.IsNull() {
		// The plan may contain a configured value resolved from an expression. A null
		// configuration, however, means an inherited daily time must not be validated.
		return
	}
	if dailySyncTime.IsUnknown() {
		dailySyncTime = planned.DailySyncTime
	}
	if dailySyncTime.IsNull() || dailySyncTime.IsUnknown() {
		return
	}
	if dailySyncTime.ValueString() == "" {
		diags.AddAttributeError(
			path.Root("daily_sync_time"),
			"Invalid Daily Sync Time",
			"daily_sync_time cannot be empty. Omit the attribute or set a valid time when sync_frequency is 1440.",
		)
		return
	}

	syncFrequency := configured.SyncFrequency
	if syncFrequency.IsNull() || syncFrequency.IsUnknown() {
		syncFrequency = planned.SyncFrequency
	}
	if syncFrequency.IsUnknown() {
		return
	}
	if syncFrequency.IsNull() || syncFrequency.ValueInt64() != 1440 {
		diags.AddAttributeError(
			path.Root("daily_sync_time"),
			"Invalid Daily Sync Time",
			"daily_sync_time is only used when sync_frequency is set to 1440. Remove daily_sync_time or set sync_frequency = 1440.",
		)
	}
}

// validateDynamicObject checks values against metadata: known fields, types, nullability and
// allowed values.
func validateDynamicObject(values map[string]interface{}, slot *metadata.Property, root path.Path, diags *diag.Diagnostics) {
	validateDynamicObjectFields(values, slot, root, true, diags)
}

// validateDynamicObjectWithoutEnums is validateDynamicObject without the allowed-values check, for
// values whose allowed values validateDynamicEnums checks at plan time.
func validateDynamicObjectWithoutEnums(values map[string]interface{}, slot *metadata.Property, root path.Path, diags *diag.Diagnostics) {
	validateDynamicObjectFields(values, slot, root, false, diags)
}

func validateDynamicObjectFields(values map[string]interface{}, slot *metadata.Property, root path.Path, checkEnums bool, diags *diag.Diagnostics) {
	if values == nil {
		return
	}
	if slot == nil {
		diags.AddAttributeError(
			root,
			"Unsupported Dynamic Field",
			"Metadata does not define this dynamic object.",
		)
		return
	}

	for name, value := range values {
		prop := core.SlotProp(slot, name)
		fieldPath := root.AtName(name)
		if prop == nil {
			diags.AddAttributeError(
				fieldPath,
				"Unsupported Dynamic Field",
				fmt.Sprintf("Metadata for this service does not define field %q.", name),
			)
			continue
		}

		if !core.IsKnownMetadataFieldStatus(prop.FieldStatus) {
			diags.AddAttributeWarning(
				fieldPath,
				"Unknown Metadata Field Status",
				fmt.Sprintf("Field %q has unknown metadata fieldStatus %q. Terraform will validate the field shape, but the field availability may need provider support in the future.", name, prop.FieldStatus),
			)
		} else if core.ShouldWarnForMetadataFieldStatus(prop) {
			diags.AddAttributeWarning(
				fieldPath,
				"Non-Standard Dynamic Field",
				fmt.Sprintf("Field %q is marked as %q in metadata. It is accepted because the metadata endpoint returned it for this account, but its availability or behavior may change, including potential removal for sunset fields.", name, prop.FieldStatus),
			)
		}

		validateDynamicValue(value, prop, fieldPath, checkEnums, diags)
	}
}

func validateDynamicValue(value interface{}, prop *metadata.Property, valuePath path.Path, checkEnums bool, diags *diag.Diagnostics) {
	if prop == nil {
		return
	}
	if core.IsDynamicUnknownValue(value) {
		return
	}
	if value == nil {
		if prop.Nullable {
			return
		}
		diags.AddAttributeError(
			valuePath,
			"Invalid Dynamic Field Value",
			fmt.Sprintf("Field with metadata type %q does not allow null.", prop.Type),
		)
		return
	}
	// A string that parses as the declared scalar type is accepted; it is sent as that type.
	value = core.CoerceToMetadataType(value, prop)

	switch prop.Type {
	case "string":
		validateStringValue(value, prop, valuePath, checkEnums, diags)
	case "integer":
		if !isIntegerValue(value) {
			addTypeError(valuePath, prop.Type, value, diags)
		}
	case "number":
		if !isNumberValue(value) {
			addTypeError(valuePath, prop.Type, value, diags)
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			addTypeError(valuePath, prop.Type, value, diags)
		}
	case "array":
		items, ok := value.([]interface{})
		if !ok {
			addTypeError(valuePath, prop.Type, value, diags)
			return
		}
		if prop.Items == nil {
			return
		}
		for i, item := range items {
			validateDynamicValue(item, prop.Items, valuePath.AtListIndex(i), checkEnums, diags)
		}
	case "object":
		nested, ok := value.(map[string]interface{})
		if !ok {
			addTypeError(valuePath, prop.Type, value, diags)
			return
		}
		validateDynamicObjectFields(nested, prop, valuePath, checkEnums, diags)
	case "":
		return
	default:
		diags.AddAttributeError(
			valuePath,
			"Unknown Metadata Field Type",
			fmt.Sprintf("Metadata returned unsupported type %q. Expected one of string, integer, number, boolean, array, or object.", prop.Type),
		)
	}
}

func (r *connectionV2) dynamicValidationMaps(ctx context.Context, data model.ConnectionV2ResourceModel, diags *diag.Diagnostics) (map[string]interface{}, map[string]interface{}) {
	configMap, configDiags := core.DynamicToMapPreserveUnknown(ctx, data.Config)
	diags.Append(configDiags...)

	authMap, authDiags := core.DynamicToMapPreserveUnknown(ctx, data.Auth)
	diags.Append(authDiags...)

	return configMap, authMap
}

func validateStringValue(value interface{}, prop *metadata.Property, valuePath path.Path, checkEnums bool, diags *diag.Diagnostics) {
	stringValue, ok := value.(string)
	if !ok {
		addTypeError(valuePath, prop.Type, value, diags)
		return
	}
	if !checkEnums || isAllowedEnumValue(stringValue, prop) {
		return
	}
	diags.AddAttributeError(
		valuePath,
		"Invalid Dynamic Field Value",
		enumValueDetail(stringValue, prop, valuePath)+".",
	)
}

func isAllowedEnumValue(value string, prop *metadata.Property) bool {
	if len(prop.Enum) == 0 {
		return true
	}
	for _, allowed := range prop.Enum {
		if value == allowed {
			return true
		}
	}
	return false
}

// enumValueDetail describes a value that isn't allowed, without a trailing period.
func enumValueDetail(value string, prop *metadata.Property, valuePath path.Path) string {
	// Sensitive attributes do not redact text explicitly included in diagnostics.
	// Inspect the root step so nested objects and array items inherit this protection.
	if isConnectionV2SecretsPath(valuePath) {
		return fmt.Sprintf("Value is not allowed. Allowed values: %s", strings.Join(prop.Enum, ", "))
	}
	return fmt.Sprintf("Value %q is not allowed. Allowed values: %s", value, strings.Join(prop.Enum, ", "))
}

// validateDynamicEnums checks the planned values against the allowed values in metadata. A value
// that isn't allowed is an error when it is new or changed. When it equals the prior value it is
// only a warning: live connections can hold values that metadata no longer lists, such as
// update_method = TELEPORT, and with ignore_changes the plan holds the prior values, so an error
// would fail every plan for a value Terraform doesn't send. stateValues holds only the prior values
// that won't be sent: it is nil on create and on replacement, and the caller leaves out the fields
// an update sends (see withoutPatchedFields), so a legacy value resent with a changed sibling or
// list item is an error too.
func validateDynamicEnums(planValues, stateValues map[string]interface{}, slot *metadata.Property, root path.Path, diags *diag.Diagnostics) {
	if slot == nil {
		return
	}
	for name, value := range planValues {
		prop := core.SlotProp(slot, name)
		if prop == nil {
			continue
		}
		stateValue, inState := stateValues[name]
		validateDynamicEnumValue(value, stateValue, inState, prop, root.AtName(name), diags)
	}
}

func validateDynamicEnumValue(value, stateValue interface{}, inState bool, prop *metadata.Property, valuePath path.Path, diags *diag.Diagnostics) {
	if value == nil || core.IsDynamicUnknownValue(value) {
		return
	}
	switch v := value.(type) {
	case string:
		if prop.Type != "string" || isAllowedEnumValue(v, prop) {
			return
		}
		if stateString, ok := stateValue.(string); inState && ok && stateString == v {
			diags.AddAttributeWarning(
				valuePath,
				"Dynamic Field Value Not Allowed",
				enumValueDetail(v, prop, valuePath)+". The value is unchanged, so Terraform keeps it, but setting it on a new connection or changing it to another value that isn't allowed fails.",
			)
			return
		}
		diags.AddAttributeError(
			valuePath,
			"Invalid Dynamic Field Value",
			enumValueDetail(v, prop, valuePath)+".",
		)
	case map[string]interface{}:
		if prop.Type != "object" {
			return
		}
		stateNested, _ := stateValue.(map[string]interface{})
		validateDynamicEnums(v, stateNested, prop, valuePath, diags)
	case []interface{}:
		if prop.Type != "array" || prop.Items == nil {
			return
		}
		stateItems, _ := stateValue.([]interface{})
		for i, item := range v {
			itemState, itemInState := enumStateItem(item, stateItems, i)
			validateDynamicEnumValue(item, itemState, itemInState, prop.Items, valuePath.AtListIndex(i), diags)
		}
	}
}

// enumStateItem returns the prior value to compare item i of a list with. A string is unchanged
// when the prior list holds it anywhere, because set-typed lists can be reordered; any other item
// is compared with the prior item at the same index.
func enumStateItem(item interface{}, stateItems []interface{}, i int) (interface{}, bool) {
	if s, ok := item.(string); ok {
		for _, stateItem := range stateItems {
			if stateItem == s {
				return s, true
			}
		}
		return nil, false
	}
	if i < len(stateItems) {
		return stateItems[i], true
	}
	return nil, false
}

func addTypeError(valuePath path.Path, expected string, value interface{}, diags *diag.Diagnostics) {
	diags.AddAttributeError(
		valuePath,
		"Invalid Dynamic Field Type",
		fmt.Sprintf("Expected metadata type %q, got Terraform value type %T.", expected, value),
	)
}

func isIntegerValue(value interface{}) bool {
	switch v := value.(type) {
	case int, int8, int16, int32, int64:
		return true
	case uint, uint8, uint16, uint32, uint64:
		return true
	case float32:
		f := float64(v)
		return isFiniteFloat(f) && math.Trunc(f) == f
	case float64:
		return isFiniteFloat(v) && math.Trunc(v) == v
	default:
		return false
	}
}

func isNumberValue(value interface{}) bool {
	switch v := value.(type) {
	case int, int8, int16, int32, int64:
		return true
	case uint, uint8, uint16, uint32, uint64:
		return true
	case float32:
		return isFiniteFloat(float64(v))
	case float64:
		return isFiniteFloat(v)
	default:
		return false
	}
}

func isFiniteFloat(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

// isConnectionV2SecretsPath reports whether valuePath is inside config_secrets or auth_secrets.
func isConnectionV2SecretsPath(valuePath path.Path) bool {
	steps := valuePath.Steps()
	if len(steps) == 0 {
		return false
	}
	return steps[0].Equal(path.PathStepAttributeName("config_secrets")) ||
		steps[0].Equal(path.PathStepAttributeName("auth_secrets"))
}
