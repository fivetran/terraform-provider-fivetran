package datasources

import (
	"context"
	"fmt"

	sdk "github.com/fivetran/go-fivetran/external_secrets_managers"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core/model"
	fivetranSchema "github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core/schema"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func ExternalSecretsManager() datasource.DataSource {
	return &externalSecretsManager{}
}

var _ datasource.DataSourceWithConfigure = &externalSecretsManager{}

type externalSecretsManager struct {
	core.ProviderDatasource
}

func (d *externalSecretsManager) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "fivetran_external_secrets_manager"
}

func (d *externalSecretsManager) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = fivetranSchema.ExternalSecretsManagerDatasource()
}

func (d *externalSecretsManager) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if d.GetClient() == nil {
		resp.Diagnostics.AddError("Unconfigured Fivetran Client", "Please report this issue to the provider developers.")
		return
	}

	var data model.ExternalSecretsManagerDatasourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	detailsResponse, err := d.GetClient().NewExternalSecretsManagerDetails().EsmId(data.Id.ValueString()).Do(ctx)
	if err != nil {
		resp.Diagnostics.AddError(
			"Read error.",
			fmt.Sprintf("%v; code: %v; message: %v", err, detailsResponse.Code, detailsResponse.Message),
		)
		return
	}

	// The API may leave out the external ID of an AWS instance; it equals the account ID.
	if detailsResponse.Data.Type == fivetranSchema.EsmTypeAws && detailsResponse.Data.Config.ExternalId == "" {
		info, err := d.GetClient().AccountInfo().Do(ctx)
		if err != nil {
			resp.Diagnostics.AddWarning(
				"Unable to read the Fivetran account ID",
				fmt.Sprintf("`config.external_id` is left empty. Use the Fivetran account ID as the external ID of the IAM role. Error: %v; code: %v; message: %v", err, info.Code, info.Message),
			)
		} else {
			detailsResponse.Data.Config.ExternalId = info.Data.AccountId
		}
	}

	resp.Diagnostics.Append(data.ReadFromResponse(ctx, detailsResponse)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func ExternalSecretsManagers() datasource.DataSource {
	return &externalSecretsManagers{}
}

var _ datasource.DataSourceWithConfigure = &externalSecretsManagers{}

type externalSecretsManagers struct {
	core.ProviderDatasource
}

func (d *externalSecretsManagers) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "fivetran_external_secrets_managers"
}

func (d *externalSecretsManagers) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = fivetranSchema.ExternalSecretsManagersDatasource()
}

func (d *externalSecretsManagers) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if d.GetClient() == nil {
		resp.Diagnostics.AddError("Unconfigured Fivetran Client", "Please report this issue to the provider developers.")
		return
	}

	var data model.ExternalSecretsManagers
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	var items []sdk.ExternalSecretsManagerBase
	cursor := ""
	for {
		svc := d.GetClient().NewExternalSecretsManagersList().Limit(1000)
		if cursor != "" {
			svc.Cursor(cursor)
		}
		listResponse, err := svc.Do(ctx)
		if err != nil {
			resp.Diagnostics.AddError(
				"Read error.",
				fmt.Sprintf("%v; code: %v; message: %v", err, listResponse.Code, listResponse.Message),
			)
			return
		}
		items = append(items, listResponse.Data.Items...)
		if listResponse.Data.NextCursor == "" {
			break
		}
		cursor = listResponse.Data.NextCursor
	}

	resp.Diagnostics.Append(data.ReadFromResponse(items)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func Account() datasource.DataSource {
	return &account{}
}

var _ datasource.DataSourceWithConfigure = &account{}

type account struct {
	core.ProviderDatasource
}

func (d *account) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "fivetran_account"
}

func (d *account) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = fivetranSchema.AccountDatasource()
}

func (d *account) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if d.GetClient() == nil {
		resp.Diagnostics.AddError("Unconfigured Fivetran Client", "Please report this issue to the provider developers.")
		return
	}

	info, err := d.GetClient().AccountInfo().Do(ctx)
	if err != nil {
		resp.Diagnostics.AddError(
			"Read error.",
			fmt.Sprintf("%v; code: %v; message: %v", err, info.Code, info.Message),
		)
		return
	}

	data := model.Account{
		Id:          types.StringValue(info.Data.AccountId),
		AccountId:   types.StringValue(info.Data.AccountId),
		AccountName: types.StringValue(info.Data.AccountName),
		UserId:      types.StringValue(info.Data.UserId),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
