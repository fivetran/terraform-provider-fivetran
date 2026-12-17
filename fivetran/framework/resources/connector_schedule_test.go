package resources_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/fivetran/go-fivetran/tests/mock"
	tfmock "github.com/fivetran/terraform-provider-fivetran/fivetran/tests/mock"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestResourceConnectorScheduleMock(t *testing.T) {
	var patchHandler *mock.Handler

	scheduleState := map[string]interface{}{
		"daily_sync_time":   nil,
		"schedule_type":     "auto",
		"paused":            true,
		"pause_after_trial": true,
		"sync_frequency":    float64(360),
	}

	getOrPanic := func(ss map[string]interface{}, key string) interface{} {
		value, ok := ss[key]
		if !ok {
			panic(fmt.Sprintf("Test map value %v is missing", key))
		}
		return value
	}

	createResponse := func(ss map[string]interface{}) string {
		syncFrequency := getOrPanic(ss, "sync_frequency").(float64)
		dailySyncTime := getOrPanic(ss, "daily_sync_time")
		paused := getOrPanic(ss, "paused").(bool)
		pauseAfterTrial := getOrPanic(ss, "pause_after_trial").(bool)
		scheduleType := getOrPanic(ss, "schedule_type").(string)
		connectorResponseTemplate := `
		{
			"id": "connector_id",
			"group_id": "group_id",
			"service": "service_type",
			"service_version": 0,
			"schema": "schema_name",
			"connected_by": "user_id",
			"created_at": "2020-03-11T15:03:55.743708Z",
			"succeeded_at": "2020-03-17T12:31:40.870504Z",
			"failed_at": "2021-01-15T10:55:00.056497Z",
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
			"config": {
				"user": "user_name",
				"password": "******"
			},
			%v 
			"data_delay_sensitivity": "NORMAL",
			"data_delay_threshold": 0,
			"paused": %v,
			"pause_after_trial": %v,
			"sync_frequency": %v,
			"schedule_type": "%v"
		}
		`
		dailySyncTimeElem := ""
		if syncFrequency == float64(1440) && dailySyncTime != nil {
			dailySyncTimeElem = fmt.Sprintf(`"daily_sync_time": "%v",`, dailySyncTime)
		}
		return fmt.Sprintf(
			connectorResponseTemplate,
			dailySyncTimeElem,
			paused,
			pauseAfterTrial,
			syncFrequency,
			scheduleType,
		)
	}

	var responseData map[string]interface{}

	preCheckFunc := func() {
		tfmock.MockClient().Reset()
		tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				responseData = tfmock.CreateMapFromJsonString(t, createResponse(scheduleState))
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
			},
		)

		patchHandler =
			tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connector_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					body := tfmock.RequestBodyToJson(t, req)

					for k, v := range body {
						if _, ok := scheduleState[k]; ok {
							scheduleState[k] = v
						}
					}

					responseString := createResponse(scheduleState)
					responseData = tfmock.CreateMapFromJsonString(t, responseString)
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
				},
			)
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck:                 preCheckFunc,
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				return nil
			},
			Steps: []resource.TestStep{
				{
					Config: `
					resource "fivetran_connector_schedule" "test_connector_schedule" {
						provider = fivetran-provider
						connector_id = "connector_id"
						sync_frequency = 360
						schedule_type = "auto"
						daily_sync_time = "12:00"
						paused = true
						pause_after_trial = true
					}`,

					Check: resource.ComposeAggregateTestCheckFunc(
						func(s *terraform.State) error {
							tfmock.AssertEqual(t, patchHandler.Interactions, 1)
							return nil
						},
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "id", "connector_id"),
					),
				},
				{
					Config: `
					resource "fivetran_connector_schedule" "test_connector_schedule" {
						provider = fivetran-provider
						connector_id = "connector_id"
						sync_frequency = 1440
						schedule_type = "auto"
						daily_sync_time = "12:00"
						paused = true
						pause_after_trial = true
					}`,

					Check: resource.ComposeAggregateTestCheckFunc(
						func(s *terraform.State) error {
							tfmock.AssertEqual(t, patchHandler.Interactions, 2)
							return nil
						},
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "id", "connector_id"),
					),
				},
				{
					Config: `
					resource "fivetran_connector_schedule" "test_connector_schedule" {
						provider = fivetran-provider
						connector_id = "connector_id"
						sync_frequency = 60
						schedule_type = "auto"
						daily_sync_time = "12:00"
						paused = true
						pause_after_trial = true
					}`,

					Check: resource.ComposeAggregateTestCheckFunc(
						func(s *terraform.State) error {
							tfmock.AssertEqual(t, patchHandler.Interactions, 3)
							return nil
						},
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "id", "connector_id"),
					),
				},
				{
					Config: `
					resource "fivetran_connector_schedule" "test_connector_schedule" {
						provider = fivetran-provider
						connector_id = "connector_id"
						sync_frequency = 60
						schedule_type = "auto"
						paused = true
						pause_after_trial = true
					}`,

					Check: resource.ComposeAggregateTestCheckFunc(
						func(s *terraform.State) error {
							tfmock.AssertEqual(t, patchHandler.Interactions, 3)
							return nil
						},
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "id", "connector_id"),
					),
				},
				{
					Config: `
					resource "fivetran_connector_schedule" "test_connector_schedule" {
						provider = fivetran-provider
						connector_id = "connector_id"
						sync_frequency = 1440
						schedule_type = "auto"
						daily_sync_time = "15:00"
						paused = true
						pause_after_trial = true
					}`,

					Check: resource.ComposeAggregateTestCheckFunc(
						func(s *terraform.State) error {
							tfmock.AssertEqual(t, patchHandler.Interactions, 4)
							return nil
						},
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "id", "connector_id"),
					),
				},
			},
		},
	)
}

func TestResourceConnectorScheduleContinuousSyncMock(t *testing.T) {
	const name = "fivetran_connector_schedule.test_connector_schedule"

	var storedFrequency int
	var storedDailySyncTime string
	var storedPaused bool
	var patchBodies []map[string]interface{}
	var patchHandler *mock.Handler

	config := func(frequency, dailySyncTime, paused string) string {
		fields := `
			connector_id = "connector_id"
			sync_frequency = "` + frequency + `"
			schedule_type = "auto"
			paused = "` + paused + `"
			pause_after_trial = "false"`
		if dailySyncTime != "" {
			fields += `
			daily_sync_time = "` + dailySyncTime + `"`
		}
		return `resource "fivetran_connector_schedule" "test_connector_schedule" {
			provider = fivetran-provider` + fields + `
		}`
	}
	connectionResponse := func() map[string]interface{} {
		response := map[string]interface{}{
			"id":              "connector_id",
			"group_id":        "group_id",
			"service":         "service_type",
			"service_version": 0,
			"schema":          "schema_name",
			"status": map[string]interface{}{
				"setup_state":        "connected",
				"schema_status":      "ready",
				"sync_state":         "scheduled",
				"update_state":       "on_schedule",
				"is_historical_sync": false,
				"tasks":              []interface{}{},
				"warnings":           []interface{}{},
			},
			"config":                 map[string]interface{}{},
			"data_delay_sensitivity": "NORMAL",
			"data_delay_threshold":   0,
			"paused":                 storedPaused,
			"pause_after_trial":      false,
			"sync_frequency":         storedFrequency,
			"schedule_type":          "auto",
		}
		if storedFrequency == 1440 {
			response["daily_sync_time"] = storedDailySyncTime
		}
		return response
	}
	assertRequestFrequency := func(body map[string]interface{}, expected float64) {
		value, ok := body["sync_frequency"]
		if !ok {
			t.Errorf("request body %v is missing sync_frequency", body)
			return
		}
		frequency, ok := value.(float64)
		if !ok {
			t.Errorf("sync_frequency has type %T, want JSON number", value)
			return
		}
		if frequency != expected {
			t.Errorf("sync_frequency = %v, want %v", frequency, expected)
		}
	}
	preCheck := func() {
		tfmock.MockClient().Reset()
		storedFrequency = 60
		storedDailySyncTime = ""
		storedPaused = false
		patchBodies = nil
		tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionResponse()), nil
			},
		)
		patchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				body := tfmock.RequestBodyToJson(t, req)
				patchBodies = append(patchBodies, body)
				if value, ok := body["sync_frequency"]; ok {
					frequency, isNumber := value.(float64)
					if !isNumber {
						t.Errorf("sync_frequency has type %T, want JSON number", value)
					} else {
						storedFrequency = int(frequency)
					}
				}
				if value, ok := body["daily_sync_time"]; ok {
					storedDailySyncTime = value.(string)
				}
				if storedFrequency != 1440 {
					storedDailySyncTime = ""
				}
				if paused, ok := body["paused"]; ok {
					storedPaused = paused.(bool)
				}
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionResponse()), nil
			},
		)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 preCheck,
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("1440", "12:00", "false"),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, patchHandler.Interactions, 1)
						assertRequestFrequency(patchBodies[0], 1440)
						return nil
					},
					resource.TestCheckResourceAttr(name, "id", "connector_id"),
					resource.TestCheckResourceAttr(name, "sync_frequency", "1440"),
					resource.TestCheckResourceAttr(name, "daily_sync_time", "12:00"),
				),
			},
			{
				Config: config("0", "", "false"),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, patchHandler.Interactions, 2)
						assertRequestFrequency(patchBodies[1], 0)
						tfmock.AssertKeyDoesNotExist(t, patchBodies[1], "daily_sync_time")
						return nil
					},
					resource.TestCheckResourceAttr(name, "id", "connector_id"),
					resource.TestCheckResourceAttr(name, "sync_frequency", "0"),
					resource.TestCheckNoResourceAttr(name, "daily_sync_time"),
				),
			},
			{
				Config: config("60", "", "false"),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, patchHandler.Interactions, 3)
						assertRequestFrequency(patchBodies[2], 60)
						return nil
					},
					resource.TestCheckResourceAttr(name, "id", "connector_id"),
					resource.TestCheckResourceAttr(name, "sync_frequency", "60"),
				),
			},
			{
				Config: config("0", "", "false"),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, patchHandler.Interactions, 4)
						assertRequestFrequency(patchBodies[3], 0)
						return nil
					},
					resource.TestCheckResourceAttr(name, "id", "connector_id"),
					resource.TestCheckResourceAttr(name, "sync_frequency", "0"),
				),
			},
			{
				Config:   config("0", "", "false"),
				PlanOnly: true,
			},
			{
				Config: config("0", "", "true"),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, patchHandler.Interactions, 5)
						tfmock.AssertKeyDoesNotExist(t, patchBodies[4], "sync_frequency")
						return nil
					},
					resource.TestCheckResourceAttr(name, "sync_frequency", "0"),
				),
			},
		},
	})
}

func TestResourceConnectorScheduleContinuousSyncValidation(t *testing.T) {
	config := func(schedule, frequency, dailySyncTime string) string {
		fields := `connector_id = "connector_id"
			sync_frequency = "` + frequency + `"
			schedule_type = "auto"`
		if dailySyncTime != "" {
			fields += `
			daily_sync_time = "` + dailySyncTime + `"`
		}
		if schedule != "" {
			fields += `
			schedule {
				schedule_type = "INTERVAL"
				interval = 60
			}`
		}
		return `resource "fivetran_connector_schedule" "test_connector_schedule" {
			provider = fivetran-provider
			` + fields + `
		}`
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tfmock.MockClient().Reset() },
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config("schedule", "0", ""), PlanOnly: true, ExpectError: regexp.MustCompile(`(?s)sync_frequency.*schedule`)},
			{Config: config("", "0", "12:00"), PlanOnly: true, ExpectError: regexp.MustCompile(`(?s)sync_frequency.*daily_sync_time`)},
			{Config: strings.Replace(config("", "0", ""), `schedule_type = "auto"`, `schedule_type = "manual"`, 1), PlanOnly: true, ExpectError: regexp.MustCompile(`(?s)sync_frequency.*requires schedule_type = "auto"`)},
			{Config: config("", "-1", ""), PlanOnly: true, ExpectError: regexp.MustCompile(`(?s)sync_frequency.*one of`)},
			{Config: config("", "7", ""), PlanOnly: true, ExpectError: regexp.MustCompile(`(?s)sync_frequency.*one of`)},
		},
	})
}

func TestResourceConnectorScheduleRejectsContinuousSyncWithStoredManualTypeMock(t *testing.T) {
	var storedScheduleType string
	var storedFrequency interface{}
	var patchBodies []map[string]interface{}
	var patchHandler *mock.Handler

	connectionResponse := func() map[string]interface{} {
		return map[string]interface{}{
			"id":              "connector_id",
			"group_id":        "group_id",
			"service":         "service_type",
			"service_version": 1,
			"schema":          "schema_name",
			"status": map[string]interface{}{
				"setup_state":        "connected",
				"schema_status":      "ready",
				"sync_state":         "scheduled",
				"update_state":       "on_schedule",
				"is_historical_sync": false,
				"tasks":              []interface{}{},
				"warnings":           []interface{}{},
			},
			"config":                 map[string]interface{}{},
			"data_delay_sensitivity": "NORMAL",
			"data_delay_threshold":   0,
			"paused":                 false,
			"pause_after_trial":      false,
			"sync_frequency":         storedFrequency,
			"schedule_type":          storedScheduleType,
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tfmock.MockClient().Reset()
			storedScheduleType = "manual"
			storedFrequency = nil
			patchBodies = nil
			tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionResponse()), nil
				},
			)
			patchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connector_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					body := tfmock.RequestBodyToJson(t, req)
					patchBodies = append(patchBodies, body)
					if frequency, ok := body["sync_frequency"]; ok && frequency == float64(0) {
						t.Errorf("unexpected continuous-sync PATCH for a manual schedule: %v", body)
					}
					if scheduleType, ok := body["schedule_type"].(string); ok {
						storedScheduleType = scheduleType
					}
					if frequency, ok := body["sync_frequency"]; ok {
						storedFrequency = frequency
					}
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionResponse()), nil
				},
			)
		},
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `resource "fivetran_connector_schedule" "test_connector_schedule" {
					provider = fivetran-provider
					connector_id = "connector_id"
					schedule_type = "manual"
				}`,
				Check: func(s *terraform.State) error {
					tfmock.AssertEqual(t, patchHandler.Interactions, 1)
					return nil
				},
			},
			{
				Config: `resource "fivetran_connector_schedule" "test_connector_schedule" {
					provider = fivetran-provider
					connector_id = "connector_id"
					sync_frequency = "0"
				}`,
				ExpectError: regexp.MustCompile(`Continuous Sync Requires Automatic Scheduling`),
			},
		},
	})
}

func TestResourceConnectorScheduleOptionalFrequencyDoesNotSendZeroMock(t *testing.T) {
	const name = "fivetran_connector_schedule.test_connector_schedule"

	var storedPaused bool
	var patchBodies []map[string]interface{}
	var patchHandler *mock.Handler

	config := func(includeNullFrequency bool, paused string) string {
		fields := `connector_id = "connector_id"
			schedule_type = "auto"
			paused = "` + paused + `"`
		if includeNullFrequency {
			fields += `
			sync_frequency = null`
		}
		return `resource "fivetran_connector_schedule" "test_connector_schedule" {
			provider = fivetran-provider
			` + fields + `
		}`
	}
	connectionResponse := func() map[string]interface{} {
		return map[string]interface{}{
			"id":              "connector_id",
			"group_id":        "group_id",
			"service":         "service_type",
			"service_version": 1,
			"schema":          "schema_name",
			"status": map[string]interface{}{
				"setup_state":        "connected",
				"schema_status":      "ready",
				"sync_state":         "scheduled",
				"update_state":       "on_schedule",
				"is_historical_sync": false,
				"tasks":              []interface{}{},
				"warnings":           []interface{}{},
			},
			"config":                 map[string]interface{}{},
			"data_delay_sensitivity": "NORMAL",
			"data_delay_threshold":   0,
			"paused":                 storedPaused,
			"pause_after_trial":      false,
			"sync_frequency":         60,
			"schedule_type":          "auto",
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tfmock.MockClient().Reset()
			storedPaused = false
			patchBodies = nil
			tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionResponse()), nil
				},
			)
			patchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connector_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					body := tfmock.RequestBodyToJson(t, req)
					patchBodies = append(patchBodies, body)
					if paused, ok := body["paused"].(bool); ok {
						storedPaused = paused
					}
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionResponse()), nil
				},
			)
		},
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		CheckDestroy: func(s *terraform.State) error {
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: config(true, "true"),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, patchHandler.Interactions, 1)
						tfmock.AssertKeyDoesNotExist(t, patchBodies[0], "sync_frequency")
						return nil
					},
					resource.TestCheckResourceAttr(name, "sync_frequency", "60"),
				),
			},
			{
				Config: config(false, "false"),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, patchHandler.Interactions, 2)
						tfmock.AssertKeyDoesNotExist(t, patchBodies[1], "sync_frequency")
						return nil
					},
					resource.TestCheckResourceAttr(name, "sync_frequency", "60"),
				),
			},
			{Config: config(false, "false"), PlanOnly: true},
		},
	})
}

func TestResourceConnectorScheduleCreateChecksStoredScheduleTypeForContinuousSync(t *testing.T) {
	tests := []struct {
		name                 string
		identity             string
		frequency            string
		wantFrequency        float64
		configuredType       string
		storedType           string
		lookupError          bool
		omitStoredType       bool
		wantError            string
		wantOrder            []string
		wantListInteractions int
	}{
		{
			name:       "manual by id is rejected before patch",
			identity:   `connector_id = "connector_id"`,
			storedType: "manual",
			wantError:  "Continuous Sync Requires Automatic Scheduling",
			wantOrder:  []string{"GET"},
		},
		{
			name:                 "automatic by group and name is allowed",
			identity:             "group_id = \"group_id\"\n\t\t\tconnector_name = \"schema_name\"",
			storedType:           "auto",
			wantOrder:            []string{"GET", "PATCH"},
			wantListInteractions: 1,
		},
		{
			name:          "positive frequency does not need a preflight lookup",
			identity:      `connector_id = "connector_id"`,
			frequency:     "60",
			wantFrequency: 60,
			storedType:    "auto",
			wantOrder:     []string{"PATCH"},
		},
		{
			name:           "explicit auto switches existing manual connection",
			identity:       `connector_id = "connector_id"`,
			configuredType: `schedule_type = "auto"`,
			storedType:     "manual",
			wantOrder:      []string{"PATCH"},
		},
		{
			name:        "lookup failure prevents patch",
			identity:    `connector_id = "connector_id"`,
			lookupError: true,
			wantError:   "Unable to Validate Continuous Sync Schedule",
			wantOrder:   []string{"GET"},
		},
		{
			name:           "missing stored type prevents patch",
			identity:       `connector_id = "connector_id"`,
			omitStoredType: true,
			wantError:      "unrecognized schedule_type",
			wantOrder:      []string{"GET"},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			const name = "fivetran_connector_schedule.test_connector_schedule"
			var order []string
			var listHandler, detailsHandler, patchHandler *mock.Handler
			var storedFrequency = 60
			var storedType = tt.storedType
			wantFrequency := tt.wantFrequency
			if tt.frequency == "" {
				wantFrequency = 0
			}

			preCheck := func() {
				tfmock.MockClient().Reset()
				order = nil
				listHandler = tfmock.MockClient().When(http.MethodGet, "/v1/connections").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", map[string]interface{}{
							"items": []interface{}{map[string]interface{}{"id": "connector_id"}},
						}), nil
					},
				)
				detailsHandler = tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						order = append(order, "GET")
						if tt.lookupError {
							return nil, errors.New("connection details unavailable")
						}
						response := map[string]interface{}{
							"id": "connector_id", "group_id": "group_id", "service": "service_type",
							"service_version": 1, "schema": "schema_name", "paused": false,
							"pause_after_trial": false, "sync_frequency": storedFrequency,
							"status": map[string]interface{}{"setup_state": "connected", "sync_state": "scheduled", "update_state": "on_schedule", "is_historical_sync": false, "tasks": []interface{}{}, "warnings": []interface{}{}},
							"config": map[string]interface{}{},
						}
						if !tt.omitStoredType {
							response["schedule_type"] = storedType
						}
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", response), nil
					},
				)
				patchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connector_id").ThenCall(
					func(req *http.Request) (*http.Response, error) {
						order = append(order, "PATCH")
						body := tfmock.RequestBodyToJson(t, req)
						if body["sync_frequency"] != wantFrequency {
							t.Errorf("PATCH body = %v, want sync_frequency %v", body, wantFrequency)
						}
						if tt.configuredType != "" && body["schedule_type"] != "auto" {
							t.Errorf("PATCH body = %v, want schedule_type auto", body)
						}
						storedFrequency = int(wantFrequency)
						storedType = "auto"
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", map[string]interface{}{
							"id": "connector_id", "group_id": "group_id", "service": "service_type",
							"service_version": 1, "schema": "schema_name", "paused": false,
							"pause_after_trial": false, "sync_frequency": storedFrequency,
							"schedule_type": storedType,
							"status":        map[string]interface{}{"setup_state": "connected", "sync_state": "scheduled", "update_state": "on_schedule", "is_historical_sync": false, "tasks": []interface{}{}, "warnings": []interface{}{}},
							"config":        map[string]interface{}{},
						}), nil
					},
				)
			}

			frequency := tt.frequency
			if frequency == "" {
				frequency = "0"
			}
			fields := tt.identity + "\n\t\t\tsync_frequency = \"" + frequency + "\"\n\t\t\t" + tt.configuredType
			config := `resource "fivetran_connector_schedule" "test_connector_schedule" {
				provider = fivetran-provider
				` + fields + `
			}`
			step := resource.TestStep{Config: config}
			if tt.wantError != "" {
				step.ExpectError = regexp.MustCompile(tt.wantError)
			} else {
				step.Check = resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						if got := fmt.Sprint(order); got != fmt.Sprint(tt.wantOrder) {
							return fmt.Errorf("request order = %v, want %v", order, tt.wantOrder)
						}
						tfmock.AssertEqual(t, listHandler.Interactions, tt.wantListInteractions)
						tfmock.AssertEqual(t, detailsHandler.Interactions, lenExpectedGets(tt.wantOrder))
						tfmock.AssertEqual(t, patchHandler.Interactions, 1)
						return nil
					},
					resource.TestCheckResourceAttr(name, "sync_frequency", fmt.Sprintf("%.0f", wantFrequency)),
				)
			}
			steps := []resource.TestStep{step}
			if tt.wantError == "" {
				steps = append(steps, resource.TestStep{Config: config, PlanOnly: true})
			}
			resource.Test(t, resource.TestCase{
				PreCheck:                 preCheck,
				ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
				CheckDestroy:             func(s *terraform.State) error { return nil },
				Steps:                    steps,
			})
			if tt.wantError != "" {
				tfmock.AssertEqual(t, patchHandler.Interactions, 0)
			}
		})
	}
}

func lenExpectedGets(order []string) int {
	count := 0
	for _, method := range order {
		if method == "GET" {
			count++
		}
	}
	return count
}

func TestResourceConnectorScheduleWithScheduleBlock(t *testing.T) {
	var patchHandler *mock.Handler

	scheduleState := map[string]interface{}{
		"schedule_type":     "auto",
		"paused":            true,
		"pause_after_trial": true,
		"sync_frequency":    float64(360),
		"schedule":          map[string]interface{}(nil),
	}

	createResponse := func(ss map[string]interface{}) string {
		paused := ss["paused"].(bool)
		pauseAfterTrial := ss["pause_after_trial"].(bool)
		scheduleType := ss["schedule_type"].(string)
		syncFrequency := ss["sync_frequency"].(float64)

		scheduleBlock := ""
		if s, ok := ss["schedule"].(map[string]interface{}); ok && s != nil {
			scheduleJson, _ := json.Marshal(s)
			scheduleBlock = fmt.Sprintf(`"schedule": %s,`, string(scheduleJson))
		}

		return fmt.Sprintf(`
		{
			"id": "connector_id",
			"group_id": "group_id",
			"service": "service_type",
			"service_version": 0,
			"schema": "schema_name",
			"connected_by": "user_id",
			"created_at": "2020-03-11T15:03:55.743708Z",
			"succeeded_at": "2020-03-17T12:31:40.870504Z",
			"failed_at": "2021-01-15T10:55:00.056497Z",
			"status": {
				"setup_state": "incomplete",
				"schema_status": "ready",
				"sync_state": "scheduled",
				"update_state": "delayed",
				"is_historical_sync": false,
				"tasks": [],
				"warnings": []
			},
			"config": {},
			%v
			"data_delay_sensitivity": "NORMAL",
			"data_delay_threshold": 0,
			"paused": %v,
			"pause_after_trial": %v,
			"sync_frequency": %v,
			"schedule_type": "%v"
		}`, scheduleBlock, paused, pauseAfterTrial, syncFrequency, scheduleType)
	}

	var responseData map[string]interface{}

	preCheckFunc := func() {
		tfmock.MockClient().Reset()
		tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				responseData = tfmock.CreateMapFromJsonString(t, createResponse(scheduleState))
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
			},
		)

		patchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				body := tfmock.RequestBodyToJson(t, req)
				if s, ok := body["schedule"]; ok {
					scheduleState["schedule"] = s.(map[string]interface{})
				}
				responseData = tfmock.CreateMapFromJsonString(t, createResponse(scheduleState))
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
			},
		)
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck:                 preCheckFunc,
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				return nil
			},
			Steps: []resource.TestStep{
				{
					// Create with INTERVAL schedule
					Config: `
					resource "fivetran_connector_schedule" "test_connector_schedule" {
						provider = fivetran-provider
						connector_id = "connector_id"
						paused = true
						pause_after_trial = true
						schedule {
							schedule_type = "INTERVAL"
							interval      = 60
							days_of_week  = ["MONDAY", "WEDNESDAY", "FRIDAY"]
						}
					}`,
					Check: resource.ComposeAggregateTestCheckFunc(
						func(s *terraform.State) error {
							tfmock.AssertEqual(t, patchHandler.Interactions, 1)
							return nil
						},
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "id", "connector_id"),
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "schedule.schedule_type", "INTERVAL"),
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "schedule.interval", "60"),
					),
				},
				{
					// Update to TIME_OF_DAY schedule
					Config: `
					resource "fivetran_connector_schedule" "test_connector_schedule" {
						provider = fivetran-provider
						connector_id = "connector_id"
						paused = true
						pause_after_trial = true
						schedule {
							schedule_type = "TIME_OF_DAY"
							time_of_day   = "09:00"
							days_of_week  = ["MONDAY", "TUESDAY", "WEDNESDAY", "THURSDAY", "FRIDAY"]
						}
					}`,
					Check: resource.ComposeAggregateTestCheckFunc(
						func(s *terraform.State) error {
							tfmock.AssertEqual(t, patchHandler.Interactions, 2)
							return nil
						},
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "schedule.schedule_type", "TIME_OF_DAY"),
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "schedule.time_of_day", "09:00"),
					),
				},
				{
					// Update to CRON schedule
					Config: `
					resource "fivetran_connector_schedule" "test_connector_schedule" {
						provider = fivetran-provider
						connector_id = "connector_id"
						paused = true
						pause_after_trial = true
						schedule {
							schedule_type = "CRON"
							cron          = "0 9 * * 1-5"
						}
					}`,
					Check: resource.ComposeAggregateTestCheckFunc(
						func(s *terraform.State) error {
							tfmock.AssertEqual(t, patchHandler.Interactions, 3)
							return nil
						},
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "schedule.schedule_type", "CRON"),
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "schedule.cron", "0 9 * * 1-5"),
					),
				},
				{
					// Update to MANUAL schedule
					Config: `
					resource "fivetran_connector_schedule" "test_connector_schedule" {
						provider = fivetran-provider
						connector_id = "connector_id"
						paused = true
						pause_after_trial = true
						schedule {
							schedule_type = "MANUAL"
						}
					}`,
					Check: resource.ComposeAggregateTestCheckFunc(
						func(s *terraform.State) error {
							tfmock.AssertEqual(t, patchHandler.Interactions, 4)
							return nil
						},
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "schedule.schedule_type", "MANUAL"),
					),
				},
			},
		},
	)
}

func TestResourceConnectorScheduleMigrationFromLegacyConfig(t *testing.T) {
	var patchHandler *mock.Handler

	scheduleState := map[string]interface{}{
		"schedule_type":     "auto",
		"paused":            false,
		"pause_after_trial": false,
		"sync_frequency":    float64(60),
		"schedule":          map[string]interface{}(nil),
	}

	createResponse := func(ss map[string]interface{}) string {
		paused := ss["paused"].(bool)
		pauseAfterTrial := ss["pause_after_trial"].(bool)
		scheduleType := ss["schedule_type"].(string)
		syncFrequency := ss["sync_frequency"].(float64)

		scheduleBlock := ""
		if s, ok := ss["schedule"].(map[string]interface{}); ok && s != nil {
			scheduleJson, _ := json.Marshal(s)
			scheduleBlock = fmt.Sprintf(`"schedule": %s,`, string(scheduleJson))
		}

		return fmt.Sprintf(`
		{
			"id": "connector_id",
			"group_id": "group_id",
			"service": "service_type",
			"service_version": 0,
			"schema": "schema_name",
			"connected_by": "user_id",
			"created_at": "2020-03-11T15:03:55.743708Z",
			"succeeded_at": "2020-03-17T12:31:40.870504Z",
			"failed_at": "2021-01-15T10:55:00.056497Z",
			"status": {
				"setup_state": "incomplete",
				"schema_status": "ready",
				"sync_state": "scheduled",
				"update_state": "delayed",
				"is_historical_sync": false,
				"tasks": [],
				"warnings": []
			},
			"config": {},
			%v
			"data_delay_sensitivity": "NORMAL",
			"data_delay_threshold": 0,
			"paused": %v,
			"pause_after_trial": %v,
			"sync_frequency": %v,
			"schedule_type": "%v"
		}`, scheduleBlock, paused, pauseAfterTrial, syncFrequency, scheduleType)
	}

	var responseData map[string]interface{}

	preCheckFunc := func() {
		tfmock.MockClient().Reset()
		tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				responseData = tfmock.CreateMapFromJsonString(t, createResponse(scheduleState))
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
			},
		)

		patchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				body := tfmock.RequestBodyToJson(t, req)
				if v, ok := body["paused"]; ok {
					scheduleState["paused"] = v
				}
				if v, ok := body["pause_after_trial"]; ok {
					scheduleState["pause_after_trial"] = v
				}
				if v, ok := body["sync_frequency"]; ok {
					scheduleState["sync_frequency"] = v
				}
				if scheduleMap, ok := body["schedule"].(map[string]interface{}); ok {
					// Simulate API: TIME_OF_DAY defaults to all 7 days when days_of_week not provided
					if scheduleMap["schedule_type"] == "TIME_OF_DAY" {
						if _, hasDays := scheduleMap["days_of_week"]; !hasDays {
							scheduleMap["days_of_week"] = []interface{}{
								"MONDAY", "TUESDAY", "WEDNESDAY", "THURSDAY", "FRIDAY", "SATURDAY", "SUNDAY",
							}
						}
					}
					scheduleState["schedule"] = scheduleMap
				}
				responseData = tfmock.CreateMapFromJsonString(t, createResponse(scheduleState))
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
			},
		)
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck:                 preCheckFunc,
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				return nil
			},
			Steps: []resource.TestStep{
				{
					// Step 1: create with legacy config that has no schedule block.
					Config: `
					resource "fivetran_connector_schedule" "test_connector_schedule" {
						provider          = fivetran-provider
						connector_id      = "connector_id"
						sync_frequency    = 60
						paused            = false
						pause_after_trial = false
					}`,
					Check: resource.ComposeAggregateTestCheckFunc(
						func(s *terraform.State) error {
							tfmock.AssertEqual(t, patchHandler.Interactions, 1)
							return nil
						},
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "id", "connector_id"),
						resource.TestCheckNoResourceAttr("fivetran_connector_schedule.test_connector_schedule", "schedule.schedule_type"),
					),
				},
				{
					// Step 2: migrate to new config that introduces a schedule block.
					// Previously this produced ".schedule: was present, but now absent" because
					// state.Schedule was null (old state had no schedule block), which caused
					// readScheduleFromResponse to return ObjectNull immediately, discarding the
					// API response — so state still showed schedule=null while plan expected it present.
					Config: `
					resource "fivetran_connector_schedule" "test_connector_schedule" {
						provider          = fivetran-provider
						connector_id      = "connector_id"
						paused            = false
						pause_after_trial = false
						schedule {
							schedule_type = "INTERVAL"
							interval      = 60
						}
					}`,
					Check: resource.ComposeAggregateTestCheckFunc(
						func(s *terraform.State) error {
							tfmock.AssertEqual(t, patchHandler.Interactions, 2)
							return nil
						},
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "schedule.schedule_type", "INTERVAL"),
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "schedule.interval", "60"),
					),
				},
				{
					// Step 3: switch to TIME_OF_DAY without specifying days_of_week.
					// The API returns all 7 days by default, but state must keep days_of_week null
					// (matching the plan), otherwise "Provider produced inconsistent result after apply".
					Config: `
					resource "fivetran_connector_schedule" "test_connector_schedule" {
						provider          = fivetran-provider
						connector_id      = "connector_id"
						paused            = false
						pause_after_trial = false
						schedule {
							schedule_type = "TIME_OF_DAY"
							time_of_day   = "09:00"
						}
					}`,
					Check: resource.ComposeAggregateTestCheckFunc(
						func(s *terraform.State) error {
							tfmock.AssertEqual(t, patchHandler.Interactions, 3)
							return nil
						},
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "schedule.schedule_type", "TIME_OF_DAY"),
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "schedule.time_of_day", "09:00"),
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "schedule.days_of_week.#", "0"),
					),
				},
			},
		},
	)
}

func TestResourceConnectorScheduleLegacyStateWithScheduleBlock(t *testing.T) {
	var patchHandler *mock.Handler

	scheduleState := map[string]interface{}{
		"schedule_type":     "auto",
		"paused":            false,
		"pause_after_trial": false,
		"sync_frequency":    float64(15),
		"schedule": map[string]interface{}{
			"schedule_type": "INTERVAL",
			"interval":      float64(60),
		},
	}

	createResponse := func(ss map[string]interface{}) string {
		paused := ss["paused"].(bool)
		pauseAfterTrial := ss["pause_after_trial"].(bool)
		scheduleType := ss["schedule_type"].(string)
		syncFrequency := ss["sync_frequency"].(float64)

		scheduleBlock := ""
		if s, ok := ss["schedule"].(map[string]interface{}); ok && s != nil {
			scheduleJson, _ := json.Marshal(s)
			scheduleBlock = fmt.Sprintf(`"schedule": %s,`, string(scheduleJson))
		}

		return fmt.Sprintf(`
		{
			"id": "connector_id",
			"group_id": "group_id",
			"service": "service_type",
			"service_version": 0,
			"schema": "schema_name",
			"connected_by": "user_id",
			"created_at": "2020-03-11T15:03:55.743708Z",
			"succeeded_at": "2020-03-17T12:31:40.870504Z",
			"failed_at": "2021-01-15T10:55:00.056497Z",
			"status": {
				"setup_state": "incomplete",
				"schema_status": "ready",
				"sync_state": "scheduled",
				"update_state": "delayed",
				"is_historical_sync": false,
				"tasks": [],
				"warnings": []
			},
			"config": {},
			%v
			"data_delay_sensitivity": "NORMAL",
			"data_delay_threshold": 0,
			"paused": %v,
			"pause_after_trial": %v,
			"sync_frequency": %v,
			"schedule_type": "%v"
		}`, scheduleBlock, paused, pauseAfterTrial, syncFrequency, scheduleType)
	}

	var responseData map[string]interface{}

	preCheckFunc := func() {
		tfmock.MockClient().Reset()
		tfmock.MockClient().When(http.MethodGet, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				responseData = tfmock.CreateMapFromJsonString(t, createResponse(scheduleState))
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
			},
		)

		patchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connector_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				body := tfmock.RequestBodyToJson(t, req)
				if s, ok := body["schedule"]; ok {
					scheduleState["schedule"] = s.(map[string]interface{})
				}
				responseData = tfmock.CreateMapFromJsonString(t, createResponse(scheduleState))
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
			},
		)
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck:                 preCheckFunc,
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				return nil
			},
			Steps: []resource.TestStep{
				{
					// Step 1: Create with schedule block — simulates state written by the 9abc06f
					// provider version where readScheduleFromResponse always populated state from API.
					Config: `
					resource "fivetran_connector_schedule" "test_connector_schedule" {
						provider = fivetran-provider
						connector_id = "connector_id"
						sync_frequency = "15"
						paused = "false"
						schedule {
							schedule_type = "INTERVAL"
							interval      = 60
						}
					}`,
					Check: resource.ComposeAggregateTestCheckFunc(
						func(s *terraform.State) error {
							tfmock.AssertEqual(t, patchHandler.Interactions, 1)
							return nil
						},
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "schedule.schedule_type", "INTERVAL"),
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "schedule.interval", "60"),
					),
				},
				{
					// Step 2: Remove schedule block (customer migration scenario).
					// No PATCH should be sent — the provider must reconcile state without an API call.
					Config: `
					resource "fivetran_connector_schedule" "test_connector_schedule" {
						provider = fivetran-provider
						connector_id = "connector_id"
						sync_frequency = "15"
						paused = "false"
					}`,
					Check: resource.ComposeAggregateTestCheckFunc(
						func(s *terraform.State) error {
							tfmock.AssertEqual(t, patchHandler.Interactions, 1)
							return nil
						},
						resource.TestCheckNoResourceAttr("fivetran_connector_schedule.test_connector_schedule", "schedule.schedule_type"),
					),
				},
				{
					// Step 3: Same config — verify no perpetual diff (second apply must also be a no-op).
					Config: `
					resource "fivetran_connector_schedule" "test_connector_schedule" {
						provider = fivetran-provider
						connector_id = "connector_id"
						sync_frequency = "15"
						paused = "false"
					}`,
					Check: resource.ComposeAggregateTestCheckFunc(
						func(s *terraform.State) error {
							tfmock.AssertEqual(t, patchHandler.Interactions, 1)
							return nil
						},
					),
				},
			},
		},
	)
}

func TestResourceConnectorScheduleAddressingByGroupIdAndSchema(t *testing.T) {
	var getListConnectionsHandler *mock.Handler
	var patchHandler *mock.Handler

	scheduleState := map[string]interface{}{
		"daily_sync_time":   nil,
		"schedule_type":     "auto",
		"paused":            true,
		"pause_after_trial": true,
		"sync_frequency":    float64(360),
	}

	getOrPanic := func(ss map[string]interface{}, key string) interface{} {
		value, ok := ss[key]
		if !ok {
			panic(fmt.Sprintf("Test map value %v is missing", key))
		}
		return value
	}

	createResponse := func(ss map[string]interface{}) string {
		syncFrequency := getOrPanic(ss, "sync_frequency").(float64)
		dailySyncTime := getOrPanic(ss, "daily_sync_time")
		paused := getOrPanic(ss, "paused").(bool)
		pauseAfterTrial := getOrPanic(ss, "pause_after_trial").(bool)
		scheduleType := getOrPanic(ss, "schedule_type").(string)
		connectorResponseTemplate := `
		{
			"id": "connection_id",
			"group_id": "group_id",
			"service": "service_type",
			"service_version": 0,
			"schema": "schema_name",
			"connected_by": "user_id",
			"created_at": "2020-03-11T15:03:55.743708Z",
			"succeeded_at": "2020-03-17T12:31:40.870504Z",
			"failed_at": "2021-01-15T10:55:00.056497Z",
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
			"config": {
				"user": "user_name",
				"password": "******"
			},
			%v 
			"data_delay_sensitivity": "NORMAL",
			"data_delay_threshold": 0,
			"paused": %v,
			"pause_after_trial": %v,
			"sync_frequency": %v,
			"schedule_type": "%v"
		}
		`
		dailySyncTimeElem := ""
		if syncFrequency == float64(1440) && dailySyncTime != nil {
			dailySyncTimeElem = fmt.Sprintf(`"daily_sync_time": "%v",`, dailySyncTime)
		}
		return fmt.Sprintf(
			connectorResponseTemplate,
			dailySyncTimeElem,
			paused,
			pauseAfterTrial,
			syncFrequency,
			scheduleType,
		)
	}

	const connectionsMappingResponse = `
	{
    "items": [
      {
        "id": "connection_id",
        "service": "string",
        "schema": "schema_name",
        "paused": false,
        "daily_sync_time": "14:00",
        "succeeded_at": "2024-12-01T15:43:29.013729Z",
        "sync_frequency": 360,
        "group_id": "group_id",
        "connected_by": "user_id",
        "service_version": 0,
        "created_at": "2024-12-01T15:43:29.013729Z",
        "failed_at": "2024-12-01T15:43:29.013729Z",
        "private_link_id": "string",
        "proxy_agent_id": "string",
        "networking_method": "Directly",
        "pause_after_trial": false,
        "data_delay_threshold": 0,
        "data_delay_sensitivity": "LOW",
        "schedule_type": "auto",
        "hybrid_deployment_agent_id": "string"
      }
    ],
    "next_cursor": null
  }
`

	var connectionsListData map[string]interface{}
	var responseData map[string]interface{}

	preCheckFunc := func() {
		tfmock.MockClient().Reset()

		getListConnectionsHandler =
			tfmock.MockClient().When(http.MethodGet, "/v1/connections").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					if req.URL.Query().Get("group_id") == "group_id" && req.URL.Query().Get("schema") == "schema_name" {
						connectionsListData = tfmock.CreateMapFromJsonString(t, connectionsMappingResponse)
					} else {
						connectionsListData = nil
					}

					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionsListData), nil
				},
			)

		tfmock.MockClient().When(http.MethodGet, "/v1/connections/connection_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				responseData = tfmock.CreateMapFromJsonString(t, createResponse(scheduleState))
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
			},
		)

		patchHandler =
			tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connection_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					body := tfmock.RequestBodyToJson(t, req)

					for k, v := range body {
						if _, ok := scheduleState[k]; ok {
							scheduleState[k] = v
						}
					}

					responseString := createResponse(scheduleState)
					responseData = tfmock.CreateMapFromJsonString(t, responseString)
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", responseData), nil
				},
			)
	}

	resource.Test(
		t,
		resource.TestCase{
			PreCheck:                 preCheckFunc,
			ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
			CheckDestroy: func(s *terraform.State) error {
				return nil
			},
			Steps: []resource.TestStep{
				{
					Config: `
					resource "fivetran_connector_schedule" "test_connector_schedule" {
						provider = fivetran-provider
						group_id = "group_id"
						connector_name = "schema_name"
						sync_frequency = 360
						schedule_type = "auto"
						daily_sync_time = "12:00"
						paused = true
						pause_after_trial = true
					}`,

					Check: resource.ComposeAggregateTestCheckFunc(
						func(s *terraform.State) error {
							tfmock.AssertEqual(t, getListConnectionsHandler.Interactions, 1)
							tfmock.AssertEqual(t, patchHandler.Interactions, 1)
							return nil
						},
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "id", "connection_id"),
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "connector_id", "connection_id"),
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "group_id", "group_id"),
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "connector_name", "schema_name"),
					),
				},
				{
					Config: `
					resource "fivetran_connector_schedule" "test_connector_schedule" {
						provider = fivetran-provider
						group_id = "group_id"
						connector_name = "schema_name"
						sync_frequency = 1440
						schedule_type = "auto"
						daily_sync_time = "12:00"
						paused = true
						pause_after_trial = true
					}`,

					Check: resource.ComposeAggregateTestCheckFunc(
						func(s *terraform.State) error {
							tfmock.AssertEqual(t, getListConnectionsHandler.Interactions, 1) // no search by group_id + connector_name during update
							tfmock.AssertEqual(t, patchHandler.Interactions, 2)
							return nil
						},
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "id", "connection_id"),
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "connector_id", "connection_id"),
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "group_id", "group_id"),
						resource.TestCheckResourceAttr("fivetran_connector_schedule.test_connector_schedule", "connector_name", "schema_name"),
					),
				},
			},
		},
	)
}
