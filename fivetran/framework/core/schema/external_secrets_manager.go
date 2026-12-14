package schema

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

const (
	EsmTypeAws       = "AWS_SECRET_MANAGER"
	EsmTypeAzure     = "AZURE_KEY_VAULT"
	EsmTypeHashicorp = "HASHICORP_VAULT"
)

const esmPreviewNote = "External Secrets Managers are in Private Preview. They are available on the Business Critical plan, " +
	"and the API accepts only user and service account API keys, not system keys."

// esmConfigFields describes the config fields that a user can set, in the order they are documented.
var esmConfigFields = []struct {
	name        string
	description string
}{
	{"role_arn", "AWS_SECRET_MANAGER: the ARN of the IAM role that Fivetran assumes to read secrets. HASHICORP_VAULT: the IAM role for the AWS_IAM auth method; required for SaaS deployments with AWS_IAM."},
	{"vault_url", "AZURE_KEY_VAULT: the URL of the key vault, for example `https://my-vault.vault.azure.net/`."},
	{"tenant_id", "AZURE_KEY_VAULT: the Microsoft Entra tenant ID. Required for SaaS deployments."},
	{"vault_address", "HASHICORP_VAULT: the address of the Vault server."},
	{"vault_auth_method", "HASHICORP_VAULT: the auth method, `AWS_IAM` or `KUBERNETES_JWT_OIDC`."},
	{"vault_role", "HASHICORP_VAULT: the Vault role that Fivetran logs in with."},
	{"vault_path", "HASHICORP_VAULT: the path of the auth method in Vault."},
	{"mount", "HASHICORP_VAULT: the mount path of the KV secrets engine."},
	{"namespace", "HASHICORP_VAULT: the Vault Enterprise namespace."},
}

const esmExternalIdDescription = "AWS_SECRET_MANAGER: the external ID to put in the trust policy of the IAM role. It equals the Fivetran account ID."

func esmConfigResourceAttributes() map[string]resourceSchema.Attribute {
	attrs := map[string]resourceSchema.Attribute{}
	for _, f := range esmConfigFields {
		// Empty strings are rejected: to remove a field, leave it out of the configuration.
		attr := resourceSchema.StringAttribute{
			Optional:            true,
			MarkdownDescription: f.description,
			Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
		}
		if f.name == "vault_auth_method" {
			attr.Validators = []validator.String{stringvalidator.OneOf("AWS_IAM", "KUBERNETES_JWT_OIDC")}
		}
		attrs[f.name] = attr
	}
	attrs["external_id"] = resourceSchema.StringAttribute{
		Computed:            true,
		PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		MarkdownDescription: esmExternalIdDescription,
	}
	return attrs
}

func esmConfigDatasourceAttributes() map[string]datasourceSchema.Attribute {
	attrs := map[string]datasourceSchema.Attribute{}
	for _, f := range esmConfigFields {
		attrs[f.name] = datasourceSchema.StringAttribute{
			Computed:            true,
			MarkdownDescription: f.description,
		}
	}
	attrs["external_id"] = datasourceSchema.StringAttribute{
		Computed:            true,
		MarkdownDescription: esmExternalIdDescription,
	}
	return attrs
}

func ExternalSecretsManagerResource() resourceSchema.Schema {
	return resourceSchema.Schema{
		MarkdownDescription: "Manages an External Secrets Manager: a connection to AWS Secrets Manager, Azure Key Vault or HashiCorp Vault " +
			"that connections and destinations can read credentials from. " + esmPreviewNote,
		Attributes: map[string]resourceSchema.Attribute{
			"id": resourceSchema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Description:   "The unique identifier of the External Secrets Manager.",
			},
			"type": resourceSchema.StringAttribute{
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:          []validator.String{stringvalidator.OneOf(EsmTypeAws, EsmTypeAzure, EsmTypeHashicorp)},
				MarkdownDescription: "The secrets manager type: `AWS_SECRET_MANAGER`, `AZURE_KEY_VAULT` or `HASHICORP_VAULT`. Changing it forces a new resource.",
			},
			"name": resourceSchema.StringAttribute{
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				MarkdownDescription: "The name of the External Secrets Manager. It can't be changed through the API, so changing it forces a new resource.",
			},
			"is_hybrid_deployment": resourceSchema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
				MarkdownDescription: "Whether the External Secrets Manager is used by Hybrid Deployment connections and destinations. Defaults to `false`. Changing it forces a new resource.",
			},
			"created_at": resourceSchema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Description:   "The time the External Secrets Manager was created.",
			},
			"updated_at": resourceSchema.StringAttribute{
				Computed:    true,
				Description: "The time the External Secrets Manager was last updated.",
			},
			"config": resourceSchema.SingleNestedAttribute{
				Required: true,
				MarkdownDescription: "The provider-specific configuration. Set only the fields of the chosen `type`. " +
					"Removing a field from the configuration removes it from the External Secrets Manager.",
				Attributes: esmConfigResourceAttributes(),
			},
		},
	}
}

func esmDatasourceAttributes(withConfig bool) map[string]datasourceSchema.Attribute {
	attrs := map[string]datasourceSchema.Attribute{
		"id": datasourceSchema.StringAttribute{
			Computed:    true,
			Description: "The unique identifier of the External Secrets Manager.",
		},
		"type": datasourceSchema.StringAttribute{
			Computed:    true,
			Description: "The secrets manager type: AWS_SECRET_MANAGER, AZURE_KEY_VAULT or HASHICORP_VAULT.",
		},
		"name": datasourceSchema.StringAttribute{
			Computed:    true,
			Description: "The name of the External Secrets Manager.",
		},
		"is_hybrid_deployment": datasourceSchema.BoolAttribute{
			Computed:    true,
			Description: "Whether the External Secrets Manager is used by Hybrid Deployment connections and destinations.",
		},
		"created_at": datasourceSchema.StringAttribute{
			Computed:    true,
			Description: "The time the External Secrets Manager was created.",
		},
		"updated_at": datasourceSchema.StringAttribute{
			Computed:    true,
			Description: "The time the External Secrets Manager was last updated.",
		},
	}
	if withConfig {
		attrs["id"] = datasourceSchema.StringAttribute{
			Required:    true,
			Description: "The unique identifier of the External Secrets Manager.",
		}
		attrs["config"] = datasourceSchema.SingleNestedAttribute{
			Computed:    true,
			Description: "The provider-specific configuration.",
			Attributes:  esmConfigDatasourceAttributes(),
		}
	}
	return attrs
}

func ExternalSecretsManagerDatasource() datasourceSchema.Schema {
	return datasourceSchema.Schema{
		MarkdownDescription: "Returns an External Secrets Manager. " + esmPreviewNote,
		Attributes:          esmDatasourceAttributes(true),
	}
}

func ExternalSecretsManagersDatasource() datasourceSchema.Schema {
	return datasourceSchema.Schema{
		MarkdownDescription: "Returns all External Secrets Managers of the account. The list doesn't include config. " + esmPreviewNote,
		Blocks: map[string]datasourceSchema.Block{
			"items": datasourceSchema.SetNestedBlock{
				NestedObject: datasourceSchema.NestedBlockObject{
					Attributes: esmDatasourceAttributes(false),
				},
			},
		},
	}
}

func AccountDatasource() datasourceSchema.Schema {
	return datasourceSchema.Schema{
		MarkdownDescription: "Returns the Fivetran account that the provider's API key belongs to.",
		Attributes: map[string]datasourceSchema.Attribute{
			"id": datasourceSchema.StringAttribute{
				Computed:    true,
				Description: "The Fivetran account ID. Same as `account_id`.",
			},
			"account_id": datasourceSchema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The Fivetran account ID. Use it as the external ID in the trust policy of the IAM role of an `AWS_SECRET_MANAGER` External Secrets Manager.",
			},
			"account_name": datasourceSchema.StringAttribute{
				Computed:    true,
				Description: "The Fivetran account name.",
			},
			"user_id": datasourceSchema.StringAttribute{
				Computed:    true,
				Description: "The ID of the user that the API key belongs to. Empty for system keys.",
			},
		},
	}
}
