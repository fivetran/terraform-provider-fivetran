package resources

import (
	"testing"

	"github.com/fivetran/go-fivetran/metadata"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
)

func TestValidateDynamicEnums(t *testing.T) {
	t.Parallel()

	enum := &metadata.Property{Type: "string", Enum: []string{"WAL", "TELEPORT_V2"}}
	slot := &metadata.Property{Properties: map[string]*metadata.Property{
		"update_method": enum,
		"replication":   {Type: "object", Properties: map[string]*metadata.Property{"mode": enum}},
		"methods":       {Type: "array", Items: enum},
		"tables": {Type: "array", Items: &metadata.Property{
			Type: "object", Properties: map[string]*metadata.Property{"mode": enum},
		}},
		"free_text": {Type: "string"},
	}}

	tests := []struct {
		name         string
		plan, state  map[string]interface{}
		wantErrors   int
		wantWarnings int
	}{
		{
			name: "allowed value", plan: map[string]interface{}{"update_method": "WAL"},
		},
		{
			name: "new value not allowed", plan: map[string]interface{}{"update_method": "TELEPORT"},
			wantErrors: 1,
		},
		{
			name:         "unchanged value not allowed",
			plan:         map[string]interface{}{"update_method": "TELEPORT"},
			state:        map[string]interface{}{"update_method": "TELEPORT"},
			wantWarnings: 1,
		},
		{
			name:       "changed to another value not allowed",
			plan:       map[string]interface{}{"update_method": "XMIN"},
			state:      map[string]interface{}{"update_method": "TELEPORT"},
			wantErrors: 1,
		},
		{
			name:  "changed from a value not allowed to an allowed one",
			plan:  map[string]interface{}{"update_method": "WAL"},
			state: map[string]interface{}{"update_method": "TELEPORT"},
		},
		{
			name:  "unknown value",
			plan:  map[string]interface{}{"update_method": core.DynamicUnknownValue{}},
			state: map[string]interface{}{"update_method": "TELEPORT"},
		},
		{
			name: "field without allowed values", plan: map[string]interface{}{"free_text": "anything"},
		},
		{
			name:         "nested object unchanged",
			plan:         map[string]interface{}{"replication": map[string]interface{}{"mode": "TELEPORT"}},
			state:        map[string]interface{}{"replication": map[string]interface{}{"mode": "TELEPORT"}},
			wantWarnings: 1,
		},
		{
			name:       "nested object new",
			plan:       map[string]interface{}{"replication": map[string]interface{}{"mode": "TELEPORT"}},
			state:      map[string]interface{}{"replication": map[string]interface{}{}},
			wantErrors: 1,
		},
		{
			name:         "reordered list keeps an unchanged value",
			plan:         map[string]interface{}{"methods": []interface{}{"WAL", "TELEPORT"}},
			state:        map[string]interface{}{"methods": []interface{}{"TELEPORT", "WAL"}},
			wantWarnings: 1,
		},
		{
			name:       "list item added",
			plan:       map[string]interface{}{"methods": []interface{}{"TELEPORT", "XMIN"}},
			state:      map[string]interface{}{"methods": []interface{}{"TELEPORT"}},
			wantErrors: 1, wantWarnings: 1,
		},
		{
			name:         "object in list compared by index",
			plan:         map[string]interface{}{"tables": []interface{}{map[string]interface{}{"mode": "TELEPORT"}, map[string]interface{}{"mode": "XMIN"}}},
			state:        map[string]interface{}{"tables": []interface{}{map[string]interface{}{"mode": "TELEPORT"}}},
			wantErrors:   1,
			wantWarnings: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var diags diag.Diagnostics
			validateDynamicEnums(tt.plan, tt.state, slot, path.Root("config"), &diags)
			assertErrorCount(t, diags, tt.wantErrors)
			assertWarningCount(t, diags, tt.wantWarnings)
		})
	}
}

// ValidateConfig runs even when the configuration ignores config with ignore_changes, so it
// doesn't check allowed values in config and auth. It still checks them in the write-only
// secrets attributes, which have no prior value to compare with.
func TestValidateDynamicObjectWithoutEnums(t *testing.T) {
	t.Parallel()

	slot := &metadata.Property{Properties: map[string]*metadata.Property{
		"update_method": {Type: "string", Enum: []string{"WAL"}},
		"nested": {Type: "object", Properties: map[string]*metadata.Property{
			"mode": {Type: "string", Enum: []string{"WAL"}},
		}},
		"port": {Type: "integer"},
	}}
	values := map[string]interface{}{
		"update_method": "TELEPORT",
		"nested":        map[string]interface{}{"mode": "TELEPORT"},
	}

	var withoutEnums diag.Diagnostics
	validateDynamicObjectWithoutEnums(values, slot, path.Root("config"), &withoutEnums)
	assertErrorCount(t, withoutEnums, 0)

	var withEnums diag.Diagnostics
	validateDynamicObject(values, slot, configSecretsPath, &withEnums)
	assertErrorCount(t, withEnums, 2)

	// Types are still checked.
	var typeDiags diag.Diagnostics
	validateDynamicObjectWithoutEnums(map[string]interface{}{"port": true}, slot, path.Root("config"), &typeDiags)
	assertErrorCount(t, typeDiags, 1)
}
