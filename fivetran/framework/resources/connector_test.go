package resources_test

import (
	"fmt"
	"net/http"
	"regexp"
	"testing"

	"github.com/fivetran/go-fivetran/tests/mock"
	tfmock "github.com/fivetran/terraform-provider-fivetran/fivetran/tests/mock"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var (
	connectorEmptyMockGetHandler  *mock.Handler
	connectorEmptyMockPostHandler *mock.Handler
	connectorEmptyMockDelete      *mock.Handler

	connectorListsMockGetHandler  *mock.Handler
	connectorListsMockPostHandler *mock.Handler
	connectorListsMockDelete      *mock.Handler

	connectorMockUpdateGetHandler   *mock.Handler
	connectorMockUpdatePostHandler  *mock.Handler
	connectorMockUpdatePatchHandler *mock.Handler
	connectorMockUpdateDelete       *mock.Handler

	connectorMockUpdateHdPostHandler  *mock.Handler
	connectorMockUpdateHdGetHandler   *mock.Handler
	connectorMockUpdateHdPatchHandler *mock.Handler

	connectorMockData map[string]interface{}
	postRequestJson   map[string]interface{}
	patchRequestJson  map[string]interface{}
)

const (
	connectorWithoutConfig = `
	{
		"id": "connector_id",
        "group_id": "group_id",
        "service": "postgres",
        "service_version": 1,
        "schema": "postgres",
        "paused": true,
        "pause_after_trial": true,
        "connected_by": "user_id",
        "created_at": "2022-01-01T11:22:33.012345Z",
        "succeeded_at": null,
        "failed_at": null,
        "sync_frequency": 5,
		"schedule_type": "auto",
		"networking_method": "Directly",
		"hybrid_deployment_agent_id": "hybrid_deployment_agent_id",
		"data_delay_sensitivity": "NORMAL",
		"data_delay_threshold": 0,
        "status": {
            "setup_state": "incomplete",
            "sync_state": "paused",
            "update_state": "on_schedule",
            "is_historical_sync": true,
            "tasks": [],
            "warnings": []
        },
        "config": {
			"port": 123
		}
	}
	`

	coilConnectorCreateResponse1 = `
	{
		"id": "connector_id",
        "group_id": "group_id",
		"service": "microsoft_entra_id",
		"service_version": 0,
		"schema": "microsoft_entra_id",
		"connected_by": "user_id",
		"created_at": "2025-11-19T11:14:34.391353Z",
		"succeeded_at": null,
		"failed_at": null,
		"paused": true,
		"pause_after_trial": false,
		"sync_frequency": 360,
		"data_delay_threshold": 0,
		"data_delay_sensitivity": "NORMAL",
		"private_link_id": null,
		"networking_method": "Directly",
		"proxy_agent_id": null,
		"schedule_type": "auto",
		"status": {
			"setup_state": "connected",
			"schema_status": "ready",
			"sync_state": "paused",
			"update_state": "on_schedule",
			"is_historical_sync": true,
			"tasks": [],
			"warnings": []
		},
		"setup_tests": [
			{ "title": "Connecting to API", "status": "PASSED", "message": "" }
		],
		"config": {
			"tenant": "tenant1",
			"client_id": "client_id1",
			"client_secret": "******"
		}
	}
		`

	coilConnectorPatchResponse1 = `
	{
		"id": "connector_id",
        "group_id": "group_id",
		"service": "microsoft_entra_id",
		"service_version": 0,
		"schema": "microsoft_entra_id",
		"connected_by": "user_id",
		"created_at": "2025-11-19T11:14:34.391353Z",
		"failed_at": "2025-11-19T11:14:34.391353Z",
		"succeeded_at": "2025-11-19T11:14:34.391353Z",
		"paused": false,
		"pause_after_trial": false,
		"sync_frequency": 30,
		"data_delay_threshold": 0,
		"data_delay_sensitivity": "NORMAL",
		"private_link_id": null,
		"networking_method": "Directly",
		"proxy_agent_id": null,
		"schedule_type": "auto",
		"status": {
			"setup_state": "connected",
			"schema_status": "ready",
			"sync_state": "scheduled",
			"update_state": "on_schedule",
			"is_historical_sync": true,
			"tasks": [],
			"warnings": []
		},
		"config": {
			"tenant": "tenant1",
			"client_id": "client_id1",
			"client_secret": "******"
		}
	}
		`

	coilConnectorPatchResponse2 = `
	{
		"id": "connector_id",
        "group_id": "group_id",
		"service": "microsoft_entra_id",
		"service_version": 0,
		"schema": "microsoft_entra_id",
		"connected_by": "user_id",
		"created_at": "2025-11-19T11:14:34.391353Z",
		"failed_at": "2025-11-19T11:14:34.391353Z",
		"succeeded_at": "2025-11-19T11:14:34.391353Z",
		"paused": false,
		"pause_after_trial": false,
		"sync_frequency": 30,
		"data_delay_threshold": 0,
		"data_delay_sensitivity": "NORMAL",
		"private_link_id": null,
		"networking_method": "Directly",
		"proxy_agent_id": null,
		"schedule_type": "auto",
		"status": {
			"setup_state": "connected",
			"schema_status": "ready",
			"sync_state": "scheduled",
			"update_state": "on_schedule",
			"is_historical_sync": true,
			"tasks": [],
			"warnings": []
		},
		"config": {
			"tenant": "tenant1",
			"client_id": "client_id2"
		}
	}
		`

	connectorUpdateResponse1 = `
	{
		"id": "connector_id",
        "group_id": "group_id",
        "service": "postgres",
        "service_version": 1,
        "schema": "postgres",
        "paused": true,
        "pause_after_trial": true,
        "connected_by": "user_id",
        "created_at": "2022-01-01T11:22:33.012345Z",
        "succeeded_at": null,
        "failed_at": null,
        "sync_frequency": 5,
		"schedule_type": "auto",
		"networking_method": "Directly",
		"data_delay_sensitivity": "NORMAL",
		"data_delay_threshold": 0,
        "status": {
            "setup_state": "incomplete",
            "sync_state": "paused",
            "update_state": "on_schedule",
            "is_historical_sync": true,
            "tasks": [{
				"code":"task_code",
				"message":"task_message"
			}],
            "warnings": [{
				"code":"warning_code",
				"message":"warning_message"
			}]
        },
        "setup_tests": [{
            "title": "Validate Login",
            "status": "FAILED",
            "message": "Invalid login credentials"
        }],
        "config": {
            "user": "user",
			"password": "password"
		}
	}
	`

	connectorUpdateResponse2 = `
	{
		"id": "connector_id",
        "group_id": "group_id",
        "service": "postgres",
        "service_version": 1,
        "schema": "postgres",
        "paused": false,
        "pause_after_trial": false,
        "sync_frequency": 1440,
		"daily_sync_time": "03:00",

		"connected_by": "user_id",
        "created_at": "2022-01-01T11:22:33.012345Z",
        "succeeded_at": null,
        "failed_at": null,
		"schedule_type": "auto",
		"networking_method": "Directly",
		"data_delay_sensitivity": "NORMAL",
		"data_delay_threshold": 0,
        "status": {
            "setup_state": "incomplete",
            "sync_state": "paused",
            "update_state": "on_schedule",
            "is_historical_sync": true,
            "tasks": [{
				"code":"task_code",
				"message":"task_message"
			}],
            "warnings": [{
				"code":"warning_code",
				"message":"warning_message"
			}]
        },
        "setup_tests": [{
            "title": "Validate Login",
            "status": "FAILED",
            "message": "Invalid login credentials"
        }],
        "config": {
            "user": "user1",
			"password": "password1",
			"host": "host",
			"port": 123
		}
	}
	`

	connectorUpdateResponseHd1 = `
	{
		"id": "connector_id",
        "group_id": "group_id",
        "service": "postgres",
        "service_version": 1,
        "schema": "postgres",
        "paused": true,
        "pause_after_trial": true,
        "connected_by": "user_id",
        "created_at": "2022-01-01T11:22:33.012345Z",
        "succeeded_at": null,
        "failed_at": null,
        "sync_frequency": 5,
		"schedule_type": "auto",
		"networking_method": "Directly",
		"data_delay_sensitivity": "NORMAL",
		"data_delay_threshold": 0,
		"hybrid_deployment_agent_id": "existing_agent_id",
        "status": {
            "setup_state": "incomplete",
            "sync_state": "paused",
            "update_state": "on_schedule",
            "is_historical_sync": true,
            "tasks": [{
				"code":"task_code",
				"message":"task_message"
			}],
            "warnings": [{
				"code":"warning_code",
				"message":"warning_message"
			}]
        },
        "setup_tests": [{
            "title": "Validate Login",
            "status": "FAILED",
            "message": "Invalid login credentials"
        }],
        "config": {
            "user": "user",
			"password": "password"
		}
	}
	`

	connectorUpdateResponseHd2 = `
	{
		"id": "connector_id",
        "group_id": "group_id",
        "service": "postgres",
        "service_version": 1,
        "schema": "postgres",
        "paused": false,
        "pause_after_trial": false,
        "sync_frequency": 1440,
		"daily_sync_time": "03:00",

		"connected_by": "user_id",
        "created_at": "2022-01-01T11:22:33.012345Z",
        "succeeded_at": null,
        "failed_at": null,
		"schedule_type": "auto",
		"networking_method": "Directly",
		"data_delay_sensitivity": "NORMAL",
		"data_delay_threshold": 0,
		"hybrid_deployment_agent_id": "new_agent_id",
        "status": {
            "setup_state": "incomplete",
            "sync_state": "paused",
            "update_state": "on_schedule",
            "is_historical_sync": true,
            "tasks": [{
				"code":"task_code",
				"message":"task_message"
			}],
            "warnings": [{
				"code":"warning_code",
				"message":"warning_message"
			}]
        },
        "setup_tests": [{
            "title": "Validate Login",
            "status": "FAILED",
            "message": "Invalid login credentials"
        }],
        "config": {
            "user": "user1",
			"password": "password1",
			"host": "host",
			"port": 123
		}
	}
	`

	connectorConfigListsMappingResponse = `
	{
		"id": "connector_id",
        "group_id": "group_id",
        "service": "google_sheets",
        "service_version": 1,
        "schema": "google_sheets_schema.table",
        "paused": true,
        "pause_after_trial": true,
        "connected_by": "user_id",
        "created_at": "2022-01-01T11:22:33.012345Z",
        "succeeded_at": null,
        "failed_at": null,
        "sync_frequency": 5,
		"schedule_type": "auto",
		"networking_method": "Directly",
		"data_delay_sensitivity": "NORMAL",
		"data_delay_threshold": 0,
        "status": {
            "setup_state": "incomplete",
            "sync_state": "paused",
            "update_state": "on_schedule",
            "is_historical_sync": true,
            "tasks": [{
				"code":"task_code",
				"message":"task_message"
			}],
            "warnings": [{
				"code":"warning_code",
				"message":"warning_message"
			}]
        },
        "setup_tests": [{
            "title": "Validate Login",
            "status": "FAILED",
            "message": "Invalid login credentials"
        }],
        "config": {
			"packed_mode_tables":["packed_mode_table_3", "packed_mode_table_2", "packed_mode_table_1"],
			"properties":["property_2", "property_1"],
			"primary_keys":["primary_key_2", "primary_key_1"],
			"report_suites": ["value_2", "value_1"],
			"elements": ["value_2", "value_1"],
			"metrics": ["value_2", "value_1"],
			"advertisables": ["value_2", "value_1"],
			"dimensions": ["value_2", "value_1"],
			"selected_exports": ["value_2", "value_1"],
			"apps": ["value_2", "value_1"],
			"sales_accounts": ["value_2", "value_1"],
			"finance_accounts": ["value_2", "value_1"],
			"projects": ["value_2", "value_1"],
			"user_profiles": ["value_2", "value_1"],
			"report_configuration_ids": ["value_2", "value_1"],
			"accounts": ["value_2", "value_1"],
			"fields": ["value_2", "value_1"],
			"breakdowns": ["value_2", "value_1"],
			"action_breakdowns": ["value_2", "value_1"],
			"pages": ["value_2", "value_1"],
			"repositories": ["value_2", "value_1"],
			"dimension_attributes": ["value_2", "value_1"],
			"columns": ["value_2", "value_1"],
			"manager_accounts": ["value_2", "value_1"],
			"profiles": ["value_2", "value_1"],
			"site_urls": ["value_2", "value_1"],
			"api_keys": ["value_2", "value_1"],
			"advertisers_id": ["value_2", "value_1"],
			"hosts": ["value_2", "value_1"],
			"advertisers": ["value_2", "value_1"],
			"organizations": ["value_2", "value_1"],
			"account_ids": ["value_2", "value_1"],
			"segments": ["value_2", "value_1"],
			"schema_registry_urls": ["value_2", "value_1"],
			"per_interaction_dimensions": ["value_2", "value_1"],
			"partners": ["value_2", "value_1"],
			"custom_floodlight_variables": ["value_2", "value_1"],
			"conversion_dimensions": ["value_2", "value_1"],
			"app_ids": ["value_2", "value_1"]
		}
	}
	`

	connectorConfigListsMappingTfConfig = `
	resource "fivetran_connector" "test_connector" {
		provider = fivetran-provider

		group_id = "group_id"
		service = "google_sheets"

		destination_schema {
			name = "google_sheets_schema"
			table = "table"
		}

		data_delay_sensitivity = "NORMAL"
		data_delay_threshold = 0

		trust_certificates = false
		trust_fingerprints = false
		run_setup_tests = false

		config {
			packed_mode_tables = ["packed_mode_table_1", "packed_mode_table_2", "packed_mode_table_3"]
			properties = ["property_1", "property_2"]
			primary_keys = ["primary_key_1", "primary_key_2"]

			app_ids = ["value_1", "value_2"]
			conversion_dimensions = ["value_1", "value_2"]
			custom_floodlight_variables = ["value_1", "value_2"]
			partners = ["value_1", "value_2"]
			per_interaction_dimensions = ["value_1", "value_2"]
			schema_registry_urls = ["value_1", "value_2"]
		    segments = ["value_1", "value_2"]

			metrics = ["value_1", "value_2"]
			advertisables = ["value_1", "value_2"]
			dimensions = ["value_1", "value_2"]
			selected_exports = ["value_1", "value_2"]
			apps = ["value_1", "value_2"]
			sales_accounts = ["value_1", "value_2"]
			finance_accounts = ["value_1", "value_2"]
			projects = ["value_1", "value_2"]
			user_profiles = ["value_1", "value_2"]
			report_configuration_ids = ["value_1", "value_2"]
			accounts = ["value_1", "value_2"]
			fields = ["value_1", "value_2"]
			breakdowns = ["value_1", "value_2"]
			action_breakdowns = ["value_1", "value_2"]
			pages = ["value_1", "value_2"]
			repositories = ["value_1", "value_2"]
			dimension_attributes = ["value_1", "value_2"]
			columns = ["value_1", "value_2"]
			manager_accounts = ["value_1", "value_2"]
			profiles = ["value_1", "value_2"]
			site_urls = ["value_1", "value_2"]
			api_keys = ["value_1", "value_2"]
			advertisers_id = ["value_1", "value_2"]
			hosts = ["value_1", "value_2"]
			advertisers = ["value_1", "value_2"]
			organizations = ["value_1", "value_2"]
			account_ids = ["value_1", "value_2"]
			elements = ["value_1", "value_2"]
			report_suites = ["value_1", "value_2"]
		}
	}
	`

	workdayConnectorPostResponse = `
	{
		"id": "connection_id",
		"group_id": "group_id",
		"service": "workday_adaptive",
		"service_version": 0,
		"schema": "workday_adaptive",
		"connected_by": "user_id",
		"created_at": "2026-01-01T05:27:48Z",
		"succeeded_at": null,
		"failed_at": null,
		"paused": true,
		"pause_after_trial": false,
		"sync_frequency": 360,
		"data_delay_threshold": 0,
		"data_delay_sensitivity": "NORMAL",
		"private_link_id": null,
		"networking_method": "Directly",
		"proxy_agent_id": null,
		"schedule_type": "auto",
		"status": {
			"setup_state": "connected",
			"schema_status": "ready",
			"sync_state": "paused",
			"update_state": "on_schedule",
			"is_historical_sync": true,
			"tasks": [],
			"warnings": []
		},
		"setup_tests": [
			{
			"title": "Validating report parameters",
			"status": "PASSED",
			"message": "",
			"details": "Some details"
			},
			{
			"title": "Validating adaptive credentials",
			"status": "PASSED",
			"message": "",
			"details": [{
					"name": "some name",
					"hash": "abc123="
				}]
			}
		],
		"config": {
			"login": "mail@mail.com",
			"password": "******",
			"instance_code": "INSTANCE_CODE1",
			"reports": [
				{
					"table": "table_1",
					"version_sync_strategy": "SYNC_SELECT_VERSIONS",
					"versions": ["2945"],
					"accounts": [
						{ "id": "3", "flag": true },
						{ "id": "4", "flag": true }
					],
					"dimensions": ["3", "4"],
					"include_zero_rows": true
				}
			]
		}
	}
	`

	workdayConnectorPatchResponse = `
	{
		"id": "connection_id",
		"group_id": "group_id",
		"service": "workday_adaptive",
		"service_version": 0,
		"schema": "workday_adaptive",
		"connected_by": "user_id",
		"created_at": "2026-01-01T05:27:48Z",
		"succeeded_at": null,
		"failed_at": null,
		"paused": true,
		"pause_after_trial": false,
		"sync_frequency": 360,
		"data_delay_threshold": 0,
		"data_delay_sensitivity": "NORMAL",
		"private_link_id": null,
		"networking_method": "Directly",
		"proxy_agent_id": null,
		"schedule_type": "auto",
		"status": {
			"setup_state": "connected",
			"schema_status": "ready",
			"sync_state": "paused",
			"update_state": "on_schedule",
			"is_historical_sync": true,
			"tasks": [],
			"warnings": []
		},
		"setup_tests": [
			{
			"title": "Validating report parameters",
			"status": "PASSED",
			"message": "",
			"details": "Some details"
			},
			{
			"title": "Validating adaptive credentials",
			"status": "PASSED",
			"message": "",
			"details": [{
					"name": "some name",
					"hash": "abc123="
				}]
			}
		],
		"config": {
			"login": "mail@mail.com",
			"password": "******",
			"instance_code": "INSTANCE_CODE1",
			"reports": [
				{
					"table": "table_1",
					"version_sync_strategy": "SYNC_SELECT_VERSIONS",
					"versions": ["2945"],
					"accounts": [
						{ "id": "3", "flag": true },
						{ "id": "4", "flag": true },
						{ "id": "5", "flag": true }
					],
					"dimensions": ["3", "4"],
					"include_zero_rows": true
				},
				{
					"table": "table_2",
					"version_sync_strategy": "SYNC_SELECT_VERSIONS",
					"versions": ["2945"],
					"accounts": [
						{ "id": "11", "flag": true },
						{ "id": "12", "flag": true }
					],
					"dimensions": ["11"],
					"include_zero_rows": true
				}
			]
		}
	}
	`

	unsupportedServiceResponse = `
	{
		"id": "connector_id",
        "group_id": "group_id",
		"service": "unsupported_service",
		"service_version": 0,
		"schema": "schema1",
		"connected_by": "user_id",
		"created_at": "2025-11-19T11:14:34.391353Z",
		"failed_at": "2025-11-19T11:14:34.391353Z",
		"succeeded_at": "2025-11-19T11:14:34.391353Z",
		"paused": true,
		"pause_after_trial": false,
		"sync_frequency": 30,
		"data_delay_threshold": 0,
		"data_delay_sensitivity": "NORMAL",
		"private_link_id": null,
		"networking_method": "Directly",
		"schedule_type": "auto",
		"status": {
			"tasks": [],
			"warnings": []
		},
		"config": {
		}
	}
	`
)

func setupMockClientConnectorResourceListMappingConfig(t *testing.T) {
	tfmock.MockClient().Reset()

	connectorListsMockGetHandler = tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorMockData), nil
		},
	)

	connectorListsMockPostHandler = tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			connectorMockData = tfmock.CreateMapFromJsonString(t, connectorConfigListsMappingResponse)
			return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", connectorMockData), nil
		},
	)

	connectorListsMockDelete = tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connector_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			connectorMockData = nil
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorMockData), nil
		},
	)
}

func setupMockClientConnectorResourceUpdate(t *testing.T) {
	tfmock.MockClient().Reset()
	updateIteration := 0

	checkPatternNotRepresentedIfNotSet := func(t *testing.T, body map[string]interface{}) {
		if c, ok := body["config"]; ok {
			config := c.(map[string]interface{})
			_, ok := config["pattern"]
			tfmock.AssertEqual(t, ok, false)
		}
	}

	connectorMockUpdateGetHandler = tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorMockData), nil
		},
	)

	connectorMockUpdatePostHandler = tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			checkPatternNotRepresentedIfNotSet(t, tfmock.RequestBodyToJson(t, req))
			connectorMockData = tfmock.CreateMapFromJsonString(t, connectorUpdateResponse1)
			return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", connectorMockData), nil
		},
	)

	connectorMockUpdatePatchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connector_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			updateIteration++
			checkPatternNotRepresentedIfNotSet(t, tfmock.RequestBodyToJson(t, req))
			if updateIteration == 1 {
				connectorMockData = tfmock.CreateMapFromJsonString(t, connectorUpdateResponse1)
			} else {
				connectorMockData = tfmock.CreateMapFromJsonString(t, connectorUpdateResponse2)
			}
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorMockData), nil
		},
	)

	connectorMockUpdateDelete = tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connector_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			connectorMockData = nil
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorMockData), nil
		},
	)

	tfmock.MockClient().When(http.MethodPost, "/v1/connections/connector_id/test").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorMockData), nil
		},
	)
}

func setupMockClientConnectorResourceUpdateHd(t *testing.T) {
	tfmock.MockClient().Reset()

	checkPatternNotRepresentedIfNotSet := func(t *testing.T, body map[string]interface{}) {
		if c, ok := body["config"]; ok {
			config := c.(map[string]interface{})
			_, ok := config["pattern"]
			tfmock.AssertEqual(t, ok, false)
		}
	}

	connectorMockUpdateHdGetHandler = tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorMockData), nil
		},
	)

	connectorMockUpdateHdPostHandler = tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			checkPatternNotRepresentedIfNotSet(t, tfmock.RequestBodyToJson(t, req))
			connectorMockData = tfmock.CreateMapFromJsonString(t, connectorUpdateResponseHd1)
			return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", connectorMockData), nil
		},
	)

	connectorMockUpdateHdPatchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connector_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			checkPatternNotRepresentedIfNotSet(t, tfmock.RequestBodyToJson(t, req))
			connectorMockData = tfmock.CreateMapFromJsonString(t, connectorUpdateResponseHd2)
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorMockData), nil
		},
	)

	connectorMockUpdateDelete = tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connector_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			connectorMockData = nil
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorMockData), nil
		},
	)

	tfmock.MockClient().When(http.MethodPost, "/v1/connections/connector_id/test").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorMockData), nil
		},
	)
}

func setupMockClientConnectorResourceWorkday(t *testing.T) {
	tfmock.MockClient().Reset()
	connectorMockData = nil

	connectorMockUpdateGetHandler = tfmock.MockClient().When(http.MethodGet, "/v1/connections/connection_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorMockData), nil
		},
	)

	connectorMockUpdatePostHandler = tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			// body = tfmock.RequestBodyToJson(t, req))
			connectorMockData = tfmock.CreateMapFromJsonString(t, workdayConnectorPostResponse)
			return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", connectorMockData), nil
		},
	)

	connectorMockUpdatePatchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connection_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			// body = tfmock.RequestBodyToJson(t, req))
			connectorMockData = tfmock.CreateMapFromJsonString(t, workdayConnectorPatchResponse)
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorMockData), nil
		},
	)

	connectorMockUpdateDelete = tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connection_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			connectorMockData = nil
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorMockData), nil
		},
	)
}

func setupMockClientConnectorResourceEmptyConfig(t *testing.T) {
	tfmock.MockClient().Reset()

	connectorEmptyMockGetHandler = tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorMockData), nil
		},
	)

	connectorEmptyMockPostHandler = tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			connectorMockData = tfmock.CreateMapFromJsonString(t, connectorWithoutConfig)
			return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", connectorMockData), nil
		},
	)

	connectorEmptyMockDelete = tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connector_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			connectorMockData = nil
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorMockData), nil
		},
	)
}

func TestResourceConnectorUpdateMock(t *testing.T) {
	step1 := resource.TestStep{
		Config: `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service = "postgres"

			data_delay_sensitivity = "NORMAL"
			data_delay_threshold = 0

			destination_schema {
				prefix = "postgres"
			}

			trust_certificates = false
			trust_fingerprints = false
			run_setup_tests = false

			config {
				user = "user"
				password = "password"
			}
		}

		resource "fivetran_connector_schedule" "test_connector_schedule" {
			provider = fivetran-provider

			connector_id = "connector_id"
			sync_frequency = 5
			paused = true
			pause_after_trial = true
			schedule_type = "auto"
		}
		`,

		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdatePostHandler.Interactions, 1)
				tfmock.AssertEqual(t, connectorMockUpdateGetHandler.Interactions, 0)
				tfmock.AssertEqual(t, connectorMockUpdatePatchHandler.Interactions, 1)
				tfmock.AssertNotEmpty(t, connectorMockData)
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "service", "postgres"),
		),
	}

	step2 := resource.TestStep{
		Config: `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service = "postgres"

			data_delay_sensitivity = "NORMAL"
			data_delay_threshold = 0

			destination_schema {
				prefix = "postgres"
			}

			trust_certificates = true
			trust_fingerprints = true
			run_setup_tests = true

			config {
				user = "user1"
				password = "password1"
				host = "host"
				port = "123"
			}
		}

		resource "fivetran_connector_schedule" "test_connector_schedule" {
			provider = fivetran-provider

			connector_id = "connector_id"
			sync_frequency = 1440
			paused = false
			pause_after_trial = false
			daily_sync_time = "03:00"
		}
		`,

		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdatePostHandler.Interactions, 1)
				tfmock.AssertEqual(t, connectorMockUpdateGetHandler.Interactions, 4)
				tfmock.AssertEqual(t, connectorMockUpdatePatchHandler.Interactions, 3)
				tfmock.AssertNotEmpty(t, connectorMockData)
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "service", "postgres"),
		),
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck: func() {
				setupMockClientConnectorResourceUpdate(t)
			},
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdateDelete.Interactions, 1)
				tfmock.AssertEmpty(t, connectorMockData)
				return nil
			},

			Steps: []resource.TestStep{
				step1,
				step2,
			},
		},
	)
}

func setupMockClientConnectorResourceUpdateConfig(t *testing.T) {
	tfmock.MockClient().Reset()
	updateIteration := 0

	connectorMockUpdateGetHandler = tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorMockData), nil
		},
	)

	connectorMockUpdatePostHandler = tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			postRequestJson = tfmock.RequestBodyToJson(t, req)
			connectorMockData = tfmock.CreateMapFromJsonString(t, coilConnectorCreateResponse1)
			return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", connectorMockData), nil
		},
	)

	connectorMockUpdatePatchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connector_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			updateIteration++

			patchRequestJson = tfmock.RequestBodyToJson(t, req)
			if updateIteration <= 2 {
				connectorMockData = tfmock.CreateMapFromJsonString(t, coilConnectorPatchResponse1)
			} else {
				connectorMockData = tfmock.CreateMapFromJsonString(t, coilConnectorPatchResponse2)
			}
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorMockData), nil
		},
	)

	connectorMockUpdateDelete = tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connector_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			connectorMockData = nil
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorMockData), nil
		},
	)

	tfmock.MockClient().When(http.MethodPost, "/v1/connections/connector_id/test").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorMockData), nil
		},
	)
}

func TestResourceUpdateSensitiveFieldInConfigMock(t *testing.T) {
	//fivetran.Debug(true)
	step1 := resource.TestStep{
		Config: `
		locals {
		  config = jsondecode("{\"tenant_id\":\"tenant1\",\"client_id\":\"client_id1\",\"client_secret\":\"client_secret1\"}")
		}
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service           = "microsoft_entra_id"
			networking_method = "Directly"
			run_setup_tests   = true
			destination_schema {
				name = "microsoft_entra_id"
			}
			config {
				tenant        = sensitive(local.config.tenant_id)
				client_id     = sensitive(local.config.client_id)
				client_secret = sensitive(local.config.client_secret)
			}
		}

		resource "fivetran_connector_schedule" "test_connector_schedule" {
			provider = fivetran-provider

			connector_id   = fivetran_connector.test_connector.id
			sync_frequency = 30
			lifecycle {
				ignore_changes = [sync_frequency]
			}
		}
		`,

		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdatePostHandler.Interactions, 1)
				tfmock.AssertEqual(t, connectorMockUpdateGetHandler.Interactions, 0)
				tfmock.AssertEqual(t, connectorMockUpdatePatchHandler.Interactions, 1)
				tfmock.AssertNotEmpty(t, connectorMockData)
				postRequestConfig := postRequestJson["config"].(map[string]interface{})
				tfmock.AssertEqual(t, postRequestConfig["client_secret"], "client_secret1")
				tfmock.AssertEqual(t, postRequestConfig["client_id"], "client_id1")
				tfmock.AssertEqual(t, postRequestConfig["tenant"], "tenant1")

				tfmock.AssertEmpty(t, patchRequestJson["config"]) // patch invocation from fivetran_connector_schedule resource creation should not contain config
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "service", "microsoft_entra_id"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.tenant", "tenant1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.client_secret", "client_secret1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.client_id", "client_id1"),
		),
	}

	step2 := resource.TestStep{
		Config: `
		locals {
		  config = jsondecode("{\"tenant_id\":\"tenant1\",\"client_id\":\"client_id1\",\"client_secret\":\"client_secret2\"}")
		}
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service           = "microsoft_entra_id"
			networking_method = "Directly"
			run_setup_tests   = true
			destination_schema {
				name = "microsoft_entra_id"
			}
			config {
				tenant        = sensitive(local.config.tenant_id)
				client_id     = sensitive(local.config.client_id)
				client_secret = sensitive(local.config.client_secret)
			}
		}

		resource "fivetran_connector_schedule" "test_connector_schedule" {
			provider = fivetran-provider

			connector_id   = fivetran_connector.test_connector.id
			sync_frequency = 30
			lifecycle {
				ignore_changes = [sync_frequency]
			}
		}
		`,
		PreConfig: func() {
			connectorMockUpdatePostHandler.Interactions = 0
			connectorMockUpdateGetHandler.Interactions = 0
			connectorMockUpdatePatchHandler.Interactions = 0
			postRequestJson = nil
			patchRequestJson = nil
		},
		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdatePostHandler.Interactions, 0)
				tfmock.AssertEqual(t, connectorMockUpdateGetHandler.Interactions, 2)
				tfmock.AssertEqual(t, connectorMockUpdatePatchHandler.Interactions, 1)
				patchRequestConfig := patchRequestJson["config"].(map[string]interface{})
				tfmock.AssertEqual(t, patchRequestConfig["client_secret"], "client_secret2")
				tfmock.AssertEmpty(t, patchRequestConfig["client_id"])
				tfmock.AssertEmpty(t, patchRequestConfig["tenant"])
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "service", "microsoft_entra_id"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.tenant", "tenant1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.client_secret", "client_secret2"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.client_id", "client_id1"),
		),
	}

	step3 := resource.TestStep{
		Config: `
		locals {
		  config = jsondecode("{\"tenant_id\":\"tenant1\",\"client_id\":\"client_id2\",\"client_secret\":\"client_secret2\"}")
		}
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service           = "microsoft_entra_id"
			networking_method = "Directly"
			run_setup_tests   = true
			destination_schema {
				name = "microsoft_entra_id"
			}
			config {
				tenant        = sensitive(local.config.tenant_id)
				client_id     = sensitive(local.config.client_id)
				client_secret = sensitive(local.config.client_secret)
			}
		}

		resource "fivetran_connector_schedule" "test_connector_schedule" {
			provider = fivetran-provider

			connector_id   = fivetran_connector.test_connector.id
			sync_frequency = 30
			lifecycle {
				ignore_changes = [sync_frequency]
			}
		}
		`,
		PreConfig: func() {
			connectorMockUpdatePostHandler.Interactions = 0
			connectorMockUpdateGetHandler.Interactions = 0
			connectorMockUpdatePatchHandler.Interactions = 0
			postRequestJson = nil
			patchRequestJson = nil
		},
		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdatePostHandler.Interactions, 0)
				tfmock.AssertEqual(t, connectorMockUpdateGetHandler.Interactions, 2)
				tfmock.AssertEqual(t, connectorMockUpdatePatchHandler.Interactions, 1)
				tfmock.AssertNotEmpty(t, connectorMockData)
				patchRequestConfig := patchRequestJson["config"].(map[string]interface{})

				tfmock.AssertEmpty(t, patchRequestConfig["client_secret"])
				tfmock.AssertEqual(t, patchRequestConfig["client_id"], "client_id2")
				tfmock.AssertEmpty(t, patchRequestConfig["tenant"])
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "service", "microsoft_entra_id"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.tenant", "tenant1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.client_secret", "client_secret2"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.client_id", "client_id2"),
		),
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck: func() {
				setupMockClientConnectorResourceUpdateConfig(t)
			},
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdateDelete.Interactions, 1)
				tfmock.AssertEmpty(t, connectorMockData)
				return nil
			},

			Steps: []resource.TestStep{
				step1,
				step2,
				step3,
			},
		},
	)
}

func TestResourceImportAttemptOfUnsupportedServiceMock(t *testing.T) {

	step1 := resource.TestStep{
		Config: `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider
		}
		`,
		ImportState:   true,
		ResourceName:  "fivetran_connector.test_connector",
		ImportStateId: "connector_id",
		PreConfig: func() {
			postRequestJson = nil
			patchRequestJson = nil
			connectorMockData = tfmock.CreateMapFromJsonString(t, unsupportedServiceResponse)
		},
		ExpectError: regexp.MustCompile(`Unknown connector service: unsupported_service`),
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck: func() {
				setupMockClientConnectorResourceUpdateConfig(t)
			},
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdateDelete.Interactions, 1)
				tfmock.AssertEmpty(t, connectorMockData)
				return nil
			},

			Steps: []resource.TestStep{
				step1,
			},
		},
	)
}

func TestResourceImportThenUpdateSensitiveFieldInConfigMock(t *testing.T) {

	step1 := resource.TestStep{
		Config: `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider
		}
		`,
		ImportState:        true,
		ResourceName:       "fivetran_connector.test_connector",
		ImportStateId:      "connector_id",
		ImportStatePersist: true,
		PreConfig: func() {
			connectorMockUpdatePostHandler.Interactions = 0
			connectorMockUpdateGetHandler.Interactions = 0
			connectorMockUpdatePatchHandler.Interactions = 0
			postRequestJson = nil
			patchRequestJson = nil
			connectorMockData = tfmock.CreateMapFromJsonString(t, coilConnectorPatchResponse1)
		},
		ImportStateCheck: tfmock.ComposeImportStateCheck(
			func(s []*terraform.InstanceState) error {
				tfmock.AssertEqual(t, connectorMockUpdatePostHandler.Interactions, 0)
				tfmock.AssertEqual(t, connectorMockUpdateGetHandler.Interactions, 1)
				tfmock.AssertEqual(t, connectorMockUpdatePatchHandler.Interactions, 0)
				return nil
			},
			tfmock.CheckImportResourceAttr("fivetran_connector", "connector_id", "service", "microsoft_entra_id"),
			tfmock.CheckImportResourceAttr("fivetran_connector", "connector_id", "config.tenant", "tenant1"),
			tfmock.CheckNoImportResourceAttr("fivetran_connector", "connector_id", "config.client_secret"), // sensitive field are not imported, as their values are unknown
			tfmock.CheckImportResourceAttr("fivetran_connector", "connector_id", "config.client_id", "client_id1"),
		),
	}

	step2 := resource.TestStep{
		Config: `
		locals {
		  config = jsondecode("{\"tenant_id\":\"tenant1\",\"client_id\":\"client_id1\",\"client_secret\":\"client_secret3\"}")
		}
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service           = "microsoft_entra_id"
			networking_method = "Directly"
			run_setup_tests   = true
			destination_schema {
				name = "microsoft_entra_id"
			}
			config {
				tenant        = sensitive(local.config.tenant_id)
				client_id     = sensitive(local.config.client_id)
				client_secret = sensitive(local.config.client_secret)
			}
		}
		`,
		PreConfig: func() {
			connectorMockUpdatePostHandler.Interactions = 0
			connectorMockUpdateGetHandler.Interactions = 0
			connectorMockUpdatePatchHandler.Interactions = 0
			postRequestJson = nil
			patchRequestJson = nil
		},
		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdatePostHandler.Interactions, 0)
				tfmock.AssertEqual(t, connectorMockUpdateGetHandler.Interactions, 1)
				tfmock.AssertEqual(t, connectorMockUpdatePatchHandler.Interactions, 1)
				patchRequestConfig := patchRequestJson["config"].(map[string]interface{})
				tfmock.AssertEqual(t, patchRequestConfig["client_secret"], "client_secret3")
				tfmock.AssertEmpty(t, patchRequestConfig["client_id"])
				tfmock.AssertEmpty(t, patchRequestConfig["tenant"])
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "service", "microsoft_entra_id"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.tenant", "tenant1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.client_secret", "client_secret3"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.client_id", "client_id1"),
		),
	}

	step3 := resource.TestStep{
		Config: `
		locals {
		  config = jsondecode("{\"tenant_id\":\"tenant1\",\"client_id\":\"client_id1\",\"client_secret\":\"client_secret4\"}")
		}
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service           = "microsoft_entra_id"
			networking_method = "Directly"
			run_setup_tests   = true
			destination_schema {
				name = "microsoft_entra_id"
			}
			config {
				tenant        = sensitive(local.config.tenant_id)
				client_id     = sensitive(local.config.client_id)
				client_secret = sensitive(local.config.client_secret)
			}
		}
		`,
		PreConfig: func() {
			connectorMockUpdatePostHandler.Interactions = 0
			connectorMockUpdateGetHandler.Interactions = 0
			connectorMockUpdatePatchHandler.Interactions = 0
			postRequestJson = nil
			patchRequestJson = nil
		},
		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdatePostHandler.Interactions, 0)
				tfmock.AssertEqual(t, connectorMockUpdateGetHandler.Interactions, 1)
				tfmock.AssertEqual(t, connectorMockUpdatePatchHandler.Interactions, 1)
				patchRequestConfig := patchRequestJson["config"].(map[string]interface{})
				tfmock.AssertEqual(t, patchRequestConfig["client_secret"], "client_secret4")
				tfmock.AssertEmpty(t, patchRequestConfig["client_id"])
				tfmock.AssertEmpty(t, patchRequestConfig["tenant"])
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "service", "microsoft_entra_id"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.tenant", "tenant1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.client_secret", "client_secret4"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.client_id", "client_id1"),
		),
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck: func() {
				setupMockClientConnectorResourceUpdateConfig(t)
			},
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdateDelete.Interactions, 1)
				tfmock.AssertEmpty(t, connectorMockData)
				return nil
			},

			Steps: []resource.TestStep{
				step1,
				step2,
				step3,
			},
		},
	)
}

func TestResourceConsequentUpdatesOfSensitiveFieldInConfigMock(t *testing.T) {

	step1 := resource.TestStep{
		Config: `
		locals {
		  config = jsondecode("{\"tenant_id\":\"tenant1\",\"client_id\":\"client_id1\",\"client_secret\":\"client_secret5\"}")
		}
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service           = "microsoft_entra_id"
			networking_method = "Directly"
			run_setup_tests   = true
			destination_schema {
				name = "microsoft_entra_id"
			}
			config {
				tenant        = sensitive(local.config.tenant_id)
				client_id     = sensitive(local.config.client_id)
				client_secret = sensitive(local.config.client_secret)
			}
		}
		`,
		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdatePostHandler.Interactions, 1)
				tfmock.AssertEqual(t, connectorMockUpdateGetHandler.Interactions, 0)
				tfmock.AssertEqual(t, connectorMockUpdatePatchHandler.Interactions, 0)
				postRequestConfig := postRequestJson["config"].(map[string]interface{})
				tfmock.AssertEqual(t, postRequestConfig["client_secret"], "client_secret5")
				tfmock.AssertEqual(t, postRequestConfig["client_id"], "client_id1")
				tfmock.AssertEqual(t, postRequestConfig["tenant"], "tenant1")
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "service", "microsoft_entra_id"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.tenant", "tenant1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.client_secret", "client_secret5"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.client_id", "client_id1"),
		),
	}

	step2 := resource.TestStep{
		Config: `
		locals {
		  config = jsondecode("{\"tenant_id\":\"tenant1\",\"client_id\":\"client_id1\",\"client_secret\":\"client_secret6\"}")
		}
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service           = "microsoft_entra_id"
			networking_method = "Directly"
			run_setup_tests   = true
			destination_schema {
				name = "microsoft_entra_id"
			}
			config {
				tenant        = sensitive(local.config.tenant_id)
				client_id     = sensitive(local.config.client_id)
				client_secret = sensitive(local.config.client_secret)
			}
		}
		`,
		PreConfig: func() {
			connectorMockUpdatePostHandler.Interactions = 0
			connectorMockUpdateGetHandler.Interactions = 0
			connectorMockUpdatePatchHandler.Interactions = 0
			postRequestJson = nil
			patchRequestJson = nil
		},
		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdatePostHandler.Interactions, 0)
				tfmock.AssertEqual(t, connectorMockUpdateGetHandler.Interactions, 1)
				tfmock.AssertEqual(t, connectorMockUpdatePatchHandler.Interactions, 1)
				patchRequestConfig := patchRequestJson["config"].(map[string]interface{})
				tfmock.AssertEqual(t, patchRequestConfig["client_secret"], "client_secret6")
				tfmock.AssertEmpty(t, patchRequestConfig["client_id"])
				tfmock.AssertEmpty(t, patchRequestConfig["tenant"])
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "service", "microsoft_entra_id"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.tenant", "tenant1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.client_secret", "client_secret6"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.client_id", "client_id1"),
		),
	}

	step3 := resource.TestStep{
		Config: `
		locals {
		  config = jsondecode("{\"tenant_id\":\"tenant1\",\"client_id\":\"client_id1\",\"client_secret\":\"client_secret7\"}")
		}
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service           = "microsoft_entra_id"
			networking_method = "Directly"
			run_setup_tests   = true
			destination_schema {
				name = "microsoft_entra_id"
			}
			config {
				tenant        = sensitive(local.config.tenant_id)
				client_id     = sensitive(local.config.client_id)
				client_secret = sensitive(local.config.client_secret)
			}
		}
		`,
		PreConfig: func() {
			connectorMockUpdatePostHandler.Interactions = 0
			connectorMockUpdateGetHandler.Interactions = 0
			connectorMockUpdatePatchHandler.Interactions = 0
			postRequestJson = nil
			patchRequestJson = nil
		},
		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdatePostHandler.Interactions, 0)
				tfmock.AssertEqual(t, connectorMockUpdateGetHandler.Interactions, 1)
				tfmock.AssertEqual(t, connectorMockUpdatePatchHandler.Interactions, 1)
				patchRequestConfig := patchRequestJson["config"].(map[string]interface{})
				tfmock.AssertEqual(t, patchRequestConfig["client_secret"], "client_secret7")
				tfmock.AssertEmpty(t, patchRequestConfig["client_id"])
				tfmock.AssertEmpty(t, patchRequestConfig["tenant"])
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "service", "microsoft_entra_id"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.tenant", "tenant1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.client_secret", "client_secret7"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.client_id", "client_id1"),
		),
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck: func() {
				setupMockClientConnectorResourceUpdateConfig(t)
			},
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdateDelete.Interactions, 1)
				tfmock.AssertEmpty(t, connectorMockData)
				return nil
			},

			Steps: []resource.TestStep{
				step1,
				step2,
				step3,
			},
		},
	)
}

func TestResourceConnectorHybridDeploymentMock(t *testing.T) {
	step1 := resource.TestStep{
		Config: `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service = "postgres"

			hybrid_deployment_agent_id = "existing_agent_id"
			data_delay_threshold = 0

			destination_schema {
				prefix = "postgres"
			}

			trust_certificates = false
			trust_fingerprints = false
			run_setup_tests = false

			config {
				user = "user"
				password = "password"
			}
		}
		`,

		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdateHdPostHandler.Interactions, 1)
				tfmock.AssertEqual(t, connectorMockUpdateHdGetHandler.Interactions, 0)
				tfmock.AssertEqual(t, connectorMockUpdateHdPatchHandler.Interactions, 0)
				tfmock.AssertNotEmpty(t, connectorMockData)
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "service", "postgres"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "hybrid_deployment_agent_id", "existing_agent_id"),
		),
	}

	step2 := resource.TestStep{
		Config: `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service = "postgres"

			hybrid_deployment_agent_id = "new_agent_id"
			data_delay_threshold = 0

			destination_schema {
				prefix = "postgres"
			}

			trust_certificates = true
			trust_fingerprints = true
			run_setup_tests = true

			config {
				user = "user1"
				password = "password1"
				host = "host"
				port = "123"
			}
		}
		`,

		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdateHdPostHandler.Interactions, 1)
				tfmock.AssertEqual(t, connectorMockUpdateHdGetHandler.Interactions, 2)
				tfmock.AssertEqual(t, connectorMockUpdateHdPatchHandler.Interactions, 1)
				tfmock.AssertNotEmpty(t, connectorMockData)
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "service", "postgres"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "hybrid_deployment_agent_id", "new_agent_id"),
		),
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck: func() {
				setupMockClientConnectorResourceUpdateHd(t)
			},
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdateDelete.Interactions, 1)
				tfmock.AssertEmpty(t, connectorMockData)
				return nil
			},

			Steps: []resource.TestStep{
				step1,
				step2,
			},
		},
	)
}

func TestResourceConnectorEmptyConfigMock(t *testing.T) {
	step1 := resource.TestStep{
		Config: `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service = "postgres"

			data_delay_sensitivity = "NORMAL"
			data_delay_threshold = 0

			destination_schema {
				prefix = "postgres"
			}

			trust_certificates = false
			trust_fingerprints = false
			run_setup_tests = false

			timeouts {
				create = "0"
			}

			config {

			}
		}`,

		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorEmptyMockPostHandler.Interactions, 1)
				tfmock.AssertEqual(t, connectorEmptyMockGetHandler.Interactions, 0)
				tfmock.AssertNotEmpty(t, connectorMockData)
				return nil
			},
			//resource.TestCheckNoResourceAttr("fivetran_connector.test_connector", "config"),
		),
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck: func() {
				setupMockClientConnectorResourceEmptyConfig(t)
			},
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorEmptyMockDelete.Interactions, 1)
				tfmock.AssertEmpty(t, connectorMockData)
				return nil
			},

			Steps: []resource.TestStep{
				step1,
			},
		},
	)
}

func TestResourceConnectorListsConfigMock(t *testing.T) {
	step1 := resource.TestStep{
		Config: connectorConfigListsMappingTfConfig,

		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorListsMockPostHandler.Interactions, 1)
				tfmock.AssertEqual(t, connectorListsMockGetHandler.Interactions, 0)
				tfmock.AssertNotEmpty(t, connectorMockData)
				return nil
			},
		),
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck: func() {
				setupMockClientConnectorResourceListMappingConfig(t)
			},
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorListsMockDelete.Interactions, 1)
				tfmock.AssertEmpty(t, connectorMockData)
				return nil
			},

			Steps: []resource.TestStep{
				step1,
			},
		},
	)
}

func createConnectorTestResponseJsonMock(id, groupId, service, schema, table_group_name, config string) string {
	template := `
	{
		"id": "%v",
		"group_id": "%v",
		"service": "%v",
		"service_version": 0,
		"schema": "%v",
		"table_group_name": "%v",
		"paused": true,
		"pause_after_trial": true,
		"connected_by": "monitoring_assuring",
		"created_at": "2020-03-11T15:03:55.743708Z",
		"succeeded_at": "2020-03-17T12:31:40.870504Z",
		"failed_at": "2021-01-15T10:55:00.056497Z",
		"sync_frequency": 360,
		"data_delay_sensitivity": "NORMAL",
		"data_delay_threshold": 0,
		"schedule_type": "auto",
		"networking_method": "Directly",
		"status": {
			"setup_state": "incomplete",
			"schema_status": "ready",
			"sync_state": "scheduled",
			"update_state": "delayed",
			"is_historical_sync": false,
			"tasks": [
				{
					"code": "reconnect",
					"message": "Reconnect"
				}
			],
			"warnings": []
		},
		"config": 
		%v
	}
	`
	return fmt.Sprintf(template, id, groupId, service, schema, table_group_name, config)
}

func TestResourceConnectorNoDestinationSchemaMock(t *testing.T) {
	step1 :=
		resource.TestStep{Config: `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id           = "group_id"
			service            = "amplitude"
		}`,
			ExpectError: regexp.MustCompile("Unable to Create Connector Resource."),
		}

	resource.Test(
		t,
		resource.TestCase{

			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				return nil
			},
			Steps: []resource.TestStep{
				step1,
			},
		},
	)
}

func TestResourceConnectorUnknownServiceMock(t *testing.T) {
	step1 :=
		resource.TestStep{Config: `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id           = "group_id"
			service            = "unknown-service-name"

			data_delay_sensitivity = "NORMAL"
			data_delay_threshold = 0

			destination_schema {
				name = "schema"
			}
			config {}
		}`,
			ExpectError: regexp.MustCompile("Unable to Create Connector Resource."),
		}

	resource.Test(
		t,
		resource.TestCase{

			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				return nil
			},
			Steps: []resource.TestStep{
				step1,
			},
		},
	)
}

// TestResourceConnectorHostWithPrivateLinkMock ensures that configuring `config.host`
// together with `private_link_id` is rejected at plan time. Fivetran derives `host` from
// the private link server-side, so an explicit, conflicting `host` would otherwise only
// surface later as "Provider produced inconsistent result after apply".
func TestResourceConnectorHostWithPrivateLinkMock(t *testing.T) {
	step1 := resource.TestStep{
		Config: `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service = "postgres"

			private_link_id = "private_link_id_1"

			destination_schema {
				prefix = "postgres"
			}

			trust_certificates = false
			trust_fingerprints = false
			run_setup_tests = false

			config {
				user = "user"
				password = "password"
				host = "user-supplied-host.example.com"
				port = "5432"
			}
		}
		`,
		ExpectError: regexp.MustCompile("`host` Cannot Be Set Together With `private_link_id`"),
	}

	resource.Test(
		t,
		resource.TestCase{
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				return nil
			},
			Steps: []resource.TestStep{
				step1,
			},
		},
	)
}

// TestResourceConnectorSqlServerHvaHostWithPrivateLinkMock ensures that `config.host` is allowed
// together with `private_link_id` for sql_server_hva and both are sent in the request. For this
// service Fivetran derives `agent_host` from the private link, while `host` is the database address.
func TestResourceConnectorSqlServerHvaHostWithPrivateLinkMock(t *testing.T) {
	var postHandler *mock.Handler
	var responseData map[string]interface{}

	step1 := resource.TestStep{
		Config: `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service = "sql_server_hva"

			private_link_id = "private_link_id_1"

			destination_schema {
				prefix = "sql_server_hva"
			}

			trust_certificates = false
			trust_fingerprints = false
			run_setup_tests = false

			config {
				user = "user"
				password = "password"
				host = "db.example.com"
				port = "1433"
			}
		}
		`,

		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, postHandler.Interactions, 1)
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "private_link_id", "private_link_id_1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.host", "db.example.com"),
		),
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck: func() {
				tfmock.MockClient().Reset()

				tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
					},
				)

				tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connector_id").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						responseData = nil
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", nil), nil
					},
				)

				postHandler = tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						body := tfmock.RequestBodyToJson(t, req)

						tfmock.AssertKeyExistsAndHasValue(t, body, "service", "sql_server_hva")
						tfmock.AssertKeyExistsAndHasValue(t, body, "private_link_id", "private_link_id_1")
						if config, ok := tfmock.AssertKeyExists(t, body, "config").(map[string]interface{}); ok {
							tfmock.AssertKeyExistsAndHasValue(t, config, "host", "db.example.com")
						}

						responseData = tfmock.CreateMapFromJsonString(t, createConnectorTestResponseJsonMock(
							"connector_id",
							"group_id",
							"sql_server_hva",
							"sql_server_hva",
							"",
							`{
								"user": "user",
								"password": "******",
								"host": "db.example.com",
								"port": 1433
							}`,
						))
						responseData["private_link_id"] = "private_link_id_1"
						return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", responseData), nil
					},
				)
			},
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				tfmock.AssertEmpty(t, responseData)
				return nil
			},
			Steps: []resource.TestStep{
				step1,
			},
		},
	)
}

func TestResourceConnectorMock(t *testing.T) {
	var postHandler *mock.Handler
	step1 := resource.TestStep{
		Config: `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			service = "google_ads"
			group_id = "group_id"

			data_delay_sensitivity = "NORMAL"
			data_delay_threshold = 0

			destination_schema {
				name = "adwords_schema"
			}

			config {
				user = "user_name"
				password = "password"
				port = 5432
				account_ids = ["id1", "id2", "id3"]

				reports {
					table = "table1"
					report_type = "report_1"
					metrics = ["metric1", "metric2"]
				}
				reports {
					table = "table2"
					report_type = "report_2"
					metrics = ["metric2", "metric3"]
				}
			}
		}`,

		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, postHandler.Interactions, 1)
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "id", "connector_id"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "name", "adwords_schema"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "group_id", "group_id"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "service", "google_ads"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "destination_schema.name", "adwords_schema"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "data_delay_sensitivity", "NORMAL"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "data_delay_threshold", "0"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.user", "user_name"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.password", "password"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.port", "5432"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.account_ids.0", "id1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.account_ids.1", "id2"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.account_ids.2", "id3"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.reports.0.report_type", "report_1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.reports.0.metrics.0", "metric1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.reports.0.metrics.1", "metric2"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.reports.1.report_type", "report_2"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.reports.1.metrics.0", "metric2"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.reports.1.metrics.1", "metric3"),
		),
	}

	step2 := resource.TestStep{
		Config: `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			service = "google_ads"
			group_id = "group_id"

			data_delay_sensitivity = "NORMAL"
			data_delay_threshold = 0
			
			destination_schema {
				name = "adwords_schema"
			}

			run_setup_tests = true
			trust_certificates = true
			trust_fingerprints = true

			config {
				user = "user_name_1"
				password = "password_1"
				port = 2345
				always_encrypted = false

				reports {
					table = "table1"
					report_type = "report_1"
					metrics = ["metric1", "metric2"]
				}
			}
		}`,

		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, postHandler.Interactions, 1)
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "id", "connector_id"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "name", "adwords_schema"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "group_id", "group_id"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "service", "google_ads"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "destination_schema.name", "adwords_schema"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "data_delay_sensitivity", "NORMAL"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "data_delay_threshold", "0"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.user", "user_name_1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.password", "password_1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.port", "2345"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.always_encrypted", "false"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.reports.0.report_type", "report_1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.reports.0.metrics.0", "metric1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.reports.0.metrics.1", "metric2"),
		),
	}

	var responseData map[string]interface{}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck: func() {
				tfmock.MockClient().Reset()

				//getHandler =
				tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						if responseData == nil {
							return tfmock.FivetranSuccessResponse(t, req, http.StatusNotFound, "NotFound", nil), nil
						}
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
					},
				)

				tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connector_id").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", nil), nil
					},
				)

				postHandler = tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
					func(req *http.Request) (*http.Response, error) {

						body := tfmock.RequestBodyToJson(t, req)

						// Check the request
						tfmock.AssertKeyExistsAndHasValue(t, body, "service", "google_ads")
						tfmock.AssertKeyExistsAndHasValue(t, body, "group_id", "group_id")
						tfmock.AssertKeyExistsAndHasValue(t, body, "run_setup_tests", false)
						tfmock.AssertKeyExistsAndHasValue(t, body, "trust_certificates", false)
						tfmock.AssertKeyExistsAndHasValue(t, body, "trust_fingerprints", false)

						if config, ok := tfmock.AssertKeyExists(t, body, "config").(map[string]interface{}); ok {
							tfmock.AssertKeyExistsAndHasValue(t, config, "schema", "adwords_schema")
							tfmock.AssertKeyExistsAndHasValue(t, config, "user", "user_name")
							tfmock.AssertKeyExistsAndHasValue(t, config, "password", "password")
							tfmock.AssertKeyExistsAndHasValue(t, config, "port", float64(5432))
							if reports, ok := tfmock.AssertKeyExists(t, config, "reports").([]interface{}); ok {
								tfmock.AssertEqual(t, len(reports), 2)
							}
							if accountIds, ok := tfmock.AssertKeyExists(t, config, "account_ids").([]interface{}); ok {
								tfmock.AssertEqual(t, len(accountIds), 3)
							}
						}

						responseJson := createConnectorTestResponseJsonMock(
							"connector_id",
							"group_id",
							"google_ads",
							"adwords_schema",
							"adwords_schema",
							`{
								"user": "user_name",
								"password": "******",
								"port": 5432,
								"always_encrypted": true,
								"account_ids": ["id1", "id2", "id3"],
								"reports": [
									{
										"table": "table1",
										"report_type": "report_1",
										"metrics": ["metric1", "metric2"]
									},
									{
										"table": "table2",
										"report_type": "report_2",
										"metrics": ["metric2", "metric3"]
									}
								]
							}`,
						)

						responseData = tfmock.CreateMapFromJsonString(t, responseJson)
						return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", responseData), nil
					},
				)

				tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connector_id").ThenCall(
					func(req *http.Request) (*http.Response, error) {

						body := tfmock.RequestBodyToJson(t, req)

						// Check the request
						tfmock.AssertEqual(t, len(body), 3)

						tfmock.AssertKeyExistsAndHasValue(t, body, "run_setup_tests", false)

						if config, ok := tfmock.AssertKeyExists(t, body, "config").(map[string]interface{}); ok {
							tfmock.AssertKeyExistsAndHasValue(t, config, "account_ids", nil)
							tfmock.AssertKeyExistsAndHasValue(t, config, "user", "user_name_1")
							tfmock.AssertKeyExistsAndHasValue(t, config, "password", "password_1")
							tfmock.AssertKeyExistsAndHasValue(t, config, "port", float64(2345))
							if reports, ok := tfmock.AssertKeyExists(t, config, "reports").([]interface{}); ok {
								tfmock.AssertEqual(t, len(reports), 1)
							}
						}

						responseJson := createConnectorTestResponseJsonMock(
							"connector_id",
							"group_id",
							"google_ads",
							"adwords_schema",
							"adwords_schema",
							`{
								"user": "user_name_1",
								"password": "******",
								"port": 2345,
								"always_encrypted": false,
								"reports": [
									{
										"table": "table1",
										"report_type": "report_1",
										"metrics": ["metric1", "metric2"]
									}
								]
							}`,
						)

						responseData = tfmock.CreateMapFromJsonString(t, responseJson)
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
					},
				)

				tfmock.MockClient().When(http.MethodPost, "/v1/connections/connector_id/test").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
					},
				)
			},
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				return nil
			},
			Steps: []resource.TestStep{
				step1,
				step2,
			},
		},
	)
}

func testConnectorCreateUpdate(t *testing.T,
	service, destinationSchema,
	configStep1, configStep2,
	schemaNameJson,
	configJsonStep1,
	configJsonStep2 string,
	bodyCheck1, bodyCheck2 func(*testing.T, map[string]interface{}),
	step1Check, step2Check resource.TestCheckFunc) {
	resourceConfigTemplate := `
	resource "fivetran_connector" "test_connector" {
		provider = fivetran-provider

		group_id           = "group_id"
		service            = "%v"
		run_setup_tests    = true
		trust_fingerprints = true
		trust_certificates = true
		
		destination_schema {
			%v
		}
		
		config {
			%v
		}
	}`

	step1 :=
		resource.TestStep{
			Config: fmt.Sprintf(resourceConfigTemplate, service, destinationSchema, configStep1),
		}
	if step1Check != nil {
		step1.Check = step1Check
	}
	step2 :=
		resource.TestStep{
			Config: fmt.Sprintf(resourceConfigTemplate, service, destinationSchema, configStep2),
		}
	if step2Check != nil {
		step2.Check = step2Check
	}
	var responseData map[string]interface{}
	preCheck := func() {
		tfmock.MockClient().Reset()

		//getHandler =
		tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				if responseData == nil {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusNotFound, "NotFound", nil), nil
				}
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
			},
		)

		tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", nil), nil
			},
		)

		tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
			func(req *http.Request) (*http.Response, error) {

				if bodyCheck1 != nil {
					body := tfmock.RequestBodyToJson(t, req)
					bodyCheck1(t, body)
				}

				responseJson := createConnectorTestResponseJsonMock(
					"connector_id",
					"group_id",
					service,
					schemaNameJson,
					schemaNameJson,
					configJsonStep1,
				)

				responseData = tfmock.CreateMapFromJsonString(t, responseJson)
				return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", responseData), nil
			},
		)

		tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {

				if bodyCheck2 != nil {
					body := tfmock.RequestBodyToJson(t, req)
					bodyCheck2(t, body)
				}

				responseJson := createConnectorTestResponseJsonMock(
					"connector_id",
					"group_id",
					service,
					schemaNameJson,
					schemaNameJson,
					configJsonStep2,
				)

				responseData = tfmock.CreateMapFromJsonString(t, responseJson)
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
			},
		)

		tfmock.MockClient().When(http.MethodPost, "/v1/connections/connector_id/test").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
			},
		)
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck:                 preCheck,
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				return nil
			},
			Steps: []resource.TestStep{
				step1,
				step2,
			},
		},
	)
}

func TestConnectorSubFieldsSensitiveMock(t *testing.T) {
	step1 :=
		resource.TestStep{Config: `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id           = "group_id"
			service            = "amplitude"
			run_setup_tests    = true
			trust_fingerprints = true
			trust_certificates = true
		  
			destination_schema {
			  name = "schema_name"
			}
		  
			config {
			  project_credentials {
				project    = "project_name"
				api_key    = "api_key"
				secret_key = "secret_key"
			  }
			}
		  }`,

			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("fivetran_connector.test_connector", "id", "connector_id"),
			),
		}

	var responseData map[string]interface{}

	preCheck := func() {
		tfmock.MockClient().Reset()

		//getHandler =
		tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				if responseData == nil {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusNotFound, "NotFound", nil), nil
				}
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
			},
		)

		tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", nil), nil
			},
		)

		tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				responseJson := createConnectorTestResponseJsonMock(
					"connector_id",
					"group_id",
					"amplitude",
					"schema_name",
					"schema_name",
					`{
						"project_credentials": [
							{
								"project": "project_name",
								"api_key": "******",
								"secret_key": "******"
							}
						]
					}`,
				)

				responseData = tfmock.CreateMapFromJsonString(t, responseJson)
				return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", responseData), nil
			},
		)
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck:                 preCheck,
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				return nil
			},
			Steps: []resource.TestStep{
				step1,
			},
		},
	)
}

func TestConnectorCollectionSensitiveMock(t *testing.T) {
	step1 :=
		resource.TestStep{Config: `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id           = "group_id"
			service            = "github"
			run_setup_tests    = true
			trust_fingerprints = true
			trust_certificates = true
		  
			destination_schema {
			  name = "schema_name"
			}
		  
			config {
			  pats = ["a", "b"]
			}
		  }`,

			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("fivetran_connector.test_connector", "id", "connector_id"),
			),
		}

	var responseData map[string]interface{}

	preCheck := func() {
		tfmock.MockClient().Reset()

		//getHandler =
		tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				if responseData == nil {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusNotFound, "NotFound", nil), nil
				}
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
			},
		)

		tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", nil), nil
			},
		)

		tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				responseJson := createConnectorTestResponseJsonMock(
					"connector_id",
					"group_id",
					"github",
					"schema_name",
					"schema_name",
					`{
						"pats": ["******", "******"]
					}`,
				)

				responseData = tfmock.CreateMapFromJsonString(t, responseJson)
				return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", responseData), nil
			},
		)
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck:                 preCheck,
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				return nil
			},
			Steps: []resource.TestStep{
				step1,
			},
		},
	)
}

func TestConnectorNonNullableFieldNotConfiguredMock(t *testing.T) {
	step1 :=
		resource.TestStep{Config: `
	resource "fivetran_connector" "test_connector" {
		provider = fivetran-provider

		group_id           = "group_id"
		service            = "azure_blob_storage"
		run_setup_tests    = true
		trust_fingerprints = true
		trust_certificates = true
	  
		destination_schema {
		  name = "schema_name"
		  table_group_name = "name_of_table_in_snowflake_schema"
		}
	  
		config {
			container_name = "name_of_container"
			pattern = "some_file_pattern"
		}
	  }`,

			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("fivetran_connector.test_connector", "id", "connector_id"),
			),
		}

	var responseData map[string]interface{}

	preCheck := func() {
		tfmock.MockClient().Reset()

		//getHandler =
		tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				if responseData == nil {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusNotFound, "NotFound", nil), nil
				}
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
			},
		)

		tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", nil), nil
			},
		)

		tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				responseJson := createConnectorTestResponseJsonMock(
					"connector_id",
					"group_id",
					"azure_blob_storage",
					"schema_name.name_of_table_in_snowflake_schema",
					"name_of_table_in_snowflake_schema",
					`{
						"container_name": "name_of_container",
						"pattern": "some_file_pattern",
						"json_delivery_mode": "Packed"
					}`,
				)

				responseData = tfmock.CreateMapFromJsonString(t, responseJson)
				return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", responseData), nil
			},
		)
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck:                 preCheck,
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				return nil
			},
			Steps: []resource.TestStep{
				step1,
			},
		},
	)
}

func TestConnectorAuthOnlyFieldInConfigMock(t *testing.T) {
	// `authentication_method` belongs to `auth` for google_play: the API never returns it
	var requestConfig map[string]interface{}
	configTemplate := `
	resource "fivetran_connector" "test_connector" {
		provider = fivetran-provider

		group_id = "group_id"
		service  = "google_play"

		destination_schema {
		  name = "google_play_store"
		}

		config {
			bucket                = "bucket_id"
			authentication_method = "%s"
		}
	  }`

	step1 :=
		resource.TestStep{
			Config: fmt.Sprintf(configTemplate, "FIVETRAN_SERVICE_ACCOUNT"),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("fivetran_connector.test_connector", "id", "connector_id"),
				resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.bucket", "bucket_id"),
				resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.authentication_method", "FIVETRAN_SERVICE_ACCOUNT"),
				func(s *terraform.State) error {
					tfmock.AssertEqual(t, requestConfig["authentication_method"], "FIVETRAN_SERVICE_ACCOUNT")
					return nil
				},
			),
		}

	step2 :=
		resource.TestStep{
			Config: fmt.Sprintf(configTemplate, "CUSTOMER_SERVICE_ACCOUNT"),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.authentication_method", "CUSTOMER_SERVICE_ACCOUNT"),
				func(s *terraform.State) error {
					tfmock.AssertEqual(t, requestConfig["authentication_method"], "CUSTOMER_SERVICE_ACCOUNT")
					return nil
				},
			),
		}

	var responseData map[string]interface{}

	preCheck := func() {
		tfmock.MockClient().Reset()

		tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				if responseData == nil {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusNotFound, "NotFound", nil), nil
				}
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
			},
		)

		tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", nil), nil
			},
		)

		// the API keeps `authentication_method` in the auth section and doesn't return it
		response := func() map[string]interface{} {
			return tfmock.CreateMapFromJsonString(t, createConnectorTestResponseJsonMock(
				"connector_id",
				"group_id",
				"google_play",
				"google_play_store",
				"",
				`{
					"bucket": "bucket_id"
				}`,
			))
		}

		tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				requestConfig = tfmock.RequestBodyToJson(t, req)["config"].(map[string]interface{})
				responseData = response()
				return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", responseData), nil
			},
		)

		tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				requestConfig = tfmock.RequestBodyToJson(t, req)["config"].(map[string]interface{})
				responseData = response()
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
			},
		)
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck:                 preCheck,
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				return nil
			},
			Steps: []resource.TestStep{
				step1,
				step2,
			},
		},
	)
}

func TestConnectorConfigCollectionSubFieldsUpdateMock(t *testing.T) {
	testConnectorCreateUpdate(t,
		"google_ads",
		`name = "schema_name"`,
		`
		reports {
			table = "table1"
			metrics = ["metric1", "metric2"]
		}
		reports {
			table = "table2"
			metrics = ["metric2", "metric3"]
		}
		`,
		`
		reports {
			table = "table1"
			report_type = "Custom"
			metrics = ["metric1", "metric2"]
		}
		reports {
			table = "table2"
			metrics = ["metric2", "metric3"]
		}
		`,
		"schema_name",
		`{
			"reports": [
						{
							"table": "table1",
							"report_type": "Custom",
							"metrics": ["metric1", "metric2"]
						},
						{
							"table": "table2",
							"report_type": "Custom",
							"metrics": ["metric2", "metric3"]
						}
					]
		}`,
		`{
			"reports": [
						{
							"table": "table1",
							"report_type": "Custom",
							"metrics": ["metric1", "metric2"]
						},
						{
							"table": "table2",
							"report_type": "Custom",
							"metrics": ["metric2", "metric3"]
						}
					]
		}`,
		func(t *testing.T, body map[string]interface{}) {
			if config, ok := tfmock.AssertKeyExists(t, body, "config").(map[string]interface{}); ok {
				if reports, ok := tfmock.AssertKeyExists(t, config, "reports").([]interface{}); ok {
					tfmock.AssertEqual(t, len(reports), int(2))
				}
			}
		},
		func(t *testing.T, body map[string]interface{}) {
			if config, ok := tfmock.AssertKeyExists(t, body, "config").(map[string]interface{}); ok {
				if reports, ok := tfmock.AssertKeyExists(t, config, "reports").([]interface{}); ok {
					tfmock.AssertEqual(t, len(reports), int(2))
				}
			}
		},
		resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "id", "connector_id"),
		),
		nil,
	)
}

func TestConnectorConfigCollectionSingleFieldObjectsMock(t *testing.T) {
	testConnectorCreateUpdate(t,
		"reddit_ads",
		`name = "schema_name"`,
		`
		accounts_reddit_ads {
			name = "acc1"
		}
		accounts_reddit_ads {
			name = "acc2"
		}
		`,
		`
		accounts_reddit_ads {
			name = "acc2"
		}
		accounts_reddit_ads {
			name = "acc3"
		}
		`,
		"schema_name",
		`{
			"accounts": [
				{
					"name": "acc1"
				},
				{
					"name": "acc2"
				}
			]
		}`,
		`{
			"accounts": [
				{
					"name": "acc2"
				},
				{
					"name": "acc3"
				}
			]
		}`,
		nil, nil,
		resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "id", "connector_id"),
		),
		nil,
	)
}

func TestConnectorConfigemptyStringToNullConversionMock(t *testing.T) {
	testConnectorCreateUpdate(t,
		"google_play",
		`name = "schema_name"`,
		`
		bucket = ""
		`,
		`
		bucket = "bucket_name"
		`,
		"schema_name",
		`{
		}`,
		`{
			"bucket": "bucket_name"
		}`,
		nil, nil,
		resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "id", "connector_id"),
		),
		nil,
	)
}

func TestConnectorConfigEmptyListConversionMock(t *testing.T) {
	testConnectorCreateUpdate(t,
		"dynamodb",
		`name = "schema_name"`,
		`
		packed_mode_tables = []
		`,
		`
		packed_mode_tables = ["table"]
		`,
		"schema_name",
		`{
		}`,
		`{
			"packed_mode_tables": ["table"]
		}`,
		nil, nil,
		resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "id", "connector_id"),
		),
		nil,
	)
}

func TestResourceConnectorWorkdayServiceMock(t *testing.T) {
	step1 := resource.TestStep{
		Config: `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service = "workday_adaptive"
			data_delay_sensitivity = "NORMAL"
			networking_method = "Directly"
			destination_schema {
			  	name = "workday_adaptive"
			}
			config {
				login = "mail@mail.com"
				password = "password"
				instance_code = "INSTANCE_CODE1"
				reports {
				    table = "table_1"
					version_sync_strategy = "SYNC_SELECT_VERSIONS"
					include_zero_rows = true
					versions = ["2945"]
					accounts  { 
					  id = "3"
					  flag = true 
					}
					accounts { 
					  id = "4"
					  flag = true 
					}
					dimensions = ["3","4"]
				}
			}
		}
		`,
		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdatePostHandler.Interactions, 1)
				tfmock.AssertEqual(t, connectorMockUpdateGetHandler.Interactions, 0)
				tfmock.AssertEqual(t, connectorMockUpdatePatchHandler.Interactions, 0)
				tfmock.AssertNotEmpty(t, connectorMockData)
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "service", "workday_adaptive"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.reports.#", "1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.reports.0.table", "table_1"),
		),
	}

	step2 := resource.TestStep{
		PreConfig: func() {
			connectorMockUpdatePostHandler.Interactions = 0
			connectorMockUpdateGetHandler.Interactions = 0
			connectorMockUpdatePatchHandler.Interactions = 0
		},
		Config: `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service = "workday_adaptive"
			data_delay_sensitivity = "NORMAL"
			networking_method = "Directly"
			destination_schema {
			  	name = "workday_adaptive"
			}
			config {
				login = "mail@mail.com"
				password = "password"
				instance_code = "INSTANCE_CODE1"
				reports {
				    table = "table_1"
					version_sync_strategy = "SYNC_SELECT_VERSIONS"
					include_zero_rows = true
					versions = ["2945"]
					accounts  { 
					  id = "3"
					  flag = true 
					}
					accounts { 
					  id = "4"
					  flag = true 
					}
					accounts  { 
					  id = "5"
					  flag = true 
					}
					dimensions = ["3","4"]
				}
				reports {
				    table = "table_2"
					version_sync_strategy = "SYNC_SELECT_VERSIONS"
					include_zero_rows = true
					versions = ["2945"]
					accounts  { 
					  id = "11"
					  flag = true 
					}
					accounts { 
					  id = "12"
					  flag = true 
					}
					dimensions = ["11"]
				}
			}
		}
		`,

		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdatePostHandler.Interactions, 0)
				tfmock.AssertEqual(t, connectorMockUpdateGetHandler.Interactions, 1)
				tfmock.AssertEqual(t, connectorMockUpdatePatchHandler.Interactions, 1)
				tfmock.AssertNotEmpty(t, connectorMockData)
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "service", "workday_adaptive"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.reports.#", "2"),
		),
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck: func() {
				setupMockClientConnectorResourceWorkday(t)
			},
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorMockUpdateDelete.Interactions, 1)
				tfmock.AssertEmpty(t, connectorMockData)
				return nil
			},

			Steps: []resource.TestStep{
				step1,
				step2,
			},
		},
	)
}

// TestResourceConnectorConfigArrayOfSensitiveStringsMock verifies that a string array config field
// if it's null locally doesn't fail on empty array in the upstream API response
func TestResourceConnectorConfigArrayOfSensitiveStringsMock(t *testing.T) {

	connectorSensitiveArrayStep1Response := `
	{
		"id": "connector_id",
		"group_id": "group_id",
		"service": "github",
		"service_version": 1,
		"schema": "some_schema",
		"paused": true,
		"pause_after_trial": true,
		"connected_by": "user_id",
		"created_at": "2022-01-01T11:22:33.012345Z",
		"succeeded_at": null,
		"failed_at": null,
		"sync_frequency": 5,
		"schedule_type": "auto",
		"networking_method": "Directly",
		"status": {
			"setup_state": "incomplete",
			"sync_state": "paused",
			"update_state": "on_schedule",
			"is_historical_sync": true,
			"tasks": [],
			"warnings": []
		},
		"config": {
			"auth_mode": "PersonalAccessToken",
			"pats": ["**********"],
			"use_webhooks": false
		}
	}
	`

	// pats is now empty array after switching to JWT
	connectorSensitiveArrayStep2Response := `
	{
		"id": "connector_id",
		"group_id": "group_id",
		"service": "github",
		"service_version": 1,
		"schema": "some_schema",
		"paused": true,
		"pause_after_trial": true,
		"connected_by": "user_id",
		"created_at": "2022-01-01T11:22:33.012345Z",
		"succeeded_at": null,
		"failed_at": null,
		"sync_frequency": 5,
		"schedule_type": "auto",
		"networking_method": "Directly",
		"status": {
			"setup_state": "incomplete",
			"sync_state": "paused",
			"update_state": "on_schedule",
			"is_historical_sync": true,
			"tasks": [],
			"warnings": []
		},
		"config": {
			"auth_mode": "JWT",
			"client_id": "client_id1",
			"private_key": "**********",
			"pats": ["********"],
			"use_webhooks": false
		}
	}
	`
	var (
		connectorSensitiveArrayMockPostHandler   *mock.Handler
		connectorSensitiveArrayMockPatchHandler  *mock.Handler
		connectorSensitiveArrayMockDeleteHandler *mock.Handler
		connectorSensitiveArrayMockData          map[string]interface{}
	)

	step1 := resource.TestStep{
		Config: `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service  = "github"

			destination_schema {
				name = "some_schema"
			}

			trust_certificates = false
			trust_fingerprints = false
			run_setup_tests    = false

			networking_method = "Directly"

			config {
				auth_mode    = "PersonalAccessToken"
				pats         = ["pat1"]
				use_webhooks = "false"
			}
		}
		`,
		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorSensitiveArrayMockPostHandler.Interactions, 1)
				tfmock.AssertNotEmpty(t, connectorSensitiveArrayMockData)
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.auth_mode", "PersonalAccessToken"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.pats.#", "1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.pats.0", "pat1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.use_webhooks", "false"),
		),
	}

	step2 := resource.TestStep{
		Config: `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service  = "github"

			destination_schema {
				name = "some_schema"
			}

			trust_certificates = false
			trust_fingerprints = false
			run_setup_tests    = false

			networking_method = "Directly"

			config {
				auth_mode   = "JWT"
				client_id   = "client_id1"
				private_key = "private_key1"
			}
		}
		`,
		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorSensitiveArrayMockPatchHandler.Interactions, 1)
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.auth_mode", "JWT"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.client_id", "client_id1"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.private_key", "private_key1"),
			resource.TestCheckNoResourceAttr("fivetran_connector.test_connector", "config.pats"),
			resource.TestCheckNoResourceAttr("fivetran_connector.test_connector", "config.pats.#"),
		),
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck: func() {
				tfmock.MockClient().Reset()
				tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorSensitiveArrayMockData), nil
					},
				)
				connectorSensitiveArrayMockPostHandler = tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						connectorSensitiveArrayMockData = tfmock.CreateMapFromJsonString(t, connectorSensitiveArrayStep1Response)
						return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", connectorSensitiveArrayMockData), nil
					},
				)
				connectorSensitiveArrayMockPatchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connector_id").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						connectorSensitiveArrayMockData = tfmock.CreateMapFromJsonString(t, connectorSensitiveArrayStep2Response)
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorSensitiveArrayMockData), nil
					},
				)
				connectorSensitiveArrayMockDeleteHandler = tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connector_id").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						connectorSensitiveArrayMockData = nil
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectorSensitiveArrayMockData), nil
					},
				)
			},
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				tfmock.AssertEqual(t, connectorSensitiveArrayMockDeleteHandler.Interactions, 1)
				tfmock.AssertEmpty(t, connectorSensitiveArrayMockData)
				return nil
			},
			Steps: []resource.TestStep{
				step1,
				step2,
			},
		},
	)
}

// Reproduces https://github.com/fivetran/terraform-provider-fivetran/issues/635:
// Facebook Ads started returning a new `attribution_windows` field inside
// `custom_tables` that isn't present in the user's existing configuration.
// Since this field is Optional (not Computed), the plan for an unconfigured
// value is null, but the upstream response returns real data for it, which
// used to make the provider return a value instead of null, causing
// "Provider produced inconsistent result after apply".
func TestResourceConnectorFacebookAdsAttributionWindowsDriftMock(t *testing.T) {
	facebookAdsAttributionWindowsDriftResponse := `
	{
		"id": "connector_id",
		"group_id": "group_id",
		"service": "facebook_ads",
		"service_version": 0,
		"schema": "facebook_ads",
		"paused": true,
		"pause_after_trial": true,
		"connected_by": "user_id",
		"created_at": "2022-01-01T11:22:33.012345Z",
		"succeeded_at": null,
		"failed_at": null,
		"sync_frequency": 360,
		"schedule_type": "auto",
		"data_delay_threshold": 0,
		"data_delay_sensitivity": "NORMAL",
		"networking_method": "Directly",
		"status": {
			"setup_state": "connected",
			"sync_state": "paused",
			"update_state": "on_schedule",
			"is_historical_sync": true,
			"tasks": [],
			"warnings": []
		},
		"config": {
			"sync_mode": "AllAccounts",
			"custom_tables": [
				{
					"config_type": "Custom",
					"table_name": "custom_report1",
					"action_breakdowns": ["action_type"],
					"fields": [
						"actions",
						"ad_click_actions",
						"ad_id",
						"ad_impression_actions",
						"ad_name",
						"adset_id",
						"adset_name",
						"campaign_id",
						"campaign_name",
						"clicks",
						"cost_per_ad_click",
						"cost_per_unique_click",
						"cpc",
						"frequency",
						"impressions",
						"spend"
					],
					"aggregation": "Day",
					"level": "ad",
					"action_report_time": "impression",
					"view_attribution_window": "DAY_1",
					"click_attribution_window": "DAY_7",
					"engaged_view_attribution_window": "NONE",
					"attribution_windows": ["INCREMENTALITY", "VIEW_1D"],
					"use_unified_attribution_setting": true
				}
			],
			"sync_metadata": true,
			"timeframe_months": "ALL_TIME"
		}
	}
	`
	tfConfigOriginal := `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id           = "group_id"
			service            = "facebook_ads"
			run_setup_tests    = true
			trust_fingerprints = true
			trust_certificates = true

			destination_schema {
				name = "facebook_ads"
			}

			config {
				sync_mode        = "AllAccounts"
				sync_metadata    = true
				timeframe_months = "ALL_TIME"

				custom_tables {
					config_type        = "Custom"
					table_name         = "custom_report1"
					action_breakdowns  = ["action_type"]
					fields = [
						"actions",
						"ad_click_actions",
						"ad_id",
						"ad_impression_actions",
						"ad_name",
						"adset_id",
						"adset_name",
						"campaign_id",
						"campaign_name",
						"clicks",
						"cost_per_ad_click",
						"cost_per_unique_click",
						"cpc",
						"frequency",
						"impressions",
						"spend",
					]
					aggregation                     = "Day"
					level                            = "ad"
					action_report_time               = "impression"
					view_attribution_window          = "DAY_1"
					click_attribution_window         = "DAY_7"
					engaged_view_attribution_window  = "NONE"
					use_unified_attribution_setting  = true
				}
			}
		}
		`
	patchResponse := `
	{
		"id": "connector_id",
		"group_id": "group_id",
		"service": "facebook_ads",
		"service_version": 0,
		"schema": "facebook_ads",
		"paused": true,
		"pause_after_trial": true,
		"connected_by": "user_id",
		"created_at": "2022-01-01T11:22:33.012345Z",
		"succeeded_at": null,
		"failed_at": null,
		"sync_frequency": 360,
		"schedule_type": "auto",
		"data_delay_threshold": 0,
		"data_delay_sensitivity": "NORMAL",
		"networking_method": "Directly",
		"status": {
			"setup_state": "connected",
			"sync_state": "paused",
			"update_state": "on_schedule",
			"is_historical_sync": true,
			"tasks": [],
			"warnings": []
		},
		"config": {
			"sync_mode": "AllAccounts",
			"custom_tables": [
				{
					"config_type": "Custom",
					"table_name": "custom_report1",
					"action_breakdowns": ["action_type"],
					"fields": [
						"actions",
						"ad_click_actions",
						"ad_id",
						"ad_impression_actions",
						"ad_name",
						"adset_id",
						"adset_name",
						"campaign_id",
						"campaign_name",
						"clicks",
						"cost_per_ad_click",
						"cost_per_unique_click",
						"frequency",
						"impressions",
						"spend"
					],
					"aggregation": "Day",
					"level": "ad",
					"action_report_time": "impression",
					"view_attribution_window": "DAY_1",
					"click_attribution_window": "DAY_7",
					"engaged_view_attribution_window": "NONE",
					"attribution_windows": ["INCREMENTALITY", "VIEW_1D"],
					"use_unified_attribution_setting": true
				}
			],
			"sync_metadata": true,
			"timeframe_months": "ALL_TIME"
		}
	}
	`
	tfConfigUpdated := `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id           = "group_id"
			service            = "facebook_ads"
			run_setup_tests    = true
			trust_fingerprints = true
			trust_certificates = true

			destination_schema {
				name = "facebook_ads"
			}

			config {
				sync_mode        = "AllAccounts"
				sync_metadata    = true
				timeframe_months = "ALL_TIME"

				custom_tables {
					config_type        = "Custom"
					table_name         = "custom_report1"
					action_breakdowns  = ["action_type"]
					fields = [
						"actions",
						"ad_click_actions",
						"ad_id",
						"ad_impression_actions",
						"ad_name",
						"adset_id",
						"adset_name",
						"campaign_id",
						"campaign_name",
						"clicks",
						"cost_per_ad_click",
						"cost_per_unique_click",
						"frequency",
						"impressions",
						"spend",
					]
					aggregation                     = "Day"
					level                            = "ad"
					action_report_time               = "impression"
					view_attribution_window          = "DAY_1"
					click_attribution_window         = "DAY_7"
					engaged_view_attribution_window  = "NONE"
					use_unified_attribution_setting  = true
				}
			}
		}
		`

	var (
		facebookAdsDriftMockPostHandler   *mock.Handler
		facebookAdsDriftMockPatchHandler  *mock.Handler
		facebookAdsDriftMockDeleteHandler *mock.Handler
		facebookAdsDriftMockData          map[string]interface{}
	)

	// The resource config intentionally omits `attribution_windows` from
	// `custom_tables`, mirroring a configuration that worked before Facebook
	// Ads started returning this field from the API.
	step1 := resource.TestStep{
		Config: tfConfigOriginal,
		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, facebookAdsDriftMockPostHandler.Interactions, 1)
				tfmock.AssertEqual(t, facebookAdsDriftMockPatchHandler.Interactions, 0)
				tfmock.AssertNotEmpty(t, facebookAdsDriftMockData)
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "id", "connector_id"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.custom_tables.0.table_name", "custom_report1"),
			resource.TestCheckNoResourceAttr("fivetran_connector.test_connector", "config.custom_tables.0.attribution_windows"),
		),
	}

	step2 := resource.TestStep{
		PreConfig: func() {
			facebookAdsDriftMockPostHandler.Interactions = 0
			facebookAdsDriftMockPatchHandler.Interactions = 0
		},
		Config:             tfConfigOriginal,
		PlanOnly:           true,
		ExpectNonEmptyPlan: false,
		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, facebookAdsDriftMockPostHandler.Interactions, 0)
				tfmock.AssertEqual(t, facebookAdsDriftMockPatchHandler.Interactions, 0)
				tfmock.AssertNotEmpty(t, facebookAdsDriftMockData)
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "id", "connector_id"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.custom_tables.0.table_name", "custom_report1"),
			resource.TestCheckNoResourceAttr("fivetran_connector.test_connector", "config.custom_tables.0.attribution_windows"),
		),
	}

	step3 := resource.TestStep{
		PreConfig: func() {
			facebookAdsDriftMockPostHandler.Interactions = 0
			facebookAdsDriftMockPatchHandler.Interactions = 0
		},
		Config: tfConfigUpdated,
		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, facebookAdsDriftMockPostHandler.Interactions, 0)
				tfmock.AssertEqual(t, facebookAdsDriftMockPatchHandler.Interactions, 1)
				tfmock.AssertNotEmpty(t, facebookAdsDriftMockData)
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "id", "connector_id"),
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "config.custom_tables.0.table_name", "custom_report1"),
			resource.TestCheckNoResourceAttr("fivetran_connector.test_connector", "config.custom_tables.0.attribution_windows"),
		),
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck: func() {
				tfmock.MockClient().Reset()
				tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", facebookAdsDriftMockData), nil
					},
				)
				facebookAdsDriftMockPostHandler = tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						facebookAdsDriftMockData = tfmock.CreateMapFromJsonString(t, facebookAdsAttributionWindowsDriftResponse)
						return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", facebookAdsDriftMockData), nil
					},
				)
				facebookAdsDriftMockPatchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connector_id").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						facebookAdsDriftMockData = tfmock.CreateMapFromJsonString(t, patchResponse)
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", facebookAdsDriftMockData), nil
					},
				)
				facebookAdsDriftMockDeleteHandler = tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connector_id").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						facebookAdsDriftMockData = nil
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", facebookAdsDriftMockData), nil
					},
				)
				tfmock.MockClient().When(http.MethodPost, "/v1/connections/connector_id/test").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", facebookAdsDriftMockData), nil
					},
				)
			},
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				tfmock.AssertEqual(t, facebookAdsDriftMockDeleteHandler.Interactions, 1)
				tfmock.AssertEmpty(t, facebookAdsDriftMockData)
				return nil
			},
			Steps: []resource.TestStep{
				step1,
				step2,
				step3,
			},
		},
	)
}

// Upstream starts returning `data_checks: false` for a connector that was created without `data_checks`:
// the provider must not produce drift (no PATCH) and must keep `data_checks` absent in state.
func TestResourceConnectorDataChecksAppearedUpstreamMock(t *testing.T) {
	responseTemplate := `
	{
		"id": "connector_id",
		"group_id": "group_id",
		"service": "postgres",
		"service_version": 1,
		"schema": "postgres",
		"paused": true,
		"pause_after_trial": true,
		"connected_by": "user_id",
		"created_at": "2022-01-01T11:22:33.012345Z",
		"succeeded_at": null,
		"failed_at": null,
		"sync_frequency": 5,
		"schedule_type": "auto",
		"networking_method": "Directly",
		"data_delay_sensitivity": "NORMAL",
		"data_delay_threshold": 0,

		%v

		"status": {
			"setup_state": "incomplete",
			"sync_state": "paused",
			"update_state": "on_schedule",
			"is_historical_sync": true,
			"tasks": [],
			"warnings": []
		},
		"config": {
			"user": "user",
			"password": "******"
		}
	}
	`
	responseWithoutDataChecks := fmt.Sprintf(responseTemplate, "")
	responseWithDataChecksFalse := fmt.Sprintf(responseTemplate, `"data_checks": false,`)

	tfConfig := `
		resource "fivetran_connector" "test_connector" {
			provider = fivetran-provider

			group_id = "group_id"
			service  = "postgres"

			data_delay_sensitivity = "NORMAL"
			data_delay_threshold   = 0

			destination_schema {
				prefix = "postgres"
			}

			trust_certificates = false
			trust_fingerprints = false
			run_setup_tests    = false

			config {
				user     = "user"
				password = "password"
			}
		}
		`

	var (
		dataChecksMockPostHandler   *mock.Handler
		dataChecksMockPatchHandler  *mock.Handler
		dataChecksMockDeleteHandler *mock.Handler
		dataChecksMockData          map[string]interface{}
	)

	step1 := resource.TestStep{
		Config: tfConfig,
		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, dataChecksMockPostHandler.Interactions, 1)
				tfmock.AssertEqual(t, dataChecksMockPatchHandler.Interactions, 0)
				tfmock.AssertNotEmpty(t, dataChecksMockData)
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "id", "connector_id"),
			resource.TestCheckNoResourceAttr("fivetran_connector.test_connector", "data_checks"),
		),
	}

	step2 := resource.TestStep{
		PreConfig: func() {
			dataChecksMockPostHandler.Interactions = 0
			dataChecksMockPatchHandler.Interactions = 0
			dataChecksMockData = tfmock.CreateMapFromJsonString(t, responseWithDataChecksFalse)
		},
		Config: tfConfig,
		Check: resource.ComposeAggregateTestCheckFunc(
			func(s *terraform.State) error {
				tfmock.AssertEqual(t, dataChecksMockPostHandler.Interactions, 0)
				tfmock.AssertEqual(t, dataChecksMockPatchHandler.Interactions, 0)
				tfmock.AssertNotEmpty(t, dataChecksMockData)
				return nil
			},
			resource.TestCheckResourceAttr("fivetran_connector.test_connector", "id", "connector_id"),
			resource.TestCheckNoResourceAttr("fivetran_connector.test_connector", "data_checks"),
		),
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck: func() {
				tfmock.MockClient().Reset()
				dataChecksMockData = nil
				tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", dataChecksMockData), nil
					},
				)
				dataChecksMockPostHandler = tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						_, ok := tfmock.RequestBodyToJson(t, req)["data_checks"]
						tfmock.AssertEqual(t, ok, false)
						dataChecksMockData = tfmock.CreateMapFromJsonString(t, responseWithoutDataChecks)
						return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", dataChecksMockData), nil
					},
				)
				dataChecksMockPatchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connector_id").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", dataChecksMockData), nil
					},
				)
				dataChecksMockDeleteHandler = tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connector_id").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						dataChecksMockData = nil
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", dataChecksMockData), nil
					},
				)
			},
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				tfmock.AssertEqual(t, dataChecksMockDeleteHandler.Interactions, 1)
				tfmock.AssertEmpty(t, dataChecksMockData)
				return nil
			},
			Steps: []resource.TestStep{
				step1,
				step2,
			},
		},
	)
}
