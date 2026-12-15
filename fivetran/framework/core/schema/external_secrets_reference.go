package schema

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// externalSecretsReferenceAttributes returns the attributes that make a connection or a
// destination read secret fields from an External Secrets Manager. sections names where the
// fields come from, for example "`config` or `auth`".
func externalSecretsReferenceAttributes(entity, sections string) map[string]resourceSchema.Attribute {
	return map[string]resourceSchema.Attribute{
		"external_secrets_manager_id": resourceSchema.StringAttribute{
			Optional: true,
			Description: fmt.Sprintf("The ID of the External Secrets Manager (`fivetran_external_secrets_manager`) the %[1]s reads the fields in `external_secrets_keys_config` from. Requires `external_secrets_keys_config`. "+
				"Setting it turns external secrets on, changing it moves the %[1]s to another External Secrets Manager, and removing it turns external secrets off: every field in the previous `external_secrets_keys_config` must then be set in %[2]s.", entity, sections),
			Validators: []validator.String{
				stringvalidator.LengthAtLeast(1),
			},
		},
		"external_secrets_keys_config": resourceSchema.MapAttribute{
			Optional:    true,
			ElementType: types.StringType,
			Description: fmt.Sprintf("Maps %[1]s field names to the keys of the secrets in the External Secrets Manager that hold their values; for AWS Secrets Manager, the key is the secret name or ARN. Requires `external_secrets_manager_id`. "+
				"A field can't be set both here and in %[1]s. While external secrets are on, the fields that can be read from an External Secrets Manager can only be set here; a field removed from this map is cleared. The API doesn't return these fields in `config`.", sections),
			Validators: []validator.Map{
				mapvalidator.SizeAtLeast(1),
				mapvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
			},
		},
	}
}
