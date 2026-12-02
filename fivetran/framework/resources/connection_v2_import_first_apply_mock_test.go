package resources_test

import (
	"net/http"
	"testing"

	"github.com/fivetran/go-fivetran/tests/mock"
	tfmock "github.com/fivetran/terraform-provider-fivetran/fivetran/tests/mock"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// The provider caches metadata per service across tests, so this test uses a service no other test does.
const connectionV2FirstApplyMetadataResponse = `{
	"id": "setup_tests_import_db",
	"name": "Setup Tests Import DB",
	"config": {
		"type": "object",
		"properties": {
			"schema_prefix": {"type": "string", "immutable": true},
			"host": {"type": "string"},
			"port": {"type": "integer"}
		}
	},
	"auth": {"type": "object", "properties": {}}
}`

func connectionV2FirstApplyTfConfig(port, triggers string) string {
	return `
		resource "fivetran_connection_v2" "test" {
			provider = fivetran-provider

			group_id                 = "group_id"
			service                  = "setup_tests_import_db"
			destination_schema_names = "FIVETRAN_NAMING"

			config = {
				schema_prefix = "imported"
				host          = "db.example.com"
				port          = ` + port + `
			}
			` + triggers + `
		}`
}

// Import stores run_setup_tests and trust_* as false, because the API doesn't return them. On an
// imported connection, configuring them as the only change records them without calling the API,
// so the first apply after import doesn't run setup tests. Later changes behave as before.
//
// An update also keeps the computed fields that no update changes (name, connected_by, created_at,
// service_version) known in the plan, while status fields that an update can change stay unknown.
func TestConnectionV2ImportFirstApplyMock(t *testing.T) {
	var storedConfig map[string]interface{}
	var patchHandler, setupTestsHandler, deleteHandler *mock.Handler
	var patchBodies []map[string]interface{}

	connectionResponse := func() map[string]interface{} {
		return map[string]interface{}{
			"id":                       "connection_id",
			"group_id":                 "group_id",
			"service":                  "setup_tests_import_db",
			"service_version":          3,
			"schema":                   "imported",
			"connected_by":             "user_id",
			"created_at":               "2026-01-02T03:04:05.000000Z",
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
	const triggers = `
			run_setup_tests    = true
			trust_certificates = true`
	const allTriggers = triggers + `
			trust_fingerprints = true`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tfmock.MockClient().Reset()
			patchBodies = nil
			storedConfig = map[string]interface{}{
				"schema_prefix": "imported",
				"host":          "db.example.com",
				"port":          float64(5432),
			}

			tfmock.MockClient().When(http.MethodGet, "/v1/metadata/connector-types/setup_tests_import_db").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success",
						tfmock.CreateMapFromJsonString(t, connectionV2FirstApplyMetadataResponse)), nil
				},
			)
			tfmock.MockClient().When(http.MethodGet, "/v1/connections/connection_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionResponse()), nil
				},
			)
			patchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connection_id").ThenCall(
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
			setupTestsHandler = tfmock.MockClient().When(http.MethodPost, "/v1/connections/connection_id/test").ThenCall(
				func(req *http.Request) (*http.Response, error) {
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
				// The only change after import is run_setup_tests and trust_certificates: they are
				// stored, and neither setup tests nor a PATCH are sent.
				Config: connectionV2FirstApplyTfConfig("5432", triggers) + `

					import {
						to = fivetran_connection_v2.test
						id = "connection_id"
					}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, setupTestsHandler.Interactions, 0)
						tfmock.AssertEqual(t, patchHandler.Interactions, 0)
						return nil
					},
					resource.TestCheckResourceAttr(name, "run_setup_tests", "true"),
					resource.TestCheckResourceAttr(name, "trust_certificates", "true"),
					resource.TestCheckResourceAttr(name, "trust_fingerprints", "false"),
				),
			},
			{
				// the import block is removed: nothing is left to change
				Config:   connectionV2FirstApplyTfConfig("5432", triggers),
				PlanOnly: true,
			},
			{
				// After the first update the connection is no longer treated as imported, so a
				// trigger field change runs setup tests as before.
				Config: connectionV2FirstApplyTfConfig("5432", allTriggers),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, setupTestsHandler.Interactions, 1)
						tfmock.AssertEqual(t, patchHandler.Interactions, 0)
						return nil
					},
					resource.TestCheckResourceAttr(name, "trust_fingerprints", "true"),
				),
			},
			{
				// A config change: the fields no update changes stay known in the plan.
				Config: connectionV2FirstApplyTfConfig("5433", allTriggers),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
					plancheck.ExpectKnownValue(name, tfjsonpath.New("name"), knownvalue.StringExact("imported")),
					plancheck.ExpectKnownValue(name, tfjsonpath.New("connected_by"), knownvalue.StringExact("user_id")),
					plancheck.ExpectKnownValue(name, tfjsonpath.New("created_at"), knownvalue.NotNull()),
					plancheck.ExpectKnownValue(name, tfjsonpath.New("service_version"), knownvalue.StringExact("3")),
					plancheck.ExpectUnknownValue(name, tfjsonpath.New("status")),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, patchHandler.Interactions, 1)
						tfmock.AssertKeyExistsAndHasValue(t, patchBodies[0]["config"].(map[string]interface{}), "port", float64(5433))
						return nil
					},
					resource.TestCheckResourceAttr(name, "name", "imported"),
					resource.TestCheckResourceAttr(name, "service_version", "3"),
				),
			},
		},
	})
}
