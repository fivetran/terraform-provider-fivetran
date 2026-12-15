package model

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ExternalSecretsKeysConfigValue returns the external_secrets_keys_config of a connection or a
// destination, null when it doesn't use an External Secrets Manager.
func ExternalSecretsKeysConfigValue(keys map[string]string) types.Map {
	if len(keys) == 0 {
		return types.MapNull(types.StringType)
	}
	elements := make(map[string]attr.Value, len(keys))
	for name, key := range keys {
		elements[name] = types.StringValue(key)
	}
	return types.MapValueMust(types.StringType, elements)
}
