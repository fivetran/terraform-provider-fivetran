package core

import (
	"context"
	"math/big"
	"reflect"
	"testing"

	"github.com/fivetran/go-fivetran/metadata"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// makeSlot builds a metadata.Property slot with the given child properties.
func makeSlot(props map[string]*metadata.Property) *metadata.Property {
	return &metadata.Property{Properties: props}
}

// --- DynamicToMap ---

func TestDynamicToMap_Null(t *testing.T) {
	t.Parallel()
	m, diags := DynamicToMap(context.Background(), types.DynamicNull())
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
	if m != nil {
		t.Errorf("expected nil for null dynamic, got %v", m)
	}
}

func TestDynamicToMap_SimpleObject(t *testing.T) {
	t.Parallel()
	obj, _ := types.ObjectValue(
		map[string]attr.Type{"bucket": types.StringType, "enabled": types.BoolType},
		map[string]attr.Value{"bucket": types.StringValue("my-bucket"), "enabled": types.BoolValue(true)},
	)
	m, diags := DynamicToMap(context.Background(), types.DynamicValue(obj))
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
	if m["bucket"] != "my-bucket" {
		t.Errorf("bucket: got %v, want my-bucket", m["bucket"])
	}
	if m["enabled"] != true {
		t.Errorf("enabled: got %v, want true", m["enabled"])
	}
}

func TestDynamicToMap_NestedObject(t *testing.T) {
	t.Parallel()
	inner, _ := types.ObjectValue(
		map[string]attr.Type{"key": types.StringType},
		map[string]attr.Value{"key": types.StringValue("val")},
	)
	outer, _ := types.ObjectValue(
		map[string]attr.Type{"nested": types.ObjectType{AttrTypes: map[string]attr.Type{"key": types.StringType}}},
		map[string]attr.Value{"nested": inner},
	)
	m, diags := DynamicToMap(context.Background(), types.DynamicValue(outer))
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
	nested, ok := m["nested"].(map[string]interface{})
	if !ok {
		t.Fatalf("nested should be map[string]interface{}, got %T", m["nested"])
	}
	if nested["key"] != "val" {
		t.Errorf("nested.key: got %v, want val", nested["key"])
	}
}

func TestDynamicToMapPreserveUnknown_NestedValue(t *testing.T) {
	t.Parallel()
	obj, diags := types.ObjectValue(
		map[string]attr.Type{"bucket": types.StringType},
		map[string]attr.Value{"bucket": types.StringUnknown()},
	)
	if diags.HasError() {
		t.Fatalf("object diagnostics: %v", diags)
	}

	m, mapDiags := DynamicToMapPreserveUnknown(context.Background(), types.DynamicValue(obj))
	if mapDiags.HasError() {
		t.Fatalf("unexpected error: %v", mapDiags)
	}
	if !IsDynamicUnknownValue(m["bucket"]) {
		t.Fatalf("bucket should preserve unknown sentinel, got %T %[1]v", m["bucket"])
	}
}

func TestDynamicToMap_EmptyStringPreserved(t *testing.T) {
	t.Parallel()
	obj, _ := types.ObjectValue(
		map[string]attr.Type{"pattern": types.StringType},
		map[string]attr.Value{"pattern": types.StringValue("")},
	)
	m, diags := DynamicToMap(context.Background(), types.DynamicValue(obj))
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
	v, ok := m["pattern"]
	if !ok || v != "" {
		t.Errorf("empty string should be preserved, got %v (ok=%v)", v, ok)
	}
}

func TestMapToDynamic_RoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	input := map[string]interface{}{
		"bucket":  "b",
		"enabled": true,
		"count":   3,
		"nested": map[string]interface{}{
			"pattern": "",
		},
		"list": []interface{}{"a", "b"},
	}

	dyn, diags := MapToDynamic(ctx, input)
	if diags.HasError() {
		t.Fatalf("MapToDynamic diagnostics: %v", diags)
	}

	output, diags := DynamicToMap(ctx, dyn)
	if diags.HasError() {
		t.Fatalf("DynamicToMap diagnostics: %v", diags)
	}

	if output["bucket"] != "b" {
		t.Errorf("bucket: got %v, want b", output["bucket"])
	}
	if output["enabled"] != true {
		t.Errorf("enabled: got %v, want true", output["enabled"])
	}
	if output["count"] != int64(3) {
		t.Errorf("count: got %v (%T), want int64(3)", output["count"], output["count"])
	}
	nested := output["nested"].(map[string]interface{})
	if nested["pattern"] != "" {
		t.Errorf("nested.pattern: got %v, want empty string", nested["pattern"])
	}
	list := output["list"].([]interface{})
	if len(list) != 2 || list[0] != "a" || list[1] != "b" {
		t.Errorf("list: got %v, want [a b]", list)
	}
}

// --- project ---

func TestProject_NormalFieldTakesRemote(t *testing.T) {
	t.Parallel()
	t.Run("normal_field_takes_remote_value", func(t *testing.T) {
		slot := makeSlot(map[string]*metadata.Property{"bucket": {}})
		remote := map[string]interface{}{"bucket": "remote-bucket", "extra": "ignored"}
		mask := map[string]interface{}{"bucket": "local-bucket"}

		result := ProjectDynamic(remote, mask, slot)

		if result["bucket"] != "remote-bucket" {
			t.Errorf("got %v, want remote-bucket", result["bucket"])
		}
		if _, ok := result["extra"]; ok {
			t.Error("extra not in mask should not appear in result")
		}
	})
}

func TestProject_SensitiveKeepsLocal(t *testing.T) {
	t.Parallel()
	t.Run("sensitive_keeps_local_value", func(t *testing.T) {
		slot := makeSlot(map[string]*metadata.Property{"secret_key": {Format: "password"}})
		remote := map[string]interface{}{"secret_key": "****"}
		mask := map[string]interface{}{"secret_key": "my-real-secret"}

		result := ProjectDynamic(remote, mask, slot)

		if result["secret_key"] != "my-real-secret" {
			t.Errorf("sensitive: got %v, want my-real-secret (local must be preserved)", result["secret_key"])
		}
	})
}

func TestProject_ReadonlyTakesRemote(t *testing.T) {
	t.Parallel()
	t.Run("readonly_takes_remote_value", func(t *testing.T) {
		slot := makeSlot(map[string]*metadata.Property{
			"public_key": {Readonly: true},
			"bucket":     {},
		})
		remote := map[string]interface{}{"public_key": "server-key", "bucket": "b"}
		mask := map[string]interface{}{"public_key": "local-ignored", "bucket": "b"}

		result := ProjectDynamic(remote, mask, slot)

		if result["public_key"] != "server-key" {
			t.Errorf("readonly: got %v, want server-key (remote stored for reference)", result["public_key"])
		}
	})
}

func TestProject_ReadonlyAbsentFromMaskExcluded(t *testing.T) {
	t.Parallel()
	slot := makeSlot(map[string]*metadata.Property{
		"public_key": {Readonly: true},
	})
	remote := map[string]interface{}{"public_key": "server-key"}
	mask := map[string]interface{}{}

	result := ProjectDynamic(remote, mask, slot)

	if _, present := result["public_key"]; present {
		t.Errorf("readonly field absent from mask should not appear in result, got %v", result["public_key"])
	}
}

func TestProject_MissingFromAPI_PreservesMaskValue(t *testing.T) {
	t.Parallel()
	t.Run("missing_from_api_preserves_mask_value", func(t *testing.T) {
		slot := makeSlot(map[string]*metadata.Property{"bucket": {}, "gone": {}})
		remote := map[string]interface{}{"bucket": "b"}
		mask := map[string]interface{}{"bucket": "b", "gone": "old-val"}

		result := ProjectDynamic(remote, mask, slot)

		if result["gone"] != "old-val" {
			t.Errorf("field absent from API: want mask value preserved, got %v", result["gone"])
		}
	})
}

func TestProject_NestedObject(t *testing.T) {
	t.Parallel()
	slot := makeSlot(map[string]*metadata.Property{
		"opts": {Properties: map[string]*metadata.Property{"key": {}}},
	})
	remote := map[string]interface{}{"opts": map[string]interface{}{"key": "remote-val", "extra": "nope"}}
	mask := map[string]interface{}{"opts": map[string]interface{}{"key": "local-val"}}

	result := ProjectDynamic(remote, mask, slot)

	nested, ok := result["opts"].(map[string]interface{})
	if !ok {
		t.Fatalf("nested should be map, got %T", result["opts"])
	}
	if nested["key"] != "remote-val" {
		t.Errorf("nested.key: got %v, want remote-val", nested["key"])
	}
	if _, ok := nested["extra"]; ok {
		t.Error("extra not in mask should be excluded from nested result")
	}
}

func TestProject_NilSlot_Passthrough(t *testing.T) {
	t.Parallel()
	remote := map[string]interface{}{"bucket": "b", "pattern": "*.csv"}
	mask := map[string]interface{}{"bucket": "b", "pattern": "*.csv"}

	result := ProjectDynamic(remote, mask, nil)

	if result["bucket"] != "b" || result["pattern"] != "*.csv" {
		t.Errorf("nil slot: expected passthrough, got %v", result)
	}
}

// --- PrepareConfigPatchDynamic ---

func TestPatch_ChangedFieldIncluded(t *testing.T) {
	t.Parallel()
	slot := makeSlot(map[string]*metadata.Property{"bucket": {}})
	patch := PrepareConfigPatchDynamic(
		map[string]interface{}{"bucket": "new"},
		map[string]interface{}{"bucket": "old"},
		slot,
	)
	if patch["bucket"] != "new" {
		t.Errorf("changed field: got %v, want new", patch["bucket"])
	}
}

func TestPatch_UnchangedFieldOmitted(t *testing.T) {
	t.Parallel()
	slot := makeSlot(map[string]*metadata.Property{"bucket": {}})
	patch := PrepareConfigPatchDynamic(
		map[string]interface{}{"bucket": "same"},
		map[string]interface{}{"bucket": "same"},
		slot,
	)
	if _, ok := patch["bucket"]; ok {
		t.Error("unchanged field should be omitted from patch")
	}
}

func TestPatch_EmptyStringSentVerbatim(t *testing.T) {
	t.Parallel()
	t.Run("empty_string_not_coerced_to_null", func(t *testing.T) {
		slot := makeSlot(map[string]*metadata.Property{"pattern": {Nullable: true}})
		patch := PrepareConfigPatchDynamic(
			map[string]interface{}{"pattern": ""},
			map[string]interface{}{"pattern": "*.csv"},
			slot,
		)
		v, ok := patch["pattern"]
		if !ok {
			t.Fatal("empty string change should be in patch")
		}
		if v != "" {
			t.Errorf("empty string must not be coerced to nil, got %v", v)
		}
	})
}

func TestPatch_NullableFieldRemovedSendsNull(t *testing.T) {
	t.Parallel()
	t.Run("nullable_field_removed_sends_null", func(t *testing.T) {
		slot := makeSlot(map[string]*metadata.Property{"pattern": {Nullable: true}})
		patch := PrepareConfigPatchDynamic(
			map[string]interface{}{},
			map[string]interface{}{"pattern": "*.csv"},
			slot,
		)
		v, ok := patch["pattern"]
		if !ok {
			t.Fatal("nullable removal should be present in patch")
		}
		if v != nil {
			t.Errorf("nullable removal: want nil (JSON null), got %v", v)
		}
	})
}

func TestPatch_NonNullableFieldRemovedOmitted(t *testing.T) {
	t.Parallel()
	t.Run("non_nullable_field_removed_omitted", func(t *testing.T) {
		slot := makeSlot(map[string]*metadata.Property{"bucket": {Nullable: false}})
		patch := PrepareConfigPatchDynamic(
			map[string]interface{}{},
			map[string]interface{}{"bucket": "b"},
			slot,
		)
		if _, ok := patch["bucket"]; ok {
			t.Error("non-nullable removal should be omitted, not sent as null")
		}
	})
}

func TestPatch_ReadonlyFieldNeverSent(t *testing.T) {
	t.Parallel()
	t.Run("readonly_field_never_sent_in_patch", func(t *testing.T) {
		slot := makeSlot(map[string]*metadata.Property{"public_key": {Readonly: true}})
		patch := PrepareConfigPatchDynamic(
			map[string]interface{}{"public_key": "new"},
			map[string]interface{}{"public_key": "old"},
			slot,
		)
		if _, ok := patch["public_key"]; ok {
			t.Error("readonly field must never be sent in patch")
		}
	})
}

func TestPatch_ImmutableFieldNeverSent(t *testing.T) {
	t.Parallel()
	t.Run("immutable_field_never_sent_in_patch", func(t *testing.T) {
		slot := makeSlot(map[string]*metadata.Property{"account_name": {Immutable: true}})
		patch := PrepareConfigPatchDynamic(
			map[string]interface{}{"account_name": "new"},
			map[string]interface{}{"account_name": "old"},
			slot,
		)
		if _, ok := patch["account_name"]; ok {
			t.Error("immutable field must never be sent in patch")
		}
	})
}

func TestPatch_SensitiveFieldSentIfChanged(t *testing.T) {
	t.Parallel()
	slot := makeSlot(map[string]*metadata.Property{"secret_key": {Format: "password"}})
	patch := PrepareConfigPatchDynamic(
		map[string]interface{}{"secret_key": "new-secret"},
		map[string]interface{}{"secret_key": "old-secret"},
		slot,
	)
	if patch["secret_key"] != "new-secret" {
		t.Errorf("sensitive changed: got %v, want new-secret", patch["secret_key"])
	}
}

func TestPatch_NilSlot_ChangedFieldIncluded(t *testing.T) {
	t.Parallel()
	patch := PrepareConfigPatchDynamic(
		map[string]interface{}{"bucket": "new", "pattern": "same"},
		map[string]interface{}{"bucket": "old", "pattern": "same"},
		nil,
	)
	if patch["bucket"] != "new" {
		t.Errorf("nil slot changed field: got %v, want new", patch["bucket"])
	}
	if _, ok := patch["pattern"]; ok {
		t.Error("nil slot unchanged field should be omitted")
	}
}

func TestPatch_NilSlot_RemovedFieldOmitted(t *testing.T) {
	t.Parallel()
	patch := PrepareConfigPatchDynamic(
		map[string]interface{}{"bucket": "b"},
		map[string]interface{}{"bucket": "b", "pattern": "*.csv"},
		nil,
	)
	if _, ok := patch["pattern"]; ok {
		t.Error("nil slot removed field should be omitted — nullability unknown")
	}
}

// --- Set-typed field comparisons ---

func TestDynamicValuesEqualWithService_SetTypedFieldsReordered(t *testing.T) {
	t.Parallel()
	left := map[string]interface{}{
		"custom_tables": []interface{}{
			map[string]interface{}{
				"table_name":          "my_table",
				"attribution_windows": []interface{}{"VIEW_1D", "CLICK_7D", "CLICK_28D", "CLICK_1D"},
			},
		},
	}
	right := map[string]interface{}{
		"custom_tables": []interface{}{
			map[string]interface{}{
				"table_name":          "my_table",
				"attribution_windows": []interface{}{"CLICK_28D", "VIEW_1D", "CLICK_7D", "CLICK_1D"},
			},
		},
	}

	if !DynamicValuesEqualWithService(left, right, "facebook_ads") {
		t.Error("set-typed field with same elements in different order should be equal")
	}
}

func TestDynamicValuesEqualWithService_SetTypedFieldsDifferent(t *testing.T) {
	t.Parallel()
	left := map[string]interface{}{
		"attribution_windows": []interface{}{"VIEW_1D", "CLICK_7D"},
	}
	right := map[string]interface{}{
		"attribution_windows": []interface{}{"VIEW_1D", "CLICK_28D"},
	}

	if DynamicValuesEqualWithService(left, right, "facebook_ads") {
		t.Error("set-typed field with different elements should not be equal")
	}
}

func TestDynamicValuesEqualWithService_NotSetTypedField(t *testing.T) {
	t.Parallel()
	left := map[string]interface{}{
		"some_list": []interface{}{"a", "b", "c"},
	}
	right := map[string]interface{}{
		"some_list": []interface{}{"c", "b", "a"},
	}

	if DynamicValuesEqualWithService(left, right, "facebook_ads") {
		t.Error("non-set-typed field should require exact order match")
	}
}

func TestDynamicValuesEqualWithService_UnknownService(t *testing.T) {
	t.Parallel()
	left := []interface{}{"a", "b"}
	right := []interface{}{"b", "a"}

	if DynamicValuesEqualWithService(left, right, "unknown_service") {
		t.Error("unknown service should use ordered comparison")
	}
}

func TestDynamicValuesEqualWithService_NestedSetFields(t *testing.T) {
	t.Parallel()
	left := map[string]interface{}{
		"custom_tables": []interface{}{
			map[string]interface{}{
				"table_name": "table1",
				"fields":     []interface{}{"field1", "field2", "field3"},
			},
			map[string]interface{}{
				"table_name": "table2",
				"fields":     []interface{}{"fieldA", "fieldB"},
			},
		},
	}
	right := map[string]interface{}{
		"custom_tables": []interface{}{
			map[string]interface{}{
				"table_name": "table1",
				"fields":     []interface{}{"field3", "field1", "field2"},
			},
			map[string]interface{}{
				"table_name": "table2",
				"fields":     []interface{}{"fieldB", "fieldA"},
			},
		},
	}

	if !DynamicValuesEqualWithService(left, right, "facebook_ads") {
		t.Error("nested set-typed fields with reordered elements should be equal")
	}
}

func TestPatchWithService_SetTypedFieldReordered(t *testing.T) {
	t.Parallel()
	slot := makeSlot(map[string]*metadata.Property{"attribution_windows": {}})
	patch := PrepareConfigPatchDynamicWithService(
		map[string]interface{}{"attribution_windows": []interface{}{"CLICK_1D", "CLICK_7D", "CLICK_28D"}},
		map[string]interface{}{"attribution_windows": []interface{}{"CLICK_28D", "CLICK_7D", "CLICK_1D"}},
		slot,
		"facebook_ads",
	)
	if _, ok := patch["attribution_windows"]; ok {
		t.Error("set-typed field with same elements in different order should not be in patch")
	}
}

func TestPatchWithService_SetTypedFieldChanged(t *testing.T) {
	t.Parallel()
	slot := makeSlot(map[string]*metadata.Property{"attribution_windows": {}})
	patch := PrepareConfigPatchDynamicWithService(
		map[string]interface{}{"attribution_windows": []interface{}{"CLICK_1D", "CLICK_7D"}},
		map[string]interface{}{"attribution_windows": []interface{}{"CLICK_28D", "CLICK_7D"}},
		slot,
		"facebook_ads",
	)
	if _, ok := patch["attribution_windows"]; !ok {
		t.Error("set-typed field with different elements should be in patch")
	}
}

func filesSlot() *metadata.Property {
	return makeSlot(map[string]*metadata.Property{
		"files": {Type: "array", Items: &metadata.Property{Properties: map[string]*metadata.Property{
			"file_pattern": {},
			"table_name":   {},
			"secret":       {Format: "password"},
		}}},
	})
}

func TestProject_ListOfObjectsDropsUpstreamOnlyKeys(t *testing.T) {
	t.Parallel()
	remote := map[string]interface{}{"files": []interface{}{
		map[string]interface{}{"file_pattern": "a", "table_name": "table_a", "sheet_name": "Sheet1", "cell_number": "A1", "secret": "****"},
		map[string]interface{}{"file_pattern": "b", "table_name": "table_b_remote", "sheet_name": "Sheet1", "cell_number": "A1"},
	}}
	mask := map[string]interface{}{"files": []interface{}{
		map[string]interface{}{"file_pattern": "a", "table_name": "table_a", "secret": "real"},
		map[string]interface{}{"file_pattern": "b", "table_name": "table_b"},
	}}

	files := ProjectDynamic(remote, mask, filesSlot())["files"].([]interface{})

	if len(files) != 2 {
		t.Fatalf("expected 2 files, got %d", len(files))
	}
	first := files[0].(map[string]interface{})
	if _, ok := first["sheet_name"]; ok {
		t.Error("sheet_name not in mask should be dropped")
	}
	if _, ok := first["cell_number"]; ok {
		t.Error("cell_number not in mask should be dropped")
	}
	if first["secret"] != "real" {
		t.Errorf("password inside list item: got %v, want real", first["secret"])
	}
	if files[1].(map[string]interface{})["table_name"] != "table_b_remote" {
		t.Errorf("changed value inside list item should take remote, got %v", files[1])
	}
}

// After an upstream insert or removal the index pairing is unreliable, the remote list is kept as-is.
func TestProject_ListOfObjectsLengthMismatchTakesRemote(t *testing.T) {
	t.Parallel()
	rowA := map[string]interface{}{"file_pattern": "a", "table_name": "table_a", "sheet_name": "Sheet1"}
	rowB := map[string]interface{}{"file_pattern": "b", "table_name": "table_b", "sheet_name": "Sheet1"}
	inserted := map[string]interface{}{"file_pattern": "new", "table_name": "table_new", "sheet_name": "Sheet1"}
	cases := []struct {
		name   string
		remote []interface{}
		mask   []interface{}
	}{
		{"row inserted at the beginning", []interface{}{inserted, rowA, rowB}, []interface{}{
			map[string]interface{}{"file_pattern": "a", "table_name": "table_a"},
			map[string]interface{}{"file_pattern": "b", "table_name": "table_b"},
		}},
		{"row removed", []interface{}{rowB}, []interface{}{
			map[string]interface{}{"file_pattern": "a", "table_name": "table_a"},
			map[string]interface{}{"file_pattern": "b", "table_name": "table_b"},
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := ProjectDynamic(map[string]interface{}{"files": c.remote}, map[string]interface{}{"files": c.mask}, filesSlot())["files"].([]interface{})
			if !reflect.DeepEqual(files, c.remote) {
				t.Errorf("got %v, want remote as-is %v", files, c.remote)
			}
		})
	}
}

func TestProject_ListOfScalarsTakesRemote(t *testing.T) {
	t.Parallel()
	remote := map[string]interface{}{"list": []interface{}{"x", "y"}}
	mask := map[string]interface{}{"list": []interface{}{"a"}}

	list := ProjectDynamic(remote, mask, nil)["list"].([]interface{})

	if len(list) != 2 || list[0] != "x" || list[1] != "y" {
		t.Errorf("got %v, want [x y]", list)
	}
}

// --- metadata type coercion on read-back ---

func TestProject_StringFromAPICoercedToMetadataType(t *testing.T) {
	t.Parallel()
	slot := makeSlot(map[string]*metadata.Property{
		"port":        {Type: "integer"},
		"sample_rate": {Type: "number"},
		"use_ssl":     {Type: "boolean"},
		"host":        {Type: "string"},
	})
	// The API serializes these as strings even though the metadata declares scalars.
	remote := map[string]interface{}{"port": "443", "sample_rate": "0.5", "use_ssl": "true", "host": "h"}
	mask := map[string]interface{}{"port": int64(443), "sample_rate": 0.5, "use_ssl": true, "host": "h"}

	result := ProjectDynamic(remote, mask, slot)

	if result["port"] != int64(443) {
		t.Errorf("port: got %#v, want int64(443)", result["port"])
	}
	if result["sample_rate"] != 0.5 {
		t.Errorf("sample_rate: got %#v, want 0.5", result["sample_rate"])
	}
	if result["use_ssl"] != true {
		t.Errorf("use_ssl: got %#v, want true", result["use_ssl"])
	}
	if result["host"] != "h" {
		t.Errorf("host: got %#v, want h", result["host"])
	}
}

func TestProject_UnparseableStringKeepsRemoteValue(t *testing.T) {
	t.Parallel()
	slot := makeSlot(map[string]*metadata.Property{"port": {Type: "integer"}})
	remote := map[string]interface{}{"port": "not-a-number"}
	mask := map[string]interface{}{"port": int64(443)}

	result := ProjectDynamic(remote, mask, slot)

	if result["port"] != "not-a-number" {
		t.Errorf("unparseable value must be kept so drift is surfaced, got %#v", result["port"])
	}
}

func TestProject_NumberFromAPINotCoerced(t *testing.T) {
	t.Parallel()
	slot := makeSlot(map[string]*metadata.Property{"port": {Type: "integer"}})
	remote := map[string]interface{}{"port": float64(443)}
	mask := map[string]interface{}{"port": int64(443)}

	result := ProjectDynamic(remote, mask, slot)

	if result["port"] != float64(443) {
		t.Errorf("non-string remote value must pass through unchanged, got %#v", result["port"])
	}
}

func TestProject_ReadonlyStringCoercedToMetadataType(t *testing.T) {
	t.Parallel()
	slot := makeSlot(map[string]*metadata.Property{"max_connections": {Type: "integer", Readonly: true}})
	remote := map[string]interface{}{"max_connections": "10"}
	mask := map[string]interface{}{"max_connections": int64(0)}

	result := ProjectDynamic(remote, mask, slot)

	if result["max_connections"] != int64(10) {
		t.Errorf("readonly: got %#v, want int64(10)", result["max_connections"])
	}
}

func TestProject_NestedAndListScalarsCoerced(t *testing.T) {
	t.Parallel()
	slot := makeSlot(map[string]*metadata.Property{
		"opts":  {Type: "object", Properties: map[string]*metadata.Property{"retries": {Type: "integer"}}},
		"ports": {Type: "array", Items: &metadata.Property{Type: "integer"}},
	})
	remote := map[string]interface{}{
		"opts":  map[string]interface{}{"retries": "3"},
		"ports": []interface{}{"443", "80"},
	}
	mask := map[string]interface{}{
		"opts":  map[string]interface{}{"retries": int64(3)},
		"ports": []interface{}{int64(443), int64(80)},
	}

	result := ProjectDynamic(remote, mask, slot)

	nested := result["opts"].(map[string]interface{})
	if nested["retries"] != int64(3) {
		t.Errorf("opts.retries: got %#v, want int64(3)", nested["retries"])
	}
	ports := result["ports"].([]interface{})
	if len(ports) != 2 || ports[0] != int64(443) || ports[1] != int64(80) {
		t.Errorf("ports: got %#v, want [443 80]", ports)
	}
}

func TestProject_NilSlotLeavesStringsAlone(t *testing.T) {
	t.Parallel()
	remote := map[string]interface{}{"port": "443"}
	mask := map[string]interface{}{"port": "443"}

	result := ProjectDynamic(remote, mask, nil)

	if result["port"] != "443" {
		t.Errorf("without metadata the value must pass through, got %#v", result["port"])
	}
}

// --- MapToDynamicWithTemplate ---

func TestMapToDynamicWithTemplate_KeepsTemplateWhenValuesAreEqual(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// config = tomap({ api_key = "secret", port = 443 }) is a map(number-or-string) in Terraform; use
	// strings and a nested map to cover the shapes MapToDynamic would turn into objects.
	tags, _ := types.MapValue(types.StringType, map[string]attr.Value{"env": types.StringValue("prod")})
	nested, diags := types.ObjectValue(
		map[string]attr.Type{"tags": types.MapType{ElemType: types.StringType}, "port": types.NumberType},
		map[string]attr.Value{"tags": tags, "port": types.NumberValue(big.NewFloat(443))},
	)
	if diags.HasError() {
		t.Fatalf("template: %v", diags)
	}
	mapTemplate, diags := types.MapValue(types.StringType, map[string]attr.Value{"api_key": types.StringValue("secret")})
	if diags.HasError() {
		t.Fatalf("template: %v", diags)
	}

	tests := map[string]struct {
		template types.Dynamic
		values   map[string]interface{}
	}{
		"map":                   {types.DynamicValue(mapTemplate), map[string]interface{}{"api_key": "secret"}},
		"nested map and number": {types.DynamicValue(nested), map[string]interface{}{"tags": map[string]interface{}{"env": "prod"}, "port": float64(443)}},
	}
	for name, tt := range tests {
		got, diags := MapToDynamicWithTemplate(ctx, tt.values, tt.template)
		if diags.HasError() {
			t.Fatalf("%s: unexpected error: %v", name, diags)
		}
		if !got.Equal(tt.template) {
			t.Errorf("%s: got %v, want the template %v unchanged", name, got, tt.template)
		}
	}
}

func TestMapToDynamicWithTemplate_BuildsObjectWhenValuesDifferOrTemplateIsMissing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mapTemplate, _ := types.MapValue(types.StringType, map[string]attr.Value{"api_key": types.StringValue("old")})

	for name, template := range map[string]types.Dynamic{
		"different values": types.DynamicValue(mapTemplate),
		"null template":    types.DynamicNull(),
		"unknown template": types.DynamicUnknown(),
	} {
		got, diags := MapToDynamicWithTemplate(ctx, map[string]interface{}{"api_key": "secret"}, template)
		if diags.HasError() {
			t.Fatalf("%s: unexpected error: %v", name, diags)
		}
		object, ok := got.UnderlyingValue().(types.Object)
		if !ok {
			t.Fatalf("%s: expected an object, got %T", name, got.UnderlyingValue())
		}
		if object.Attributes()["api_key"] != types.StringValue("secret") {
			t.Errorf("%s: api_key = %v, want secret", name, object.Attributes()["api_key"])
		}
	}
}

func coercionSlot() *metadata.Property {
	return makeSlot(map[string]*metadata.Property{
		"port":    {Type: "integer"},
		"ratio":   {Type: "number"},
		"enabled": {Type: "boolean"},
		"host":    {Type: "string"},
		"ports":   {Type: "array", Items: &metadata.Property{Type: "integer"}},
		"tunnel": {Type: "object", Properties: map[string]*metadata.Property{
			"port": {Type: "integer"},
		}},
	})
}

func TestCoerceMapToMetadata(t *testing.T) {
	in := map[string]interface{}{
		"port":    "5432",
		"ratio":   "1.5",
		"enabled": "true",
		"host":    "123",
		"ports":   []interface{}{"22", "23"},
		"tunnel":  map[string]interface{}{"port": "22"},
		"unknown": "7",
	}
	want := map[string]interface{}{
		"port":    int64(5432),
		"ratio":   1.5,
		"enabled": true,
		"host":    "123",
		"ports":   []interface{}{int64(22), int64(23)},
		"tunnel":  map[string]interface{}{"port": int64(22)},
		"unknown": "7",
	}
	got := CoerceMapToMetadata(in, coercionSlot())
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CoerceMapToMetadata() = %#v, want %#v", got, want)
	}
	if in["port"] != "5432" {
		t.Fatalf("input modified: %#v", in)
	}
	if got := CoerceToMetadataType("not-a-port", &metadata.Property{Type: "integer"}); got != "not-a-port" {
		t.Fatalf("unparsable string = %#v, want it kept", got)
	}
	if got := CoerceToMetadataType("2", &metadata.Property{Type: "number"}); got != int64(2) {
		t.Fatalf("whole number = %#v, want int64(2) like a configured number", got)
	}
	if got := CoerceMapToMetadata(in, nil); !reflect.DeepEqual(got, in) {
		t.Fatalf("nil slot = %#v, want pass-through", got)
	}
}

// A configured string for a numeric field stays in state when the API returns the same number, so
// it doesn't show as a change; a different number is still drift.
func TestProject_ConfiguredStringMatchingRemoteNumberKeepsString(t *testing.T) {
	slot := coercionSlot()
	mask := map[string]interface{}{"port": "5432", "ports": []interface{}{"22"}, "enabled": "true"}

	got := ProjectDynamic(map[string]interface{}{"port": float64(5432), "ports": []interface{}{float64(22)}, "enabled": true}, mask, slot)
	if !reflect.DeepEqual(got, mask) {
		t.Fatalf("project() = %#v, want the configured strings %#v", got, mask)
	}

	got = ProjectDynamic(map[string]interface{}{"port": float64(5433), "ports": []interface{}{float64(22)}, "enabled": true}, mask, slot)
	if got["port"] != float64(5433) {
		t.Fatalf("project() port = %#v, want the drifted remote value", got["port"])
	}
}

func TestPrepareConfigPatchDynamic_CoercesStrings(t *testing.T) {
	slot := coercionSlot()

	// The same value as a string and a number is unchanged.
	if patch := PrepareConfigPatchDynamic(map[string]interface{}{"port": "5432"}, map[string]interface{}{"port": int64(5432)}, slot); len(patch) != 0 {
		t.Fatalf("patch = %#v, want empty", patch)
	}
	// A changed or new value is sent as the declared type.
	patch := PrepareConfigPatchDynamic(
		map[string]interface{}{"port": "5433", "enabled": "false"},
		map[string]interface{}{"port": "5432"}, slot)
	want := map[string]interface{}{"port": int64(5433), "enabled": false}
	if !reflect.DeepEqual(patch, want) {
		t.Fatalf("patch = %#v, want %#v", patch, want)
	}
}

// A whole number string for a number field keeps its exact value, like the same integer literal in
// the configuration; float64 would round it above 2^53.
func TestCoerceToMetadataType_LargeIntegerForNumberField(t *testing.T) {
	number := &metadata.Property{Type: "number"}
	if got := CoerceToMetadataType("9007199254740993", number); got != int64(9007199254740993) {
		t.Fatalf("CoerceToMetadataType() = %#v, want int64(9007199254740993)", got)
	}
	if got := CoerceToMetadataType("1.5", number); got != 1.5 {
		t.Fatalf("CoerceToMetadataType() = %#v, want 1.5", got)
	}
	// differs from the next integer, so a change is still sent
	patch := PrepareConfigPatchDynamic(
		map[string]interface{}{"n": "9007199254740993"},
		map[string]interface{}{"n": int64(9007199254740992)},
		makeSlot(map[string]*metadata.Property{"n": number}))
	if !reflect.DeepEqual(patch, map[string]interface{}{"n": int64(9007199254740993)}) {
		t.Fatalf("patch = %#v, want the exact value", patch)
	}
}

// Configured strings in a list of lists stay in state when the API returns the same numbers.
func TestProject_ConfiguredStringsInNestedListKeepStrings(t *testing.T) {
	slot := makeSlot(map[string]*metadata.Property{
		"ranges": {Type: "array", Items: &metadata.Property{Type: "array", Items: &metadata.Property{Type: "integer"}}},
	})
	mask := map[string]interface{}{"ranges": []interface{}{[]interface{}{"22", "23"}}}

	got := ProjectDynamic(map[string]interface{}{"ranges": []interface{}{[]interface{}{float64(22), float64(23)}}}, mask, slot)
	if !reflect.DeepEqual(got, mask) {
		t.Fatalf("project() = %#v, want the configured strings %#v", got, mask)
	}

	got = ProjectDynamic(map[string]interface{}{"ranges": []interface{}{[]interface{}{float64(22), float64(24)}}}, mask, slot)
	want := map[string]interface{}{"ranges": []interface{}{[]interface{}{"22", float64(24)}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("project() = %#v, want the drifted item %#v", got, want)
	}
}

// A readonly field takes the remote value, but a configured string equal to it stays in state.
func TestProject_ReadonlyConfiguredStringMatchingRemoteKeepsString(t *testing.T) {
	slot := makeSlot(map[string]*metadata.Property{"interval": {Type: "integer", Readonly: true}})
	mask := map[string]interface{}{"interval": "10"}

	if got := ProjectDynamic(map[string]interface{}{"interval": float64(10)}, mask, slot); !reflect.DeepEqual(got, mask) {
		t.Fatalf("project() = %#v, want the configured string %#v", got, mask)
	}
	if got := ProjectDynamic(map[string]interface{}{"interval": float64(11)}, mask, slot); got["interval"] != float64(11) {
		t.Fatalf("project() interval = %#v, want the remote value", got["interval"])
	}
	if got := ProjectDynamic(map[string]interface{}{"interval": "12"}, map[string]interface{}{"interval": int64(10)}, slot); got["interval"] != int64(12) {
		t.Fatalf("project() interval = %#v, want the remote string coerced to int64(12)", got["interval"])
	}
}
