package resources

import (
	"fmt"
	"sort"
	"strings"

	"github.com/fivetran/go-fivetran/metadata"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// A connection or a destination reads the secret fields in external_secrets_keys_config from the
// External Secrets Manager set in external_secrets_manager_id. The API:
//   - rejects a field in both external_secrets_keys_config and config or auth;
//   - leaves the mapped fields out of config in its responses;
//   - merges external_secrets_keys_config into the existing mapping on update;
//   - while external secrets stay on, accepts the fields that can be read from an External
//     Secrets Manager in config or auth only as null, which clears them;
//   - when external secrets are turned off, needs every mapped field with a value in config or auth.

var (
	externalSecretsManagerIdPath  = path.Root("external_secrets_manager_id")
	externalSecretsKeysConfigPath = path.Root("external_secrets_keys_config")
)

// externalSecretsKeys returns the entries of external_secrets_keys_config. Unknown values are
// returned as "". unknown reports that the map itself is unknown, so its fields aren't known.
func externalSecretsKeys(value types.Map) (keys map[string]string, unknown bool) {
	if value.IsUnknown() {
		return nil, true
	}
	if value.IsNull() {
		return nil, false
	}
	keys = make(map[string]string, len(value.Elements()))
	for name, element := range value.Elements() {
		key := ""
		if s, ok := element.(types.String); ok && !s.IsNull() && !s.IsUnknown() {
			key = s.ValueString()
		}
		keys[name] = key
	}
	return keys, false
}

// externalSecretsSection is a config section the mapped fields can't also be set in, e.g. config
// or config_secrets.
type externalSecretsSection struct {
	path   path.Path
	values map[string]interface{}
}

// validateExternalSecretsReference checks the parts of the External Secrets Manager reference that
// don't need metadata: external_secrets_manager_id and external_secrets_keys_config require each
// other, and a mapped field can't also be set in config, auth or their secrets attributes.
func validateExternalSecretsReference(managerId types.String, keysValue types.Map, sections []externalSecretsSection, diags *diag.Diagnostics) {
	keys, keysUnknown := externalSecretsKeys(keysValue)
	if !managerId.IsUnknown() && !keysUnknown {
		if managerId.IsNull() && len(keys) > 0 {
			diags.AddAttributeError(
				externalSecretsKeysConfigPath,
				"Missing External Secrets Manager",
				"external_secrets_keys_config requires external_secrets_manager_id: set the ID of the External Secrets Manager the fields are read from.",
			)
		}
		if !managerId.IsNull() && keysValue.IsNull() {
			diags.AddAttributeError(
				externalSecretsManagerIdPath,
				"Missing External Secrets Keys",
				"external_secrets_manager_id requires external_secrets_keys_config: map each field read from the External Secrets Manager to the key of its secret.",
			)
		}
	}

	for _, name := range sortedKeys(keys) {
		for _, section := range sections {
			if _, ok := section.values[name]; ok {
				diags.AddAttributeError(
					externalSecretsKeysConfigPath.AtMapKey(name),
					"Conflicting External Secret Field",
					fmt.Sprintf("Field %q is set in both %s and external_secrets_keys_config. Set it in only one of them: the API rejects a field read from an External Secrets Manager that also has a value.", name, section.path),
				)
			}
		}
	}
}

// externalSecretsCapableFields returns the fields of a service that can be read from an External
// Secrets Manager, or nil when metadata doesn't list them: the API returns the list to internal
// accounts only.
func externalSecretsCapableFields(slot *metadata.Property) map[string]bool {
	if slot == nil || slot.Properties == nil {
		return nil
	}
	fields := make(map[string]bool, len(slot.Properties))
	for name := range slot.Properties {
		fields[name] = true
	}
	return fields
}

// validateExternalSecretsCapableFields checks the mapped fields against the fields metadata lists
// as readable from an External Secrets Manager, and that none of those fields is set in config or
// auth while external secrets are on: the API expects them all in external_secrets_keys_config.
// It does nothing when metadata doesn't list the fields.
func validateExternalSecretsCapableFields(slot *metadata.Property, managerId types.String, keysValue types.Map, sections []externalSecretsSection, diags *diag.Diagnostics) {
	capable := externalSecretsCapableFields(slot)
	if capable == nil {
		return
	}
	keys, _ := externalSecretsKeys(keysValue)
	for _, name := range sortedKeys(keys) {
		if !capable[name] {
			diags.AddAttributeError(
				externalSecretsKeysConfigPath.AtMapKey(name),
				"Unsupported External Secret Field",
				fmt.Sprintf("Field %q can't be read from an External Secrets Manager. Fields that can: %s.", name, strings.Join(sortedKeys(capable), ", ")),
			)
		}
	}
	if managerId.IsNull() || managerId.IsUnknown() {
		return
	}
	for _, section := range sections {
		for _, name := range sortedKeys(section.values) {
			if capable[name] && section.values[name] != nil {
				diags.AddAttributeError(
					section.path.AtName(name),
					"External Secret Field Set Directly",
					fmt.Sprintf("Field %q is read from the External Secrets Manager while external_secrets_manager_id is set. Move it to external_secrets_keys_config with the key of its secret.", name),
				)
			}
		}
	}
}

// validateExternalSecretsTurnedOff checks that every field mapped in state gets a value when
// external secrets are turned off: the API needs them all in config or auth in that update.
// configured holds the planned config, auth and secrets values; unknownSections reports that one
// of them is wholly unknown, so the check is left to the API.
func validateExternalSecretsTurnedOff(planManagerId, stateManagerId types.String, stateKeysValue types.Map, configured []map[string]interface{}, unknownSections bool, sectionsName string, diags *diag.Diagnostics) {
	if unknownSections || !planManagerId.IsNull() || stateManagerId.IsNull() {
		return
	}
	stateKeys, _ := externalSecretsKeys(stateKeysValue)
	var missing []string
	for _, name := range sortedKeys(stateKeys) {
		found := false
		for _, values := range configured {
			if value, ok := values[name]; ok && value != nil {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		diags.AddAttributeError(
			externalSecretsManagerIdPath,
			"Missing Values for External Secret Fields",
			fmt.Sprintf("Removing external_secrets_manager_id turns external secrets off, and the API then needs a value for every field read from the External Secrets Manager. Set %s in %s.", quoteJoin(missing), sectionsName),
		)
	}
}

// withMappedFields returns values with a placeholder for every mapped field, so the required-fields
// check counts the fields read from the External Secrets Manager. values isn't modified.
func withMappedFields(values map[string]interface{}, keysValue types.Map) map[string]interface{} {
	keys, _ := externalSecretsKeys(keysValue)
	if len(keys) == 0 {
		return values
	}
	result := make(map[string]interface{}, len(values)+len(keys))
	for name, value := range values {
		result[name] = value
	}
	for name, key := range keys {
		if _, ok := result[name]; !ok {
			result[name] = key
		}
	}
	return result
}

// withoutMappedFields returns values without the mapped fields. values isn't modified.
func withoutMappedFields(values map[string]interface{}, keys map[string]string) map[string]interface{} {
	if values == nil || len(keys) == 0 {
		return values
	}
	result := make(map[string]interface{}, len(values))
	for name, value := range values {
		if _, mapped := keys[name]; !mapped {
			result[name] = value
		}
	}
	return result
}

// externalSecretsUpdate is the External Secrets Manager part of an update request.
type externalSecretsUpdate struct {
	// changed reports that the request must carry an External Secrets Manager change.
	changed bool
	// managerId is the ID to send, "" when it doesn't change.
	managerId string
	// turnOff sends external_secrets_manager_id as null.
	turnOff bool
	// keys are the mapped fields to send: all of them when external secrets are turned on or
	// moved to another External Secrets Manager, otherwise the added and changed ones.
	keys map[string]string
	// cleared are the fields removed from the mapping while external secrets stay on. They are
	// sent as null in config or auth, which clears them.
	cleared []string
	// stateKeys are the fields mapped before the update. When external secrets are turned off,
	// they are sent with their values in config or auth.
	stateKeys map[string]string
	// planKeys are the fields mapped after the update. They are never sent in config or auth.
	planKeys map[string]string
}

func planExternalSecretsUpdate(planManagerId types.String, planKeysValue types.Map, stateManagerId types.String, stateKeysValue types.Map) externalSecretsUpdate {
	planKeys, _ := externalSecretsKeys(planKeysValue)
	stateKeys, _ := externalSecretsKeys(stateKeysValue)
	update := externalSecretsUpdate{stateKeys: stateKeys, planKeys: planKeys}

	planOn := !planManagerId.IsNull() && !planManagerId.IsUnknown()
	stateOn := !stateManagerId.IsNull()
	switch {
	case !planOn && stateOn:
		update.changed = true
		update.turnOff = true
		return update
	case !planOn:
		return update
	}

	// The API merges external_secrets_keys_config into the existing mapping, also when the
	// External Secrets Manager changes, so a removed field is cleared either way.
	for _, name := range sortedKeys(stateKeys) {
		if _, ok := planKeys[name]; !ok {
			update.cleared = append(update.cleared, name)
		}
	}

	if !planManagerId.Equal(stateManagerId) {
		update.changed = true
		update.managerId = planManagerId.ValueString()
		update.keys = planKeys
		return update
	}

	update.keys = map[string]string{}
	for name, key := range planKeys {
		if stateKey, ok := stateKeys[name]; !ok || stateKey != key {
			update.keys[name] = key
		}
	}
	update.changed = len(update.keys) > 0 || len(update.cleared) > 0
	return update
}

// applyToPatch adjusts a config or auth patch: mapped fields are never sent, fields cleared from the
// mapping are sent as null in the section metadata lists them in (config when it lists neither),
// and when external secrets are turned off the previously mapped fields are sent with their
// configured values (values merged with the secrets attribute). The patch is returned, created
// when needed.
func (u externalSecretsUpdate) applyToPatch(patch, values map[string]interface{}, slot *metadata.Property, isDefaultSection bool, otherSlot *metadata.Property) map[string]interface{} {
	set := func(name string, value interface{}) {
		if patch == nil {
			patch = map[string]interface{}{}
		}
		patch[name] = value
	}
	for name := range u.planKeys {
		delete(patch, name)
	}
	for _, name := range u.cleared {
		inThis := core.SlotProp(slot, name) != nil
		inOther := core.SlotProp(otherSlot, name) != nil
		if inThis || (isDefaultSection && !inOther) {
			set(name, nil)
		}
	}
	if u.turnOff {
		for _, name := range sortedKeys(u.stateKeys) {
			if value, ok := values[name]; ok && value != nil {
				set(name, value)
			}
		}
	}
	return patch
}

// isWhollyUnknown reports that a dynamic attribute is unknown as a whole, so none of its fields
// are known.
func isWhollyUnknown(value types.Dynamic) bool {
	return value.IsUnknown() || value.IsUnderlyingValueUnknown()
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func quoteJoin(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = fmt.Sprintf("%q", name)
	}
	return strings.Join(quoted, ", ")
}
