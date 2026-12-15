package model

import (
	"context"
	"fmt"
	"time"

	gfcommon "github.com/fivetran/go-fivetran/common"
	"github.com/fivetran/go-fivetran/connections"
	"github.com/fivetran/go-fivetran/metadata"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ConnectionV2ResourceModel struct {
	Id          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	ConnectedBy types.String `tfsdk:"connected_by"`
	CreatedAt   types.String `tfsdk:"created_at"`
	GroupId     types.String `tfsdk:"group_id"`
	Service     types.String `tfsdk:"service"`

	Config               types.Dynamic `tfsdk:"config"`
	ConfigSecrets        types.Dynamic `tfsdk:"config_secrets"`
	ConfigSecretsVersion types.Int64   `tfsdk:"config_secrets_version"`
	Auth                 types.Dynamic `tfsdk:"auth"`
	AuthSecrets          types.Dynamic `tfsdk:"auth_secrets"`
	AuthSecretsVersion   types.Int64   `tfsdk:"auth_secrets_version"`

	SucceededAt              types.String `tfsdk:"succeeded_at"`
	FailedAt                 types.String `tfsdk:"failed_at"`
	ServiceVersion           types.String `tfsdk:"service_version"`
	SyncFrequency            types.Int64  `tfsdk:"sync_frequency"`
	ScheduleType             types.String `tfsdk:"schedule_type"`
	PauseAfterTrial          types.Bool   `tfsdk:"pause_after_trial"`
	DailySyncTime            types.String `tfsdk:"daily_sync_time"`
	ConnectCardConfig        types.Object `tfsdk:"connect_card_config"`
	DestinationSchemaNames   types.String `tfsdk:"destination_schema_names"`
	DestinationConfiguration types.Object `tfsdk:"destination_configuration"`

	ProxyAgentId            types.String `tfsdk:"proxy_agent_id"`
	NetworkingMethod        types.String `tfsdk:"networking_method"`
	HybridDeploymentAgentId types.String `tfsdk:"hybrid_deployment_agent_id"`
	PrivateLinkId           types.String `tfsdk:"private_link_id"`

	DataDelaySensitivity types.String `tfsdk:"data_delay_sensitivity"`
	DataDelayThreshold   types.Int64  `tfsdk:"data_delay_threshold"`
	DataChecks           types.Bool   `tfsdk:"data_checks"`

	RunSetupTests     types.Bool `tfsdk:"run_setup_tests"`
	TrustCertificates types.Bool `tfsdk:"trust_certificates"`
	TrustFingerprints types.Bool `tfsdk:"trust_fingerprints"`

	Status   types.Object `tfsdk:"status"`
	Schedule types.Object `tfsdk:"schedule"`

	ExternalSecretsManagerId  types.String `tfsdk:"external_secrets_manager_id"`
	ExternalSecretsKeysConfig types.Map    `tfsdk:"external_secrets_keys_config"`
}

func ConnectionV2CodeMessageAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"code":    types.StringType,
		"message": types.StringType,
	}
}

func ConnectionV2StatusAttrTypes() map[string]attr.Type {
	codeMessageType := types.ObjectType{
		AttrTypes: ConnectionV2CodeMessageAttrTypes(),
	}

	return map[string]attr.Type{
		"setup_state":        types.StringType,
		"is_historical_sync": types.BoolType,
		"sync_state":         types.StringType,
		"update_state":       types.StringType,
		"tasks":              types.SetType{ElemType: codeMessageType},
		"warnings":           types.SetType{ElemType: codeMessageType},
	}
}

func ConnectionV2ConnectCardConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"redirect_uri":     types.StringType,
		"hide_setup_guide": types.BoolType,
		"all_fields":       types.BoolType,
	}
}

func ConnectionV2DestinationConfigurationAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"virtual_warehouse": types.StringType,
	}
}

func ConnectionV2ScheduleAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"schedule_type": types.StringType,
		"interval":      types.Int64Type,
		"time_of_day":   types.StringType,
		"days_of_week":  types.SetType{ElemType: types.StringType},
		"cron":          types.StringType,
	}
}

func ConnectionV2ResourceModelAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":                           types.StringType,
		"name":                         types.StringType,
		"connected_by":                 types.StringType,
		"created_at":                   types.StringType,
		"group_id":                     types.StringType,
		"service":                      types.StringType,
		"config":                       types.DynamicType,
		"config_secrets":               types.DynamicType,
		"config_secrets_version":       types.Int64Type,
		"auth":                         types.DynamicType,
		"auth_secrets":                 types.DynamicType,
		"auth_secrets_version":         types.Int64Type,
		"succeeded_at":                 types.StringType,
		"failed_at":                    types.StringType,
		"service_version":              types.StringType,
		"sync_frequency":               types.Int64Type,
		"schedule_type":                types.StringType,
		"pause_after_trial":            types.BoolType,
		"daily_sync_time":              types.StringType,
		"connect_card_config":          types.ObjectType{AttrTypes: ConnectionV2ConnectCardConfigAttrTypes()},
		"destination_schema_names":     types.StringType,
		"destination_configuration":    types.ObjectType{AttrTypes: ConnectionV2DestinationConfigurationAttrTypes()},
		"proxy_agent_id":               types.StringType,
		"networking_method":            types.StringType,
		"hybrid_deployment_agent_id":   types.StringType,
		"private_link_id":              types.StringType,
		"data_delay_sensitivity":       types.StringType,
		"data_delay_threshold":         types.Int64Type,
		"data_checks":                  types.BoolType,
		"run_setup_tests":              types.BoolType,
		"trust_certificates":           types.BoolType,
		"trust_fingerprints":           types.BoolType,
		"status":                       types.ObjectType{AttrTypes: ConnectionV2StatusAttrTypes()},
		"schedule":                     types.ObjectType{AttrTypes: ConnectionV2ScheduleAttrTypes()},
		"external_secrets_manager_id":  types.StringType,
		"external_secrets_keys_config": types.MapType{ElemType: types.StringType},
	}
}

func (d *ConnectionV2ResourceModel) ReadFromCreateResponse(ctx context.Context, resp connections.DetailsWithCustomConfigResponse, meta *metadata.ConnectorMetadata, configMask map[string]interface{}) diag.Diagnostics {
	return d.readFromResponseData(ctx, resp.Data.DetailsResponseDataCommon, resp.Data.Config, meta, configMask)
}

func (d *ConnectionV2ResourceModel) ReadFromResponse(ctx context.Context, resp connections.DetailsWithCustomConfigNoTestsResponse, meta *metadata.ConnectorMetadata, configMask map[string]interface{}) diag.Diagnostics {
	return d.readFromResponseData(ctx, resp.Data.DetailsResponseDataCommon, resp.Data.Config, meta, configMask)
}

func (d *ConnectionV2ResourceModel) ReadFromResponseForImport(ctx context.Context, resp connections.DetailsWithCustomConfigNoTestsResponse, meta *metadata.ConnectorMetadata) diag.Diagnostics {
	diags := d.readFromResponseData(ctx, resp.Data.DetailsResponseDataCommon, resp.Data.Config, meta, resp.Data.Config)
	// Import stores the schedule the API returns, so a configuration with the same schedule plans
	// no change. Other reads keep it only while it is in the plan or state.
	if resp.Data.Schedule != nil {
		d.Schedule = connectionV2ScheduleValue(resp.Data.Schedule, emptyConnectionV2Schedule())
	}
	return diags
}

func emptyConnectionV2Schedule() types.Object {
	values := map[string]attr.Value{}
	for name, attrType := range ConnectionV2ScheduleAttrTypes() {
		switch attrType {
		case types.StringType:
			values[name] = types.StringNull()
		case types.Int64Type:
			values[name] = types.Int64Null()
		default:
			values[name] = types.SetNull(types.StringType)
		}
	}
	return types.ObjectValueMust(ConnectionV2ScheduleAttrTypes(), values)
}

func (d *ConnectionV2ResourceModel) readFromResponseData(ctx context.Context, data connections.DetailsResponseDataCommon, config map[string]interface{}, meta *metadata.ConnectorMetadata, configMask map[string]interface{}) diag.Diagnostics {
	var diags diag.Diagnostics

	d.Id = types.StringValue(data.ID)
	d.Name = types.StringValue(data.Schema)
	d.ConnectedBy = stringValueOrNull(data.ConnectedBy)
	d.CreatedAt = timeValueOrNull(data.CreatedAt)
	d.GroupId = types.StringValue(data.GroupID)
	d.Service = types.StringValue(data.Service)

	d.SucceededAt = timeValueOrNull(data.SucceededAt)
	d.FailedAt = timeValueOrNull(data.FailedAt)
	d.ServiceVersion = intPointerStringValue(data.ServiceVersion)
	d.SyncFrequency = intPointerInt64Value(data.SyncFrequency)
	d.ScheduleType = stringValueOrNull(data.ScheduleType)
	d.PauseAfterTrial = boolPointerValue(data.PauseAfterTrial)
	d.DailySyncTime = stringValueOrNull(data.DailySyncTime)
	d.ConnectCardConfig = connectionV2ConnectCardConfigValue(data.ConnectCardConfig)
	d.DestinationSchemaNames = stringPointerValueOrNull(data.DestinationSchemaNames)
	d.DestinationConfiguration = connectionV2DestinationConfigurationValue(data.DestinationConfiguration)

	d.ProxyAgentId = stringValueOrNull(data.ProxyAgentId)
	d.NetworkingMethod = stringValueOrNull(data.NetworkingMethod)
	d.HybridDeploymentAgentId = stringValueOrNull(data.HybridDeploymentAgentId)
	d.PrivateLinkId = stringValueOrNull(data.PrivateLinkId)

	d.DataDelaySensitivity = stringValueOrNull(data.DataDelaySensitivity)
	d.DataDelayThreshold = intPointerInt64Value(data.DataDelayThreshold)
	d.DataChecks = boolPointerValue(data.DataChecks)
	d.RunSetupTests = boolPointerValue(data.RunSetupTests)
	d.TrustCertificates = boolPointerValue(data.TrustCertificates)
	d.TrustFingerprints = boolPointerValue(data.TrustFingerprints)
	d.Status = connectionV2StatusValue(data.Status)
	d.Schedule = connectionV2ScheduleValue(data.Schedule, d.Schedule)
	d.ExternalSecretsManagerId = stringValueOrNull(data.ExternalSecretsManagerId)
	d.ExternalSecretsKeysConfig = ExternalSecretsKeysConfigValue(data.ExternalSecretsKeysConfig)

	configSlot := (*metadata.Property)(nil)
	if meta != nil {
		configSlot = &meta.Config
	}
	projectedConfig := core.ProjectDynamicWithService(config, configMask, configSlot, data.Service)
	// d.Config is the planned or prior config: keep its type (for example a map from
	// tomap() or a conditional) when it already holds the projected values.
	dynamicConfig, dynamicDiags := core.MapToDynamicWithTemplate(ctx, projectedConfig, d.Config)
	diags.Append(dynamicDiags...)
	if !diags.HasError() {
		d.Config = dynamicConfig
	}

	return diags
}

func stringValueOrNull(value string) types.String {
	if value == "" {
		return types.StringNull()
	}
	return types.StringValue(value)
}

func stringPointerValueOrNull(value *string) types.String {
	if value == nil {
		return types.StringNull()
	}
	return stringValueOrNull(*value)
}

func timeValueOrNull(value time.Time) types.String {
	if value.IsZero() {
		return types.StringNull()
	}
	return types.StringValue(value.String())
}

func intPointerStringValue(value *int) types.String {
	if value == nil {
		return types.StringNull()
	}
	return types.StringValue(fmt.Sprintf("%v", *value))
}

func intPointerInt64Value(value *int) types.Int64 {
	if value == nil {
		return types.Int64Null()
	}
	return types.Int64Value(int64(*value))
}

func boolPointerValue(value *bool) types.Bool {
	if value == nil {
		return types.BoolNull()
	}
	return types.BoolValue(*value)
}

func connectionV2ReadCommonResponse(r gfcommon.CommonResponse) attr.Value {
	result, _ := types.ObjectValue(ConnectionV2CodeMessageAttrTypes(),
		map[string]attr.Value{
			"code":    types.StringValue(r.Code),
			"message": types.StringValue(r.Message),
		})
	return result
}

func connectionV2StatusValue(status connections.StatusResponse) types.Object {
	codeMessageType := types.ObjectType{
		AttrTypes: ConnectionV2CodeMessageAttrTypes(),
	}

	warnings := make([]attr.Value, 0, len(status.Warnings))
	for _, w := range status.Warnings {
		warnings = append(warnings, connectionV2ReadCommonResponse(w))
	}

	tasks := make([]attr.Value, 0, len(status.Tasks))
	for _, t := range status.Tasks {
		tasks = append(tasks, connectionV2ReadCommonResponse(t))
	}

	warningsValue, _ := types.SetValue(codeMessageType, warnings)
	tasksValue, _ := types.SetValue(codeMessageType, tasks)

	result, _ := types.ObjectValue(
		ConnectionV2StatusAttrTypes(),
		map[string]attr.Value{
			"setup_state":        stringValueOrNull(status.SetupState),
			"is_historical_sync": boolPointerValue(status.IsHistoricalSync),
			"sync_state":         stringValueOrNull(status.SyncState),
			"update_state":       stringValueOrNull(status.UpdateState),
			"warnings":           warningsValue,
			"tasks":              tasksValue,
		},
	)

	return result
}

func connectionV2ConnectCardConfigValue(config *connections.ConnectCardConfig) types.Object {
	if config == nil {
		return types.ObjectNull(ConnectionV2ConnectCardConfigAttrTypes())
	}

	result, _ := types.ObjectValue(
		ConnectionV2ConnectCardConfigAttrTypes(),
		map[string]attr.Value{
			"redirect_uri":     stringPointerValueOrNull(config.RedirectUri),
			"hide_setup_guide": boolPointerValue(config.HideSetupGuide),
			"all_fields":       boolPointerValue(config.AllFields),
		},
	)
	return result
}

func connectionV2DestinationConfigurationValue(config *connections.DestinationConfiguration) types.Object {
	if config == nil {
		return types.ObjectNull(ConnectionV2DestinationConfigurationAttrTypes())
	}

	result, _ := types.ObjectValue(
		ConnectionV2DestinationConfigurationAttrTypes(),
		map[string]attr.Value{
			"virtual_warehouse": stringPointerValueOrNull(config.VirtualWarehouse),
		},
	)
	return result
}

func connectionV2ScheduleValue(schedule *connections.ConnectorSchedule, existing types.Object) types.Object {
	if schedule == nil || existing.IsNull() || existing.IsUnknown() {
		return types.ObjectNull(ConnectionV2ScheduleAttrTypes())
	}

	vals := map[string]attr.Value{}

	if schedule.ScheduleType != nil {
		vals["schedule_type"] = types.StringValue(*schedule.ScheduleType)
	} else {
		vals["schedule_type"] = types.StringNull()
	}

	if schedule.Interval != nil {
		vals["interval"] = types.Int64Value(int64(*schedule.Interval))
	} else {
		vals["interval"] = types.Int64Null()
	}

	if schedule.TimeOfDay != nil {
		vals["time_of_day"] = scheduleTimeOfDayValue(*schedule.TimeOfDay, existing)
	} else {
		vals["time_of_day"] = types.StringNull()
	}

	if schedule.Cron != nil {
		vals["cron"] = types.StringValue(*schedule.Cron)
	} else {
		vals["cron"] = types.StringNull()
	}

	if len(schedule.DaysOfWeek) > 0 {
		elems := make([]attr.Value, len(schedule.DaysOfWeek))
		for i, d := range schedule.DaysOfWeek {
			elems[i] = types.StringValue(d)
		}
		vals["days_of_week"] = types.SetValueMust(types.StringType, elems)
	} else {
		vals["days_of_week"] = types.SetNull(types.StringType)
	}

	return types.ObjectValueMust(ConnectionV2ScheduleAttrTypes(), vals)
}

// scheduleTimeOfDayValue returns the time_of_day to store. Fivetran returns the actual sync start
// time, which adds an offset of up to 60 minutes within the requested hour: 02:36:30 for a
// requested 02:00. When the existing value (the plan, or the state on refresh) is the time the
// API's time was started from (see core.TimeOfDayWithinOffset), the existing value is kept. Any
// other API time is stored, so a schedule changed outside Terraform still shows as drift.
func scheduleTimeOfDayValue(remote string, existing types.Object) types.String {
	if prior, ok := existing.Attributes()["time_of_day"].(types.String); ok && !prior.IsNull() && !prior.IsUnknown() {
		if core.TimeOfDayWithinOffset(prior.ValueString(), remote) {
			return prior
		}
	}
	return types.StringValue(remote)
}
