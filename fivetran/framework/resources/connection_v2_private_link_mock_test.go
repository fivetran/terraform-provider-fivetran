package resources_test

import (
	"net/http"
	"testing"

	"github.com/fivetran/go-fivetran/tests/mock"
	tfmock "github.com/fivetran/terraform-provider-fivetran/fivetran/tests/mock"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const sqlServerHvaPrivateLinkMetadataResponse = `{
	"id": "sql_server_hva",
	"name": "SQL Server HVA",
	"config": {
		"type": "object",
		"properties": {
			"host": {"type": "string"},
			"agent_host": {"type": "string"},
			"port": {"type": "integer"},
			"user": {"type": "string"},
			"password": {"type": "string", "format": "password", "nullable": true}
		}
	}
}`

// privateLinkDnsName is the private link DNS name the API writes into the patched config field.
const privateLinkDnsName = "vpce-123.privatelink.example.com"

// TestResourceConnectionV2SqlServerHvaHostWithPrivateLinkMock ensures that `config.host` and
// `private_link_id` are sent together for sql_server_hva. For this service Fivetran derives
// `agent_host` from the private link, while `host` is the database address, so the configured
// `host` is kept in state and the agent_host the API sets is not tracked.
func TestResourceConnectionV2SqlServerHvaHostWithPrivateLinkMock(t *testing.T) {
	var postHandler *mock.Handler
	var storedConfig map[string]interface{}

	connectionResponse := func() map[string]interface{} {
		config := make(map[string]interface{}, len(storedConfig))
		for k, v := range storedConfig {
			config[k] = v
		}
		if _, ok := config["password"]; ok {
			config["password"] = "******"
		}
		return map[string]interface{}{
			"id":                       "connection_id",
			"group_id":                 "group_id",
			"service":                  "sql_server_hva",
			"service_version":          1,
			"schema":                   "sql_server_hva",
			"paused":                   true,
			"destination_schema_names": "FIVETRAN_NAMING",
			"networking_method":        "PrivateLink",
			"private_link_id":          "private_link_id_1",
			"status": map[string]interface{}{
				"setup_state":        "connected",
				"sync_state":         "paused",
				"update_state":       "on_schedule",
				"is_historical_sync": false,
				"tasks":              []interface{}{},
				"warnings":           []interface{}{},
			},
			"setup_tests": []interface{}{},
			"config":      config,
		}
	}

	step1 := resource.TestStep{
		Config: `
		resource "fivetran_connection_v2" "test" {
			provider = fivetran-provider

			group_id                 = "group_id"
			service                  = "sql_server_hva"
			destination_schema_names = "FIVETRAN_NAMING"

			private_link_id = "private_link_id_1"

			config = {
				host     = "db.example.com"
				port     = 1433
				user     = "user"
				password = "password"
			}
		}
		`,

		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, postHandler.Interactions, 1)
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connection_v2.test", "private_link_id", "private_link_id_1"),
			resource.TestCheckResourceAttr("fivetran_connection_v2.test", "config.host", "db.example.com"),
			resource.TestCheckNoResourceAttr("fivetran_connection_v2.test", "config.agent_host"),
		),
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck: func() {
				tfmock.MockClient().Reset()
				storedConfig = nil

				tfmock.MockClient().When(http.MethodGet, "/v1/metadata/connector-types/sql_server_hva").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success",
							tfmock.CreateMapFromJsonString(t, sqlServerHvaPrivateLinkMetadataResponse)), nil
					},
				)

				tfmock.MockClient().When(http.MethodGet, "/v1/connections/connection_id").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionResponse()), nil
					},
				)

				postHandler = tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						body := tfmock.RequestBodyToJson(t, req)

						tfmock.AssertKeyExistsAndHasValue(t, body, "service", "sql_server_hva")
						tfmock.AssertKeyExistsAndHasValue(t, body, "private_link_id", "private_link_id_1")
						storedConfig = map[string]interface{}{}
						if config, ok := tfmock.AssertKeyExists(t, body, "config").(map[string]interface{}); ok {
							tfmock.AssertKeyExistsAndHasValue(t, config, "host", "db.example.com")
							tfmock.AssertKeyDoesNotExist(t, config, "agent_host")
							for k, v := range config {
								storedConfig[k] = v
							}
						}

						// Like the API, patch agent_host (not host) from the private link
						storedConfig["agent_host"] = privateLinkDnsName
						return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", connectionResponse()), nil
					},
				)

				tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connection_id").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						storedConfig = nil
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", nil), nil
					},
				)
			},
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				tfmock.AssertEmpty(t, storedConfig)
				return nil
			},
			Steps: []resource.TestStep{
				step1,
			},
		},
	)
}
