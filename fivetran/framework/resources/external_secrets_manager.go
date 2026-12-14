package resources

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/fivetran/go-fivetran"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core/model"
	fivetranSchema "github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func ExternalSecretsManager() resource.Resource {
	return &externalSecretsManager{}
}

type externalSecretsManager struct {
	core.ProviderResource
}

var _ resource.ResourceWithConfigure = &externalSecretsManager{}
var _ resource.ResourceWithImportState = &externalSecretsManager{}
var _ resource.ResourceWithValidateConfig = &externalSecretsManager{}

// esmAllowedFields are the config fields each type accepts.
var esmAllowedFields = map[string][]string{
	fivetranSchema.EsmTypeAws:       {"role_arn"},
	fivetranSchema.EsmTypeAzure:     {"vault_url", "tenant_id"},
	fivetranSchema.EsmTypeHashicorp: {"vault_address", "vault_auth_method", "vault_role", "vault_path", "mount", "namespace", "role_arn"},
}

// esmRequiredFields are the config fields each type needs.
var esmRequiredFields = map[string][]string{
	fivetranSchema.EsmTypeAws:       {"role_arn"},
	fivetranSchema.EsmTypeAzure:     {"vault_url"},
	fivetranSchema.EsmTypeHashicorp: {"vault_address"},
}

func (r *externalSecretsManager) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_external_secrets_manager"
}

func (r *externalSecretsManager) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = fivetranSchema.ExternalSecretsManagerResource()
}

func (r *externalSecretsManager) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *externalSecretsManager) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data model.ExternalSecretsManager
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || data.Type.IsNull() || data.Type.IsUnknown() || data.Config.IsNull() || data.Config.IsUnknown() {
		return
	}
	esmType := data.Type.ValueString()
	allowed, ok := esmAllowedFields[esmType]
	if !ok {
		return
	}
	config, diags := model.ExternalSecretsManagerConfigFromObject(ctx, data.Config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	fields := config.Fields()
	for _, name := range model.ExternalSecretsManagerConfigFields {
		if fields[name].IsNull() || fields[name].IsUnknown() || containsString(allowed, name) {
			continue
		}
		resp.Diagnostics.AddAttributeError(
			path.Root("config").AtName(name),
			"Config field not supported by this type",
			fmt.Sprintf("`%s` can't be set for type %s. Fields for %s: %s.", name, esmType, esmType, strings.Join(allowed, ", ")),
		)
	}
	for _, name := range esmRequiredFields[esmType] {
		if fields[name].IsNull() {
			resp.Diagnostics.AddAttributeError(
				path.Root("config").AtName(name),
				"Missing required config field",
				fmt.Sprintf("`%s` is required for type %s.", name, esmType),
			)
		}
	}
}

func (r *externalSecretsManager) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if r.GetClient() == nil {
		resp.Diagnostics.AddError("Unconfigured Fivetran Client", "Please report this issue to the provider developers.")
		return
	}

	var data model.ExternalSecretsManager
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	config, diags := model.ExternalSecretsManagerConfigFromObject(ctx, data.Config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	svc := r.GetClient().NewExternalSecretsManagerCreate().
		Type(data.Type.ValueString()).
		Name(data.Name.ValueString()).
		IsHybridDeployment(data.IsHybridDeployment.ValueBool()).
		Config(config.Request(nil))

	createResponse, err := svc.Do(ctx)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create External Secrets Manager Resource.",
			fmt.Sprintf("%v; code: %v; message: %v", err, createResponse.Code, createResponse.Message),
		)
		return
	}

	data.ReadBase(createResponse.Data.ExternalSecretsManagerBase)
	// Keep the configured values: the create response may leave fields out.
	config.ExternalId = types.StringNull()
	if createResponse.Data.Config.ExternalId != "" {
		config.ExternalId = types.StringValue(createResponse.Data.Config.ExternalId)
	}
	resp.Diagnostics.Append(r.fillExternalId(ctx, data.Type.ValueString(), &config)...)

	data.Config, diags = config.ToObject(ctx)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// fillExternalId sets the external ID of an AWS instance to the account ID when the API didn't return it.
func (r *externalSecretsManager) fillExternalId(ctx context.Context, esmType string, config *model.ExternalSecretsManagerConfigModel) diag.Diagnostics {
	var diags diag.Diagnostics
	if esmType != fivetranSchema.EsmTypeAws {
		if config.ExternalId.IsUnknown() {
			config.ExternalId = types.StringNull()
		}
		return diags
	}
	if !config.ExternalId.IsNull() && !config.ExternalId.IsUnknown() && config.ExternalId.ValueString() != "" {
		return diags
	}
	accountId, err := esmAccountId(ctx, r.GetClient())
	if err != nil {
		config.ExternalId = types.StringNull()
		diags.AddWarning(
			"Unable to read the Fivetran account ID",
			fmt.Sprintf("`config.external_id` is left empty. Use the Fivetran account ID as the external ID of the IAM role. Error: %v", err),
		)
		return diags
	}
	config.ExternalId = types.StringValue(accountId)
	return diags
}

func esmAccountId(ctx context.Context, client *fivetran.Client) (string, error) {
	info, err := client.AccountInfo().Do(ctx)
	if err != nil {
		return "", fmt.Errorf("%v; code: %v; message: %v", err, info.Code, info.Message)
	}
	return info.Data.AccountId, nil
}

func (r *externalSecretsManager) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if r.GetClient() == nil {
		resp.Diagnostics.AddError("Unconfigured Fivetran Client", "Please report this issue to the provider developers.")
		return
	}

	var data model.ExternalSecretsManager
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readResponse, err := r.GetClient().NewExternalSecretsManagerDetails().EsmId(data.Id.ValueString()).Do(ctx)
	if err != nil {
		if strings.HasPrefix(readResponse.Code, "NotFound") {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			"Unable to Read External Secrets Manager Resource.",
			fmt.Sprintf("%v; code: %v; message: %v", err, readResponse.Code, readResponse.Message),
		)
		return
	}

	data.ReadBase(readResponse.Data.ExternalSecretsManagerBase)

	var config model.ExternalSecretsManagerConfigModel
	var diags diag.Diagnostics
	if data.Config.IsNull() || data.Config.IsUnknown() {
		// Import: there is no prior config, take everything the API returns.
		config = model.ExternalSecretsManagerConfigFromResponse(readResponse.Data.Config)
	} else {
		config, diags = model.ExternalSecretsManagerConfigFromObject(ctx, data.Config)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		config.RefreshFromResponse(readResponse.Data.Config)
	}
	resp.Diagnostics.Append(r.fillExternalId(ctx, data.Type.ValueString(), &config)...)

	data.Config, diags = config.ToObject(ctx)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *externalSecretsManager) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if r.GetClient() == nil {
		resp.Diagnostics.AddError("Unconfigured Fivetran Client", "Please report this issue to the provider developers.")
		return
	}

	var plan, state model.ExternalSecretsManager
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	planConfig, diags := model.ExternalSecretsManagerConfigFromObject(ctx, plan.Config)
	resp.Diagnostics.Append(diags...)
	stateConfig, diags := model.ExternalSecretsManagerConfigFromObject(ctx, state.Config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Only config can change in place; type, name and is_hybrid_deployment force a new resource.
	// The API merges the config, so a field removed from the configuration is sent as null.
	var clear []string
	changed := false
	stateFields := stateConfig.Fields()
	for name, field := range planConfig.Fields() {
		prior := stateFields[name]
		if field.Equal(*prior) {
			continue
		}
		changed = true
		if field.IsNull() {
			clear = append(clear, name)
		}
	}
	sort.Strings(clear)

	planConfig.ExternalId = stateConfig.ExternalId
	if changed {
		updateResponse, err := r.GetClient().NewExternalSecretsManagerUpdate().
			EsmId(state.Id.ValueString()).
			Config(planConfig.Request(clear)).
			Do(ctx)
		if err != nil {
			resp.Diagnostics.AddError(
				"Unable to Update External Secrets Manager Resource.",
				fmt.Sprintf("%v; code: %v; message: %v", err, updateResponse.Code, updateResponse.Message),
			)
			return
		}
		plan.ReadBase(updateResponse.Data.ExternalSecretsManagerBase)
		if updateResponse.Data.Config.ExternalId != "" {
			planConfig.ExternalId = types.StringValue(updateResponse.Data.Config.ExternalId)
		}
	} else {
		plan.UpdatedAt = state.UpdatedAt
	}
	resp.Diagnostics.Append(r.fillExternalId(ctx, plan.Type.ValueString(), &planConfig)...)

	plan.Config, diags = planConfig.ToObject(ctx)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *externalSecretsManager) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if r.GetClient() == nil {
		resp.Diagnostics.AddError("Unconfigured Fivetran Client", "Please report this issue to the provider developers.")
		return
	}

	var data model.ExternalSecretsManager
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := data.Id.ValueString()
	deleteResponse, err := r.GetClient().NewExternalSecretsManagerDelete().EsmId(id).Do(ctx)
	if err == nil || strings.HasPrefix(deleteResponse.Code, "NotFound") {
		return
	}

	detail := fmt.Sprintf("%v; code: %v; message: %v", err, deleteResponse.Code, deleteResponse.Message)
	if users := esmUsers(ctx, r.GetClient(), id); users != "" {
		detail += "\n\nThe External Secrets Manager is used by:\n" + users +
			"\nRemove `external_secrets_manager_id` from these connections and destinations, or delete them, and try again."
	}
	resp.Diagnostics.AddError("Unable to Delete External Secrets Manager Resource.", detail)
}

// esmUsers lists the connections and destinations that use an External Secrets Manager,
// one per line. It returns an empty string if there are none or the list can't be read.
func esmUsers(ctx context.Context, client *fivetran.Client, id string) string {
	// The API returns all entities in one page.
	list, err := client.NewExternalSecretsManagerEntitiesList().EsmId(id).Type("all").Do(ctx)
	if err != nil {
		return ""
	}
	var lines []string
	for _, e := range list.Data.Items {
		kind := "connection"
		if strings.EqualFold(e.Type, "DESTINATION") {
			kind = "destination"
		}
		lines = append(lines, fmt.Sprintf("- %s %q (%s)", kind, e.Name, e.Id))
	}
	return strings.Join(lines, "\n")
}
