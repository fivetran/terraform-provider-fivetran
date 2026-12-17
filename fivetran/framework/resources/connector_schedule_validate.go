package resources

import (
	"context"

	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core/model"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
)

var _ resource.ResourceWithValidateConfig = &connectorSchedule{}

func (r *connectorSchedule) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	validateConnectorScheduleContinuousSync(ctx, req.Config, nil, nil, &resp.Diagnostics)
}

func validateConnectorScheduleContinuousSync(
	ctx context.Context,
	config tfsdk.Config,
	plan *model.ConnectorSchedule,
	state *model.ConnectorSchedule,
	diags *diag.Diagnostics,
) {
	var configured model.ConnectorSchedule
	diags.Append(config.Get(ctx, &configured)...)
	if diags.HasError() {
		return
	}

	frequencyIsZero := !configured.SyncFrequency.IsNull() && !configured.SyncFrequency.IsUnknown() &&
		configured.SyncFrequency.ValueString() == "0"
	if configured.SyncFrequency.IsUnknown() && plan != nil && !plan.SyncFrequency.IsNull() &&
		!plan.SyncFrequency.IsUnknown() && plan.SyncFrequency.ValueString() == "0" {
		frequencyIsZero = true
	}
	if !frequencyIsZero {
		return
	}

	scheduleType := configured.ScheduleType
	if (scheduleType.IsNull() || scheduleType.IsUnknown()) && plan != nil {
		scheduleType = plan.ScheduleType
	}
	if (scheduleType.IsNull() || scheduleType.IsUnknown()) && configured.ScheduleType.IsNull() && state != nil {
		// This computed attribute has no UseStateForUnknown plan modifier, so an omitted type
		// can remain unknown even though the stored connection is manually scheduled.
		scheduleType = state.ScheduleType
	}
	if !scheduleType.IsNull() && !scheduleType.IsUnknown() && scheduleType.ValueString() == "manual" {
		addManualContinuousSyncDiagnostic(diags)
		return
	}

	hasSchedule := !configured.Schedule.IsNull() && !configured.Schedule.IsUnknown()
	if configured.Schedule.IsUnknown() && plan != nil && !plan.Schedule.IsNull() && !plan.Schedule.IsUnknown() {
		hasSchedule = true
	}
	hasDailySyncTime := !configured.DailySyncTime.IsNull() && !configured.DailySyncTime.IsUnknown() &&
		configured.DailySyncTime.ValueString() != ""
	if configured.DailySyncTime.IsUnknown() && plan != nil && !plan.DailySyncTime.IsNull() &&
		!plan.DailySyncTime.IsUnknown() && plan.DailySyncTime.ValueString() != "" {
		hasDailySyncTime = true
	}
	if !hasSchedule && !hasDailySyncTime {
		return
	}

	diags.AddAttributeError(
		path.Root("sync_frequency"),
		"Invalid Continuous Sync Schedule",
		`sync_frequency = "0" cannot be combined with schedule or daily_sync_time. Remove the other scheduling field to request continuous sync.`,
	)
}

func addManualContinuousSyncDiagnostic(diags *diag.Diagnostics) {
	diags.AddAttributeError(
		path.Root("sync_frequency"),
		"Continuous Sync Requires Automatic Scheduling",
		`sync_frequency = "0" requires schedule_type = "auto". Manual schedules have no sync frequency; omit sync_frequency to keep a manual schedule.`,
	)
}
