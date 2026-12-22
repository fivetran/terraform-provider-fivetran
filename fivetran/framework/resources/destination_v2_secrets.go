package resources

import (
	"context"
	"fmt"

	"github.com/fivetran/go-fivetran/metadata"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// destinationV2ConfigSecretsValue reads config_secrets from the raw config. Write-only
// values are only available there: Terraform always sends them as null in plan and state.
func destinationV2ConfigSecretsValue(ctx context.Context, config tfsdk.Config) (types.Dynamic, diag.Diagnostics) {
	secrets := types.DynamicNull()
	if config.Raw.IsNull() {
		return secrets, nil
	}
	diags := config.GetAttribute(ctx, path.Root("config_secrets"), &secrets)
	return secrets, diags
}

// mergeConfigSecrets returns a copy of config with the secret fields added, for the create request.
func mergeConfigSecrets(config, secrets map[string]interface{}) map[string]interface{} {
	merged := make(map[string]interface{}, len(config)+len(secrets))
	for k, v := range config {
		merged[k] = v
	}
	for k, v := range secrets {
		merged[k] = v
	}
	return merged
}

// validateConfigSecrets checks that config_secrets holds only secret fields (format "password" in
// metadata). Fields unknown to metadata are reported by validateDynamicObject, and fields also set
// in config by validateConnectionV2SecretsOverlap.
func validateConfigSecrets(secrets map[string]interface{}, slot *metadata.Property, diags *diag.Diagnostics) {
	for name := range secrets {
		if prop := core.SlotProp(slot, name); prop != nil && prop.Format != "password" {
			diags.AddAttributeError(
				path.Root("config_secrets").AtName(name),
				"Non-Secret Field in config_secrets",
				fmt.Sprintf("Field %q is not a secret field. Set it in config instead.", name),
			)
		}
	}
}
