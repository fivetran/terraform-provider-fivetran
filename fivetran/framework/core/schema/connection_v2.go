package schema

import (
	"context"
	"fmt"

	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func ConnectionV2ResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Attributes: ConnectionV2ResourceAttributes(),
		Version:    0,
	}
}

func ConnectionV2ResourceAttributes() map[string]resourceSchema.Attribute {
	attributes := map[string]resourceSchema.Attribute{
		"id": resourceSchema.StringAttribute{
			Computed:    true,
			Description: "The unique identifier for the connection within the Fivetran system.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"name": resourceSchema.StringAttribute{
			Computed:    true,
			Description: "The connection's name.",
			PlanModifiers: []planmodifier.String{
				// Set by the API and never changed by an update.
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"connected_by": resourceSchema.StringAttribute{
			Computed:    true,
			Description: "The unique identifier of the user who created the connection in your account.",
			PlanModifiers: []planmodifier.String{
				// Set by the API and never changed by an update.
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"created_at": resourceSchema.StringAttribute{
			Computed:    true,
			Description: "The timestamp of the time the connection was created in your account.",
			PlanModifiers: []planmodifier.String{
				// Set by the API and never changed by an update.
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"group_id": resourceSchema.StringAttribute{
			Required:    true,
			Description: "The unique identifier for the Group (Destination) within the Fivetran system. Changing this forces the connection to be replaced.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"service": resourceSchema.StringAttribute{
			Required:    true,
			Description: "The connection service type (e.g., `postgres`, `mysql`, `s3`, `snowflake`). Changing this forces the connection to be replaced.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"config": resourceSchema.DynamicAttribute{
			Optional:    true,
			Computed:    true,
			Description: "Service-specific connection configuration. The accepted fields are defined by connector metadata at runtime.",
		},
		"config_secrets": resourceSchema.DynamicAttribute{
			Optional:    true,
			Sensitive:   true,
			WriteOnly:   true,
			Description: "Write-only service-specific connection configuration fields, merged with `config` when sent to the API. Accepts ephemeral values and is never stored in the plan or state. A field must not be set in both `config` and `config_secrets`. Mutable fields are sent on migration from `config` or when `config_secrets_version` changes. Immutable and read-only fields are excluded from updates. Requires Terraform 1.11 or later. See [Secrets in config](#secrets-in-config).",
		},
		"config_secrets_version": resourceSchema.Int64Attribute{
			Optional:    true,
			Description: "Version of `config_secrets`. Change it to send the current mutable `config_secrets` values to the API.",
		},
		"auth": resourceSchema.DynamicAttribute{
			Optional:    true,
			Sensitive:   true,
			Description: "Service-specific authorization configuration. The accepted fields are defined by connector metadata at runtime.",
		},
		"auth_secrets": resourceSchema.DynamicAttribute{
			Optional:    true,
			Sensitive:   true,
			WriteOnly:   true,
			Description: "Write-only service-specific authorization fields, merged with `auth` when sent to the API. Accepts ephemeral values and is never stored in the plan or state. A field must not be set in both `auth` and `auth_secrets`. Mutable fields are sent on migration from `auth` or when `auth_secrets_version` changes. Immutable and read-only fields are excluded from updates. Requires Terraform 1.11 or later. See [Secrets in auth](#secrets-in-auth).",
		},
		"auth_secrets_version": resourceSchema.Int64Attribute{
			Optional:    true,
			Description: "Version of `auth_secrets`. Change it to send the current mutable `auth_secrets` values to the API.",
		},
		"succeeded_at": resourceSchema.StringAttribute{
			Computed:    true,
			Description: "The timestamp of the time the connection sync succeeded last time.",
		},
		"failed_at": resourceSchema.StringAttribute{
			Computed:    true,
			Description: "The timestamp of the time the connection sync failed last time.",
		},
		"service_version": resourceSchema.StringAttribute{
			Computed:    true,
			Description: "The connection type version within the Fivetran system.",
			PlanModifiers: []planmodifier.String{
				// Set by the API and never changed by an update.
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"sync_frequency": resourceSchema.Int64Attribute{
			Optional:    true,
			Computed:    true,
			Description: "The connection sync frequency in minutes. Set to `0` for continuous sync on eligible connections with `schedule_type = \"auto\"` when enabled. Manual schedules have no sync frequency; omit this attribute when `schedule_type = \"manual\"`. Continuous sync is unavailable for Hybrid Deployment or connections with transformations. Omitting this attribute does not enable continuous sync. Can't be set together with `schedule`, which is the recommended way to set the schedule.",
			PlanModifiers: []planmodifier.Int64{
				syncFrequencyUseStateForUnknown{},
			},
		},
		"schedule_type": resourceSchema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Description: "The connection schedule configuration type. Supported values: `auto`, `manual`.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"pause_after_trial": resourceSchema.BoolAttribute{
			Optional:    true,
			Computed:    true,
			Description: "Whether the connection should be paused after the free trial period has ended.",
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
		"daily_sync_time": resourceSchema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Description: "Sync start time. Only used when `sync_frequency` is `1440`. Can't be set together with `schedule`, which is the recommended way to set the schedule.",
			PlanModifiers: []planmodifier.String{
				dailySyncTimeUseStateForUnknown{},
			},
		},
		"connect_card_config": resourceSchema.SingleNestedAttribute{
			Optional:    true,
			Description: "Configuration for the interactive Connect Card setup flow.",
			Attributes: map[string]resourceSchema.Attribute{
				"redirect_uri": resourceSchema.StringAttribute{
					Optional:    true,
					Sensitive:   true,
					Description: "URI where the Connect Card flow redirects after setup.",
					PlanModifiers: []planmodifier.String{
						stringplanmodifier.RequiresReplace(),
					},
				},
				"hide_setup_guide": resourceSchema.BoolAttribute{
					Optional:    true,
					Description: "Whether to hide the setup guide in the Connect Card flow.",
					PlanModifiers: []planmodifier.Bool{
						boolplanmodifier.RequiresReplace(),
					},
				},
				"all_fields": resourceSchema.BoolAttribute{
					Optional:    true,
					Description: "Whether Connect Card should show all setup fields.",
					PlanModifiers: []planmodifier.Bool{
						boolplanmodifier.RequiresReplace(),
					},
				},
			},
		},
		"destination_schema_names": resourceSchema.StringAttribute{
			Required:    true,
			Description: "Defines how schema names appear in the destination. Supported values: `FIVETRAN_NAMING`, `SOURCE_NAMING`. Changing this forces the connection to be replaced.",
			Validators: []validator.String{
				stringvalidator.OneOf("FIVETRAN_NAMING", "SOURCE_NAMING"),
			},
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"destination_configuration": resourceSchema.SingleNestedAttribute{
			Optional:    true,
			Computed:    true,
			Description: "Destination-specific configuration for the connection.",
			Attributes: map[string]resourceSchema.Attribute{
				"virtual_warehouse": resourceSchema.StringAttribute{
					Optional:    true,
					Computed:    true,
					Description: "Destination virtual warehouse used by the connection.",
					PlanModifiers: []planmodifier.String{
						stringplanmodifier.UseStateForUnknown(),
					},
				},
			},
		},
		"proxy_agent_id": resourceSchema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Description: "The ID of the proxy agent to use. Required when `networking_method` is `ProxyAgent`.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"networking_method": resourceSchema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Description: "The networking method for the connection. Possible values: `Directly`, `SshTunnel`, `ProxyAgent`, `PrivateLink`.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"hybrid_deployment_agent_id": resourceSchema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Description: "The hybrid deployment agent ID for the group the connection belongs to.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"private_link_id": resourceSchema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Description: "The private link ID. Required when `networking_method` is `PrivateLink`.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"data_delay_sensitivity": resourceSchema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Description: "The level of data delay notification threshold. Possible values: `LOW`, `NORMAL`, `HIGH`, `CUSTOM`, `SYNC_FREQUENCY`.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"data_delay_threshold": resourceSchema.Int64Attribute{
			Optional:    true,
			Computed:    true,
			Description: "Custom sync delay notification threshold in minutes. Only used when `data_delay_sensitivity` is `CUSTOM`.",
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.UseStateForUnknown(),
			},
		},
		"data_checks": resourceSchema.BoolAttribute{
			Optional:    true,
			Computed:    true,
			Description: "Specifies whether data validation is enabled for the connection.",
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
		"run_setup_tests": resourceSchema.BoolAttribute{
			Optional:    true,
			Computed:    true,
			Description: "Whether to run setup tests when creating or updating the connection.",
		},
		"trust_certificates": resourceSchema.BoolAttribute{
			Optional:    true,
			Computed:    true,
			Description: "Whether Fivetran should trust certificates automatically.",
		},
		"trust_fingerprints": resourceSchema.BoolAttribute{
			Optional:    true,
			Computed:    true,
			Description: "Whether Fivetran should trust SSH fingerprints automatically.",
		},
		"status":   connectionV2StatusAttribute(),
		"schedule": connectionV2ScheduleAttribute(),
	}

	return attributes
}

func connectionV2StatusAttribute() resourceSchema.SingleNestedAttribute {
	return resourceSchema.SingleNestedAttribute{
		Computed:    true,
		Description: "The current connection status (setup state, sync state, tasks, and warnings).",
		Attributes: map[string]resourceSchema.Attribute{
			"setup_state": resourceSchema.StringAttribute{
				Computed:    true,
				Description: "The current setup state of the connection.",
			},
			"is_historical_sync": resourceSchema.BoolAttribute{
				Computed:    true,
				Description: "Whether the connection should be triggered to re-sync all historical data on the next scheduled sync.",
			},
			"sync_state": resourceSchema.StringAttribute{
				Computed:    true,
				Description: "The current sync state of the connection.",
			},
			"update_state": resourceSchema.StringAttribute{
				Computed:    true,
				Description: "The current data update state of the connection.",
			},
			"tasks":    connectionV2CodeMessageSetAttribute("The collection of tasks for the connection."),
			"warnings": connectionV2CodeMessageSetAttribute("The collection of warnings for the connection."),
		},
	}
}

func connectionV2CodeMessageSetAttribute(description string) resourceSchema.SetNestedAttribute {
	return resourceSchema.SetNestedAttribute{
		Computed:    true,
		Description: description,
		NestedObject: resourceSchema.NestedAttributeObject{
			Attributes: map[string]resourceSchema.Attribute{
				"code": resourceSchema.StringAttribute{
					Computed:    true,
					Description: "Code.",
				},
				"message": resourceSchema.StringAttribute{
					Computed:    true,
					Description: "Message.",
				},
			},
		},
	}
}

func connectionV2ScheduleAttribute() resourceSchema.SingleNestedAttribute {
	return resourceSchema.SingleNestedAttribute{
		Optional:    true,
		Computed:    true,
		Description: "The connection schedule configuration. This is the recommended way to set the schedule. It can't be set together with `sync_frequency` or `daily_sync_time`, because both would set the schedule in the same update.",
		Validators: []validator.Object{
			objectvalidator.ConflictsWith(path.MatchRoot("sync_frequency"), path.MatchRoot("daily_sync_time")),
			scheduleTypeRequiredValidator{},
		},
		Attributes: map[string]resourceSchema.Attribute{
			"schedule_type": resourceSchema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The schedule type. Supported values: `INTERVAL`, `TIME_OF_DAY`, `CRON`, `MANUAL`. Required when `schedule` is set.",
				Validators: []validator.String{
					stringvalidator.OneOf("INTERVAL", "TIME_OF_DAY", "CRON", "MANUAL"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"interval": resourceSchema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The interval in minutes between syncs. Required when `schedule_type` is `INTERVAL`.",
				PlanModifiers: []planmodifier.Int64{
					scheduleFieldUseStateForUnknown{},
				},
			},
			"time_of_day": resourceSchema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The time of day to start syncs, in whole hours from `00:00` to `23:00`. Required when `schedule_type` is `TIME_OF_DAY`. Fivetran starts the sync at an offset of up to 60 minutes within this hour and returns that actual start time; Terraform treats a start time within the configured hour as the configured time.",
				Validators: []validator.String{
					stringvalidator.OneOf("00:00", "01:00", "02:00", "03:00", "04:00", "05:00", "06:00", "07:00", "08:00", "09:00", "10:00", "11:00",
						"12:00", "13:00", "14:00", "15:00", "16:00", "17:00", "18:00", "19:00", "20:00", "21:00", "22:00", "23:00"),
				},
				PlanModifiers: []planmodifier.String{
					scheduleFieldUseStateForUnknown{},
					timeOfDayOffsetPlanModifier{},
				},
			},
			"days_of_week": resourceSchema.SetAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Description: "The days of the week to run syncs, with `schedule_type` `INTERVAL` or `TIME_OF_DAY`. Supported values: `MONDAY`, `TUESDAY`, `WEDNESDAY`, `THURSDAY`, `FRIDAY`, `SATURDAY`, `SUNDAY`. It can't be empty: to sync every day, list all seven days.",
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
					setvalidator.ValueStringsAre(stringvalidator.OneOf("MONDAY", "TUESDAY", "WEDNESDAY", "THURSDAY", "FRIDAY", "SATURDAY", "SUNDAY")),
				},
				PlanModifiers: []planmodifier.Set{
					scheduleFieldUseStateForUnknown{},
				},
			},
			"cron": resourceSchema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The cron expression for the sync schedule. Required when `schedule_type` is `CRON`.",
				PlanModifiers: []planmodifier.String{
					scheduleFieldUseStateForUnknown{},
				},
			},
		},
	}
}

// timeOfDayOffsetPlanModifier plans the stored schedule time_of_day when the configured time is the
// one Fivetran started it from (see core.TimeOfDayWithinOffset). Fivetran stores the actual sync
// start time, within the requested hour, and import stores what it returns: 02:36:30 for a
// configured 02:00. That is the same schedule, so the plan keeps the stored value instead of an
// update.
type timeOfDayOffsetPlanModifier struct{}

func (timeOfDayOffsetPlanModifier) Description(context.Context) string {
	return "Keeps the stored time when it is in the configured hour."
}

func (m timeOfDayOffsetPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (timeOfDayOffsetPlanModifier) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.StateValue.IsNull() || req.StateValue.IsUnknown() || req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if req.ConfigValue.Equal(req.StateValue) {
		return
	}
	if core.TimeOfDayWithinOffset(req.ConfigValue.ValueString(), req.StateValue.ValueString()) {
		resp.PlanValue = req.StateValue
	}
}

// scheduleFieldUseStateForUnknown is UseStateForUnknown for a schedule field that applies to some
// schedule types only (interval, time_of_day, days_of_week, cron). The stored value is kept only
// while schedule_type stays the same: after a change, for example from TIME_OF_DAY to CRON, a stored
// time_of_day no longer applies, so it stays unknown, isn't sent, and takes what the API returns.
type scheduleFieldUseStateForUnknown struct{}

// syncFrequencyUseStateForUnknown keeps the stored frequency while the schedule stays the same.
type syncFrequencyUseStateForUnknown struct{}

// dailySyncTimeUseStateForUnknown keeps the stored time only when the frequency and schedule
// remain unchanged. A daily time does not apply to continuous sync or manual schedules.
type dailySyncTimeUseStateForUnknown struct{}

func (dailySyncTimeUseStateForUnknown) Description(context.Context) string {
	return "Keeps the stored daily sync time while its frequency and schedule are unchanged."
}

func (m dailySyncTimeUseStateForUnknown) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (dailySyncTimeUseStateForUnknown) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if !keepStoredTopLevelScheduleField(ctx, req.Path, req.Config, req.State, req.PlanValue.IsUnknown(), req.ConfigValue.IsUnknown()) {
		return
	}

	var configuredFrequency, storedFrequency types.Int64
	if diags := req.Config.GetAttribute(ctx, path.Root("sync_frequency"), &configuredFrequency); diags.HasError() {
		return
	}
	if diags := req.State.GetAttribute(ctx, path.Root("sync_frequency"), &storedFrequency); diags.HasError() {
		return
	}
	if configuredFrequency.IsUnknown() || (!configuredFrequency.IsNull() && !configuredFrequency.Equal(storedFrequency)) {
		return
	}

	resp.PlanValue = req.StateValue
}

func (syncFrequencyUseStateForUnknown) Description(context.Context) string {
	return "Keeps the stored frequency while the schedule is unchanged."
}

func (m syncFrequencyUseStateForUnknown) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (syncFrequencyUseStateForUnknown) PlanModifyInt64(ctx context.Context, req planmodifier.Int64Request, resp *planmodifier.Int64Response) {
	if keepStoredTopLevelScheduleField(ctx, req.Path, req.Config, req.State, req.PlanValue.IsUnknown(), req.ConfigValue.IsUnknown()) {
		resp.PlanValue = req.StateValue
	}
}

// The API derives sync_frequency and daily_sync_time from the nested schedule. When it
// changes, leave both unknown so the post-update read can supply the new values.
func keepStoredTopLevelScheduleField(ctx context.Context, fieldPath path.Path, config tfsdk.Config, state tfsdk.State, planUnknown, configUnknown bool) bool {
	if !keepStoredScheduleField(ctx, fieldPath, config, state, planUnknown, configUnknown) {
		return false
	}
	var configured, stored types.Object
	if d := config.GetAttribute(ctx, path.Root("schedule"), &configured); d.HasError() {
		return false
	}
	if configured.IsNull() {
		return true
	}
	if d := state.GetAttribute(ctx, path.Root("schedule"), &stored); d.HasError() {
		return false
	}
	return configuredScheduleMatchesState(configured, stored)
}

// configuredScheduleMatchesState compares only schedule fields that the configuration sets.
// The API can return computed defaults such as all seven days, and its time_of_day includes the
// start offset within the configured hour. Neither should make the top-level derived schedule
// fields remain unknown when the configured schedule is otherwise unchanged.
func configuredScheduleMatchesState(configured, stored types.Object) bool {
	if configured.IsNull() {
		return true
	}
	if configured.IsUnknown() || stored.IsNull() || stored.IsUnknown() {
		return false
	}

	storedAttributes := stored.Attributes()
	for name, configuredValue := range configured.Attributes() {
		if configuredValue.IsNull() {
			continue
		}
		if configuredValue.IsUnknown() {
			return false
		}

		storedValue, ok := storedAttributes[name]
		if !ok || storedValue.IsNull() || storedValue.IsUnknown() {
			return false
		}
		if name == "time_of_day" {
			configuredTime, configuredIsString := configuredValue.(types.String)
			storedTime, storedIsString := storedValue.(types.String)
			if configuredIsString && storedIsString && core.TimeOfDayWithinOffset(configuredTime.ValueString(), storedTime.ValueString()) {
				continue
			}
		}
		if !configuredValue.Equal(storedValue) {
			return false
		}
	}
	return true
}

func (scheduleFieldUseStateForUnknown) Description(context.Context) string {
	return "Keeps the stored value while the schedule type is unchanged."
}

func (m scheduleFieldUseStateForUnknown) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (scheduleFieldUseStateForUnknown) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if keepStoredScheduleField(ctx, req.Path, req.Config, req.State, req.PlanValue.IsUnknown(), req.ConfigValue.IsUnknown()) {
		resp.PlanValue = req.StateValue
	}
}

func (scheduleFieldUseStateForUnknown) PlanModifyInt64(ctx context.Context, req planmodifier.Int64Request, resp *planmodifier.Int64Response) {
	if keepStoredScheduleField(ctx, req.Path, req.Config, req.State, req.PlanValue.IsUnknown(), req.ConfigValue.IsUnknown()) {
		resp.PlanValue = req.StateValue
	}
}

func (scheduleFieldUseStateForUnknown) PlanModifySet(ctx context.Context, req planmodifier.SetRequest, resp *planmodifier.SetResponse) {
	if keepStoredScheduleField(ctx, req.Path, req.Config, req.State, req.PlanValue.IsUnknown(), req.ConfigValue.IsUnknown()) {
		resp.PlanValue = req.StateValue
	}
}

// keepStoredScheduleField applies UseStateForUnknown's rules (an existing resource, an unknown
// plan, a value that isn't unknown in the configuration; a stored null is kept too), and requires
// schedule_type to stay the same: it is unchanged when the configuration leaves it out, because
// the plan then keeps the stored type.
func keepStoredScheduleField(ctx context.Context, fieldPath path.Path, config tfsdk.Config, state tfsdk.State, planUnknown, configUnknown bool) bool {
	if state.Raw.IsNull() || !planUnknown || configUnknown {
		return false
	}
	typePath := fieldPath.ParentPath().AtName("schedule_type")
	var configured, stored types.String
	if d := config.GetAttribute(ctx, typePath, &configured); d.HasError() {
		return false
	}
	if d := state.GetAttribute(ctx, typePath, &stored); d.HasError() {
		return false
	}
	if configured.IsNull() {
		return true
	}
	return !configured.IsUnknown() && configured.Equal(stored)
}

// scheduleTypeRequiredValidator requires schedule_type in a configured schedule: without it, for
// example schedule = {}, there is nothing to send.
type scheduleTypeRequiredValidator struct{}

func (scheduleTypeRequiredValidator) Description(context.Context) string {
	return "schedule_type must be set when schedule is set."
}

func (v scheduleTypeRequiredValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (scheduleTypeRequiredValidator) ValidateObject(_ context.Context, req validator.ObjectRequest, resp *validator.ObjectResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if scheduleType, ok := req.ConfigValue.Attributes()["schedule_type"]; ok && !scheduleType.IsNull() {
		return
	}
	resp.Diagnostics.AddAttributeError(
		req.Path.AtName("schedule_type"),
		"Missing Schedule Type",
		fmt.Sprintf("%s requires schedule_type, for example schedule_type = \"TIME_OF_DAY\" with time_of_day.", req.Path),
	)
}
