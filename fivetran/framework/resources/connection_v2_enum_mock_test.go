package resources_test

import (
	"net/http"
	"regexp"
	"testing"

	"github.com/fivetran/go-fivetran/tests/mock"
	tfmock "github.com/fivetran/terraform-provider-fivetran/fivetran/tests/mock"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The provider caches metadata per service across tests, so this test uses a service no other test does.
const connectionV2EnumMetadataResponse = `{
	"id": "enum_legacy_db",
	"name": "Enum Legacy DB",
	"config": {
		"type": "object",
		"properties": {
			"schema_prefix": {"type": "string", "immutable": true},
			"update_method": {"type": "string", "enum": ["WAL", "TELEPORT_V2"]}
		}
	},
	"auth": {"type": "object", "properties": {}}
}`

func connectionV2EnumTfConfig(updateMethod, lifecycle string) string {
	return `
		resource "fivetran_connection_v2" "test" {
			provider = fivetran-provider

			group_id                 = "group_id"
			service                  = "enum_legacy_db"
			destination_schema_names = "FIVETRAN_NAMING"

			config = {
				schema_prefix = "legacy"
				update_method = "` + updateMethod + `"
			}
			` + lifecycle + `
		}`
}

// A live connection can hold a value that metadata no longer allows, such as update_method =
// TELEPORT. Keeping it unchanged only warns, also when config is ignored with ignore_changes,
// so the plan doesn't fail. Setting a new value that isn't allowed is still an error.
func TestConnectionV2LegacyEnumValueMock(t *testing.T) {
	var storedConfig map[string]interface{}
	var patchBodies []map[string]interface{}
	var deleteHandler *mock.Handler

	connectionResponse := func() map[string]interface{} {
		return map[string]interface{}{
			"id":                       "connection_id",
			"group_id":                 "group_id",
			"service":                  "enum_legacy_db",
			"service_version":          1,
			"schema":                   "legacy",
			"paused":                   true,
			"destination_schema_names": "FIVETRAN_NAMING",
			"status": map[string]interface{}{
				"setup_state":        "connected",
				"sync_state":         "paused",
				"update_state":       "on_schedule",
				"is_historical_sync": false,
				"tasks":              []interface{}{},
				"warnings":           []interface{}{},
			},
			"setup_tests": []interface{}{},
			"config":      storedConfig,
		}
	}

	const name = "fivetran_connection_v2.test"
	const ignoreConfig = `lifecycle {
				ignore_changes = [config]
			}`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tfmock.MockClient().Reset()
			storedConfig = nil
			patchBodies = nil

			tfmock.MockClient().When(http.MethodGet, "/v1/metadata/connector-types/enum_legacy_db").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success",
						tfmock.CreateMapFromJsonString(t, connectionV2EnumMetadataResponse)), nil
				},
			)
			tfmock.MockClient().When(http.MethodGet, "/v1/connections/connection_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionResponse()), nil
				},
			)
			tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					storedConfig = tfmock.RequestBodyToJson(t, req)["config"].(map[string]interface{})
					return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", connectionResponse()), nil
				},
			)
			tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connection_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					body := tfmock.RequestBodyToJson(t, req)
					patchBodies = append(patchBodies, body)
					if config, ok := body["config"].(map[string]interface{}); ok {
						for k, v := range config {
							storedConfig[k] = v
						}
					}
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionResponse()), nil
				},
			)
			deleteHandler = tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connection_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", nil), nil
				},
			)
		},
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		CheckDestroy: func(s *terraform.State) error {
			tfmock.AssertEqual(t, deleteHandler.Interactions, 1)
			return nil
		},
		Steps: []resource.TestStep{
			{
				// a new connection must use an allowed value
				Config:      connectionV2EnumTfConfig("TELEPORT", ""),
				ExpectError: regexp.MustCompile(`Invalid Dynamic Field Value`),
			},
			{
				Config: connectionV2EnumTfConfig("WAL", ""),
				Check:  resource.TestCheckResourceAttr(name, "config.update_method", "WAL"),
			},
			{
				// The connection holds a legacy value that metadata no longer lists; refresh reads it.
				// The configuration still says WAL, so the plan after the refresh shows the drift.
				PreConfig:          func() { storedConfig["update_method"] = "TELEPORT" },
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				Check:              resource.TestCheckResourceAttr(name, "config.update_method", "TELEPORT"),
			},
			{
				// the configuration matches it: the plan warns but is empty
				Config:   connectionV2EnumTfConfig("TELEPORT", ""),
				PlanOnly: true,
			},
			{
				// changing it to another value that isn't allowed fails
				Config:      connectionV2EnumTfConfig("XMIN", ""),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Value "XMIN" is not allowed`),
			},
			{
				// with ignore_changes the plan keeps the prior value, so the configured one isn't checked
				Config:   connectionV2EnumTfConfig("XMIN", ignoreConfig),
				PlanOnly: true,
			},
			{
				// moving to an allowed value is sent as usual
				Config: connectionV2EnumTfConfig("TELEPORT_V2", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, len(patchBodies), 1)
						config := patchBodies[0]["config"].(map[string]interface{})
						tfmock.AssertKeyExistsAndHasValue(t, config, "update_method", "TELEPORT_V2")
						return nil
					},
					resource.TestCheckResourceAttr(name, "config.update_method", "TELEPORT_V2"),
				),
			},
		},
	})
}

// The provider caches metadata per service across tests, so this test uses a service no other test does.
const connectionV2NestedEnumMetadataResponse = `{
	"id": "enum_legacy_nested",
	"name": "Enum Legacy Nested",
	"config": {
		"type": "object",
		"properties": {
			"schema_prefix": {"type": "string", "immutable": true},
			"host": {"type": "string"},
			"update_method": {"type": "string", "enum": ["WAL"]},
			"replication": {
				"type": "object",
				"properties": {
					"enabled": {"type": "boolean"},
					"mode": {"type": "string", "enum": ["LOGICAL"]}
				}
			},
			"methods": {"type": "array", "items": {"type": "string", "enum": ["WAL", "XMIN_V2"]}}
		}
	},
	"auth": {"type": "object", "properties": {}}
}`

func connectionV2NestedEnumTfConfig(host, updateMethod, enabled, mode, methods string) string {
	return `
		resource "fivetran_connection_v2" "test" {
			provider = fivetran-provider

			group_id                 = "group_id"
			service                  = "enum_legacy_nested"
			destination_schema_names = "FIVETRAN_NAMING"

			config = {
				schema_prefix = "nested"
				host          = "` + host + `"
				update_method = "` + updateMethod + `"
				replication   = { enabled = ` + enabled + `, mode = "` + mode + `" }
				methods       = ` + methods + `
			}
		}`
}

// The PATCH sends a changed field whole: a changed object includes its unchanged values, and a
// changed list includes its unchanged items. A legacy value is only kept with a warning when its
// field isn't sent; resent with a changed sibling or list item, it is an error at plan time
// instead of a failure at apply.
func TestConnectionV2LegacyEnumValueResentMock(t *testing.T) {
	var storedConfig map[string]interface{}
	var patchBodies []map[string]interface{}
	var deleteHandler *mock.Handler

	connectionResponse := func() map[string]interface{} {
		return map[string]interface{}{
			"id":                       "connection_id",
			"group_id":                 "group_id",
			"service":                  "enum_legacy_nested",
			"service_version":          1,
			"schema":                   "nested",
			"paused":                   true,
			"destination_schema_names": "FIVETRAN_NAMING",
			"status": map[string]interface{}{
				"setup_state":        "connected",
				"sync_state":         "paused",
				"update_state":       "on_schedule",
				"is_historical_sync": false,
				"tasks":              []interface{}{},
				"warnings":           []interface{}{},
			},
			"setup_tests": []interface{}{},
			"config":      storedConfig,
		}
	}

	const name = "fivetran_connection_v2.test"
	legacy := func(host, enabled, methods string) string {
		return connectionV2NestedEnumTfConfig(host, "TELEPORT", enabled, "LEGACY_MODE", methods)
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tfmock.MockClient().Reset()
			storedConfig = nil
			patchBodies = nil

			tfmock.MockClient().When(http.MethodGet, "/v1/metadata/connector-types/enum_legacy_nested").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success",
						tfmock.CreateMapFromJsonString(t, connectionV2NestedEnumMetadataResponse)), nil
				},
			)
			tfmock.MockClient().When(http.MethodGet, "/v1/connections/connection_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionResponse()), nil
				},
			)
			tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					storedConfig = tfmock.RequestBodyToJson(t, req)["config"].(map[string]interface{})
					return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", connectionResponse()), nil
				},
			)
			tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connection_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					body := tfmock.RequestBodyToJson(t, req)
					patchBodies = append(patchBodies, body)
					if config, ok := body["config"].(map[string]interface{}); ok {
						for k, v := range config {
							storedConfig[k] = v
						}
					}
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionResponse()), nil
				},
			)
			deleteHandler = tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connection_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", nil), nil
				},
			)
		},
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		CheckDestroy: func(s *terraform.State) error {
			tfmock.AssertEqual(t, deleteHandler.Interactions, 1)
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: connectionV2NestedEnumTfConfig("a.example.com", "WAL", "true", "LOGICAL", `["WAL"]`),
			},
			{
				// The connection holds legacy values at every level; refresh reads them. The
				// configuration still has the allowed ones, so the plan after the refresh shows drift.
				PreConfig: func() {
					storedConfig["update_method"] = "TELEPORT"
					storedConfig["replication"] = map[string]interface{}{"enabled": true, "mode": "LEGACY_MODE"}
					storedConfig["methods"] = []interface{}{"LEGACY_METHOD"}
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
			},
			{
				// nothing is sent: the plan only warns
				Config:   legacy("a.example.com", "true", `["LEGACY_METHOD"]`),
				PlanOnly: true,
			},
			{
				// A changed sibling sends the whole replication object, with the legacy mode.
				Config:      legacy("a.example.com", "false", `["LEGACY_METHOD"]`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Value "LEGACY_MODE" is not allowed`),
			},
			{
				// An added item sends the whole list, with the legacy item.
				Config:      legacy("a.example.com", "true", `["LEGACY_METHOD", "WAL"]`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Value "LEGACY_METHOD" is not allowed`),
			},
			{
				// A change to another field sends only that field, so the legacy values only warn.
				Config: legacy("b.example.com", "true", `["LEGACY_METHOD"]`),
				Check: func(s *terraform.State) error {
					tfmock.AssertEqual(t, len(patchBodies), 1)
					config := patchBodies[0]["config"].(map[string]interface{})
					tfmock.AssertKeyExistsAndHasValue(t, config, "host", "b.example.com")
					tfmock.AssertKeyDoesNotExist(t, config, "update_method")
					tfmock.AssertKeyDoesNotExist(t, config, "replication")
					tfmock.AssertKeyDoesNotExist(t, config, "methods")
					return nil
				},
			},
		},
	})
}
