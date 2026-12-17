package model

import (
	"context"

	esm "github.com/fivetran/go-fivetran/external_secrets_managers"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// ExternalSecretsManagerConfigFields are the config fields a user can set, by their API names.
var ExternalSecretsManagerConfigFields = []string{
	"role_arn", "vault_url", "tenant_id", "vault_address", "vault_auth_method",
	"vault_role", "vault_path", "mount", "namespace",
}

var ExternalSecretsManagerConfigAttrTypes = map[string]attr.Type{
	"role_arn":          types.StringType,
	"external_id":       types.StringType,
	"vault_url":         types.StringType,
	"tenant_id":         types.StringType,
	"vault_address":     types.StringType,
	"vault_auth_method": types.StringType,
	"vault_role":        types.StringType,
	"vault_path":        types.StringType,
	"mount":             types.StringType,
	"namespace":         types.StringType,
}

type ExternalSecretsManagerConfigModel struct {
	RoleArn         types.String `tfsdk:"role_arn"`
	ExternalId      types.String `tfsdk:"external_id"`
	VaultUrl        types.String `tfsdk:"vault_url"`
	TenantId        types.String `tfsdk:"tenant_id"`
	VaultAddress    types.String `tfsdk:"vault_address"`
	VaultAuthMethod types.String `tfsdk:"vault_auth_method"`
	VaultRole       types.String `tfsdk:"vault_role"`
	VaultPath       types.String `tfsdk:"vault_path"`
	Mount           types.String `tfsdk:"mount"`
	Namespace       types.String `tfsdk:"namespace"`
}

// Fields returns the user-settable fields by API name. External ID is not included.
func (c *ExternalSecretsManagerConfigModel) Fields() map[string]*types.String {
	return map[string]*types.String{
		"role_arn":          &c.RoleArn,
		"vault_url":         &c.VaultUrl,
		"tenant_id":         &c.TenantId,
		"vault_address":     &c.VaultAddress,
		"vault_auth_method": &c.VaultAuthMethod,
		"vault_role":        &c.VaultRole,
		"vault_path":        &c.VaultPath,
		"mount":             &c.Mount,
		"namespace":         &c.Namespace,
	}
}

func esmResponseFields(r esm.ExternalSecretsManagerConfigResponse) map[string]string {
	return map[string]string{
		"role_arn":          r.RoleArn,
		"vault_url":         r.VaultUrl,
		"tenant_id":         r.TenantId,
		"vault_address":     r.VaultAddress,
		"vault_auth_method": r.VaultAuthMethod,
		"vault_role":        r.VaultRole,
		"vault_path":        r.VaultPath,
		"mount":             r.Mount,
		"namespace":         r.Namespace,
	}
}

func esmStringOrNull(v string) types.String {
	if v == "" {
		return types.StringNull()
	}
	return types.StringValue(v)
}

// ConfigFromResponse returns a config with every non-empty field of the response.
func ExternalSecretsManagerConfigFromResponse(r esm.ExternalSecretsManagerConfigResponse) ExternalSecretsManagerConfigModel {
	var c ExternalSecretsManagerConfigModel
	values := esmResponseFields(r)
	for name, field := range c.Fields() {
		*field = esmStringOrNull(values[name])
	}
	c.ExternalId = esmStringOrNull(r.ExternalId)
	return c
}

// RefreshFromResponse updates the fields that are already set from the response. Fields
// that are not set stay null, so a value that the API fills in by itself doesn't show
// up as a change. A set field that the API no longer returns becomes null.
func (c *ExternalSecretsManagerConfigModel) RefreshFromResponse(r esm.ExternalSecretsManagerConfigResponse) {
	values := esmResponseFields(r)
	for name, field := range c.Fields() {
		if !field.IsNull() {
			*field = esmStringOrNull(values[name])
		}
	}
	if r.ExternalId != "" {
		c.ExternalId = types.StringValue(r.ExternalId)
	}
}

// Request builds the config to send: every set field, and the fields in clear as null.
func (c *ExternalSecretsManagerConfigModel) Request(clear []string) *esm.ExternalSecretsManagerConfig {
	cfg := &esm.ExternalSecretsManagerConfig{}
	setters := map[string]func(string) *esm.ExternalSecretsManagerConfig{
		"role_arn":          cfg.RoleArn,
		"vault_url":         cfg.VaultUrl,
		"tenant_id":         cfg.TenantId,
		"vault_address":     cfg.VaultAddress,
		"vault_auth_method": cfg.VaultAuthMethod,
		"vault_role":        cfg.VaultRole,
		"vault_path":        cfg.VaultPath,
		"mount":             cfg.Mount,
		"namespace":         cfg.Namespace,
	}
	for name, field := range c.Fields() {
		if !field.IsNull() && !field.IsUnknown() {
			setters[name](field.ValueString())
		}
	}
	if len(clear) > 0 {
		cfg.Clear(clear...)
	}
	return cfg
}

func (c ExternalSecretsManagerConfigModel) ToObject(ctx context.Context) (types.Object, diag.Diagnostics) {
	return types.ObjectValueFrom(ctx, ExternalSecretsManagerConfigAttrTypes, c)
}

func ExternalSecretsManagerConfigFromObject(ctx context.Context, obj types.Object) (ExternalSecretsManagerConfigModel, diag.Diagnostics) {
	var c ExternalSecretsManagerConfigModel
	diags := obj.As(ctx, &c, basetypes.ObjectAsOptions{})
	return c, diags
}

type ExternalSecretsManager struct {
	Id                 types.String `tfsdk:"id"`
	Type               types.String `tfsdk:"type"`
	Name               types.String `tfsdk:"name"`
	IsHybridDeployment types.Bool   `tfsdk:"is_hybrid_deployment"`
	CreatedAt          types.String `tfsdk:"created_at"`
	UpdatedAt          types.String `tfsdk:"updated_at"`
	Config             types.Object `tfsdk:"config"`
}

// ReadBase fills the fields that are not config.
func (d *ExternalSecretsManager) ReadBase(b esm.ExternalSecretsManagerBase) {
	d.Id = types.StringValue(b.Id)
	d.Type = types.StringValue(b.Type)
	d.Name = types.StringValue(b.Name)
	if b.IsHybridDeployment != nil {
		d.IsHybridDeployment = types.BoolValue(*b.IsHybridDeployment)
	} else if d.IsHybridDeployment.IsNull() || d.IsHybridDeployment.IsUnknown() {
		d.IsHybridDeployment = types.BoolValue(false)
	}
	d.CreatedAt = types.StringValue(b.CreatedAt)
	d.UpdatedAt = types.StringValue(b.UpdatedAt)
}

type ExternalSecretsManagerDatasourceModel struct {
	Id                 types.String `tfsdk:"id"`
	Type               types.String `tfsdk:"type"`
	Name               types.String `tfsdk:"name"`
	IsHybridDeployment types.Bool   `tfsdk:"is_hybrid_deployment"`
	CreatedAt          types.String `tfsdk:"created_at"`
	UpdatedAt          types.String `tfsdk:"updated_at"`
	Config             types.Object `tfsdk:"config"`
}

func (d *ExternalSecretsManagerDatasourceModel) ReadFromResponse(ctx context.Context, r esm.ExternalSecretsManagerResponse) diag.Diagnostics {
	d.Id = types.StringValue(r.Data.Id)
	d.Type = types.StringValue(r.Data.Type)
	d.Name = types.StringValue(r.Data.Name)
	if r.Data.IsHybridDeployment != nil {
		d.IsHybridDeployment = types.BoolValue(*r.Data.IsHybridDeployment)
	} else {
		d.IsHybridDeployment = types.BoolNull()
	}
	d.CreatedAt = types.StringValue(r.Data.CreatedAt)
	d.UpdatedAt = types.StringValue(r.Data.UpdatedAt)
	var diags diag.Diagnostics
	d.Config, diags = ExternalSecretsManagerConfigFromResponse(r.Data.Config).ToObject(ctx)
	return diags
}

type ExternalSecretsManagers struct {
	Items types.Set `tfsdk:"items"`
}

var externalSecretsManagerItemAttrTypes = map[string]attr.Type{
	"id":                   types.StringType,
	"type":                 types.StringType,
	"name":                 types.StringType,
	"is_hybrid_deployment": types.BoolType,
	"created_at":           types.StringType,
	"updated_at":           types.StringType,
}

func (d *ExternalSecretsManagers) ReadFromResponse(items []esm.ExternalSecretsManagerBase) diag.Diagnostics {
	elementType := types.ObjectType{AttrTypes: externalSecretsManagerItemAttrTypes}
	values := []attr.Value{}
	var diags diag.Diagnostics
	for _, v := range items {
		isHybrid := types.BoolNull()
		if v.IsHybridDeployment != nil {
			isHybrid = types.BoolValue(*v.IsHybridDeployment)
		}
		obj, d := types.ObjectValue(externalSecretsManagerItemAttrTypes, map[string]attr.Value{
			"id":                   types.StringValue(v.Id),
			"type":                 types.StringValue(v.Type),
			"name":                 types.StringValue(v.Name),
			"is_hybrid_deployment": isHybrid,
			"created_at":           types.StringValue(v.CreatedAt),
			"updated_at":           types.StringValue(v.UpdatedAt),
		})
		diags.Append(d...)
		values = append(values, obj)
	}
	var d2 diag.Diagnostics
	d.Items, d2 = types.SetValue(elementType, values)
	diags.Append(d2...)
	return diags
}

type Account struct {
	Id          types.String `tfsdk:"id"`
	AccountId   types.String `tfsdk:"account_id"`
	AccountName types.String `tfsdk:"account_name"`
	UserId      types.String `tfsdk:"user_id"`
}
