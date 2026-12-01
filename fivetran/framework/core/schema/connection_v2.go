package schema

import (
	"context"

	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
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
		},
		"connected_by": resourceSchema.StringAttribute{
			Computed:    true,
			Description: "The unique identifier of the user who created the connection in your account.",
		},
		"created_at": resourceSchema.StringAttribute{
			Computed:    true,
			Description: "The timestamp of the time the connection was created in your account.",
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
		},
		"sync_frequency": resourceSchema.Int64Attribute{
			Optional:    true,
			Computed:    true,
			Description: "The connection sync frequency in minutes. Can't be set together with `schedule`, which is the recommended way to set the schedule.",
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.UseStateForUnknown(),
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
				stringplanmodifier.UseStateForUnknown(),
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
		},
		Attributes: map[string]resourceSchema.Attribute{
			"schedule_type": resourceSchema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The schedule type. Supported values: INTERVAL, DAILY, WEEKLY, MONTHLY, CRON.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"interval": resourceSchema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The interval in minutes between syncs (used when schedule_type is INTERVAL).",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"time_of_day": resourceSchema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The time of day for scheduled syncs (format: HH:MM). Fivetran starts the sync up to 60 minutes after this time and returns that actual start time; Terraform keeps the configured value in state as long as the returned time is within that hour.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					timeOfDayOffsetPlanModifier{},
				},
			},
			"days_of_week": resourceSchema.SetAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Description: "The days of the week for scheduled syncs (used when schedule_type is WEEKLY).",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.UseStateForUnknown(),
				},
			},
			"cron": resourceSchema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The cron expression for scheduled syncs (used when schedule_type is CRON).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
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
