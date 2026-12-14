package framework

import (
	"context"
	"os"
	"sync"

	"github.com/fivetran/go-fivetran"
	httputils "github.com/fivetran/go-fivetran/http_utils"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/common"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/actions"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/datasources"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/resources"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Version is the provider version sent in the User-Agent header. Release builds set it to the
// tag version through goreleaser ldflags (see .goreleaser.yml), so it never has to be bumped by
// hand. Local builds report "dev".
var Version = "dev"

type fivetranProvider struct {
	mockClient    httputils.HttpClient
	metadataCache *sync.Map
}

type fivetranProviderModel struct {
	ApiKey                 types.String `tfsdk:"api_key"`
	ApiSecret              types.String `tfsdk:"api_secret"`
	ApiUrl                 types.String `tfsdk:"api_url"`
	SkipPlanTimeValidation types.Bool   `tfsdk:"skip_plan_time_validation"`
}

func FivetranProvider() provider.Provider {
	common.LoadConfigFieldsMap()
	common.LoadAuthFieldsMap()
	common.LoadDestinationFieldsMap()
	common.LoadExternalLoggingFieldsMap()
	return &fivetranProvider{mockClient: nil, metadataCache: &sync.Map{}}
}

// For mocked tests
func FivetranProviderMock(client httputils.HttpClient) provider.Provider {
	common.LoadConfigFieldsMap()
	common.LoadAuthFieldsMap()
	common.LoadDestinationFieldsMap()
	common.LoadExternalLoggingFieldsMap()
	return &fivetranProvider{mockClient: client, metadataCache: &sync.Map{}}
}

func (p *fivetranProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "fivetran"
}

func (p *fivetranProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"api_key":    schema.StringAttribute{Optional: true},
			"api_secret": schema.StringAttribute{Optional: true, Sensitive: true},
			"api_url":    schema.StringAttribute{Optional: true},
			"skip_plan_time_validation": schema.BoolAttribute{
				Optional:    true,
				Description: "Skip metadata-backed plan-time validation for dynamic v2 resource fields. Use only as a temporary workaround when validation metadata is not available; invalid fields will fail later at apply time.",
			},
		},
	}
}

func (p *fivetranProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	// Check environment variables
	apiKey := os.Getenv("FIVETRAN_APIKEY")
	apiSecret := os.Getenv("FIVETRAN_APISECRET")
	apiUrl := os.Getenv("FIVETRAN_API_URL")

	var data fivetranProviderModel

	// Read configuration data into model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if data.ApiKey.ValueString() != "" {
		apiKey = data.ApiKey.ValueString()
	}
	if data.ApiSecret.ValueString() != "" {
		apiSecret = data.ApiSecret.ValueString()
	}
	if data.ApiUrl.ValueString() != "" {
		apiUrl = data.ApiUrl.ValueString()
	}
	skipPlanTimeValidation := false
	if !data.SkipPlanTimeValidation.IsNull() && !data.SkipPlanTimeValidation.IsUnknown() {
		skipPlanTimeValidation = data.SkipPlanTimeValidation.ValueBool()
	}

	// Init client
	fivetranClient := fivetran.New(apiKey, apiSecret)
	if apiUrl != "" {
		fivetranClient.BaseURL(apiUrl)
	}

	// Set mocked http client for tests
	if p.mockClient != nil {
		fivetranClient.SetHttpClient(p.mockClient)
	}

	fivetranClient.CustomUserAgent("terraform-provider-fivetran/" + Version)
	resp.DataSourceData = fivetranClient
	resp.ResourceData = &core.ProviderResourceData{
		Client:                 fivetranClient,
		MetadataCache:          p.metadataCache,
		SkipPlanTimeValidation: skipPlanTimeValidation,
	}
	resp.ActionData = fivetranClient
}

func (p *fivetranProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		resources.User,
		resources.UserConnectorMembership,
		resources.UserGroupMembership,
		resources.Webhook,
		resources.Connector,
		resources.Connection,
		resources.ConnectionConfig,
		resources.ConnectorSchema,
		resources.ConnectorSchedule,
		resources.Destination,
		resources.DestinationV2,
		resources.Team,
		resources.TeamConnectorMembership,
		resources.TeamGroupMembership,
		resources.TeamUserMembership,
		resources.ExternalLogging,
		resources.AccountExternalLoggingV2,
		resources.ExternalLoggingV2,
		resources.Group,
		resources.GroupUser,
		resources.ConnectorFingerprint,
		resources.ConnectorCertificate,
		resources.DestinationFingerprint,
		resources.DestinationCertificate,
		resources.ProxyAgent,
		resources.HybridDeploymentAgent,
		resources.PrivateLink,
		resources.ExternalSecretsManager,
		resources.TransformationProject,
		resources.Transformation,
		resources.ConnectorSdkPackage,
		resources.ConnectionV2,
		resources.ConnectionV2PauseState,
	}
}

func (p *fivetranProvider) Actions(ctx context.Context) []func() action.Action {
	return []func() action.Action{
		actions.TransformationProjectRunTests,
	}
}

func (p *fivetranProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		datasources.User,
		datasources.Users,
		datasources.UserConnectionMemberships,
		datasources.UserConnectorMemberships,
		datasources.UserGroupMemberships,
		datasources.Webhook,
		datasources.Webhooks,
		datasources.GroupSshKey,
		datasources.GroupServiceAccount,
		datasources.Connection,
		datasources.Connector,
		datasources.Destination,
		datasources.Team,
		datasources.Teams,
		datasources.TeamConnectionMemberships,
		datasources.TeamConnectorMemberships,
		datasources.TeamGroupMemberships,
		datasources.TeamUserMemberships,
		datasources.ExternalLogging,
		datasources.Roles,
		datasources.Group,
		datasources.Groups,
		datasources.GroupConnections,
		datasources.GroupConnectors,
		datasources.GroupUsers,
		datasources.ConnectorsMetadata,
		datasources.ConnectionFingerprints,
		datasources.ConnectorFingerprints,
		datasources.ConnectionCertificates,
		datasources.ConnectorCertificates,
		datasources.DestinationFingerprints,
		datasources.DestinationCertificates,
		datasources.ProxyAgent,
		datasources.ProxyAgents,
		datasources.PrivateLink,
		datasources.PrivateLinks,
		datasources.ExternalSecretsManager,
		datasources.ExternalSecretsManagers,
		datasources.Account,
		datasources.HybridDeploymentAgent,
		datasources.HybridDeploymentAgents,
		datasources.Connections,
		datasources.Connectors,
		datasources.Destinations,
		datasources.ExternalLogs,
		datasources.QuickstartPackage,
		datasources.QuickstartPackages,
		datasources.TransformationProject,
		datasources.TransformationProjects,
		datasources.Transformation,
		datasources.Transformations,
	}
}
