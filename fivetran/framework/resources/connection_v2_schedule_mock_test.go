package resources_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/fivetran/go-fivetran/tests/mock"
	tfmock "github.com/fivetran/terraform-provider-fivetran/fivetran/tests/mock"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The provider caches metadata per service across tests, so this test uses a service no other test does.
const connectionV2ScheduleMetadataResponse = `{
	"id": "schedule_offset_db",
	"name": "Schedule Offset DB",
	"config": {
		"type": "object",
		"properties": {
			"schema_prefix": {"type": "string", "immutable": true}
		}
	},
	"auth": {"type": "object", "properties": {}}
}`

func connectionV2ScheduleTfConfig(schedule string) string {
	return `
		resource "fivetran_connection_v2" "test" {
			provider = fivetran-provider

			group_id                 = "group_id"
			service                  = "schedule_offset_db"
			destination_schema_names = "FIVETRAN_NAMING"

			config = {
				schema_prefix = "scheduled"
			}
			` + schedule + `
		}`
}

// The schedule object is sent to the API: on create in an update right after it, because the
// create request can't carry it, and on update when it changes. It can't be combined with the
// top-level sync_frequency and daily_sync_time. Fivetran takes time_of_day in whole hours and
// returns the actual start time within that hour, so a start time in the configured hour counts as
// the configured time, and the hour is what is sent. A time in another hour shows as drift.
func TestConnectionV2ScheduleTimeOfDayMock(t *testing.T) {
	var storedSchedule map[string]interface{}
	var patchSchedules []map[string]interface{}
	var postHandler, deleteHandler *mock.Handler

	// Fivetran keeps only the fields of the schedule type, and starts at its own offset within the
	// requested hour.
	offset := ":36:30"
	applySchedule := func(schedule map[string]interface{}) map[string]interface{} {
		fields := map[string][]string{
			"INTERVAL":    {"interval", "days_of_week"},
			"TIME_OF_DAY": {"time_of_day", "days_of_week"},
			"CRON":        {"cron"},
		}
		scheduleType, _ := schedule["schedule_type"].(string)
		result := map[string]interface{}{"schedule_type": scheduleType}
		for _, field := range fields[scheduleType] {
			if v, ok := schedule[field]; ok {
				result[field] = v
			}
		}
		if timeOfDay, ok := result["time_of_day"].(string); ok {
			result["time_of_day"] = strings.SplitN(timeOfDay, ":", 2)[0] + offset
		}
		return result
	}

	connectionResponse := func() map[string]interface{} {
		var syncFrequency interface{}
		var dailySyncTime interface{}
		if storedSchedule != nil {
			switch storedSchedule["schedule_type"] {
			case "INTERVAL":
				switch interval := storedSchedule["interval"].(type) {
				case int:
					syncFrequency = interval
				case int64:
					syncFrequency = int(interval)
				case float64:
					syncFrequency = int(interval)
				}
			case "TIME_OF_DAY":
				syncFrequency = 1440
				dailySyncTime = storedSchedule["time_of_day"]
			}
		}
		return map[string]interface{}{
			"id":                       "connection_id",
			"group_id":                 "group_id",
			"service":                  "schedule_offset_db",
			"service_version":          1,
			"schema":                   "scheduled",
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
			"setup_tests":     []interface{}{},
			"config":          map[string]interface{}{"schema_prefix": "scheduled"},
			"sync_frequency":  syncFrequency,
			"daily_sync_time": dailySyncTime,
			"schedule":        storedSchedule,
		}
	}

	const name = "fivetran_connection_v2.test"
	// timeOfDay returns a TIME_OF_DAY schedule; an empty time or days leaves that field out.
	timeOfDay := func(time, days string) string {
		fields := `schedule_type = "TIME_OF_DAY"`
		if time != "" {
			fields += "\n\t\t\t\ttime_of_day   = \"" + time + "\""
		}
		if days != "" {
			fields += "\n\t\t\t\tdays_of_week  = " + days
		}
		return "schedule = {\n\t\t\t\t" + fields + "\n\t\t\t}"
	}
	lastPatch := func(n int) map[string]interface{} {
		tfmock.AssertEqual(t, len(patchSchedules), n)
		return patchSchedules[n-1]
	}
	planOnly := func(schedule string) resource.TestStep {
		return resource.TestStep{Config: connectionV2ScheduleTfConfig(schedule), PlanOnly: true}
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tfmock.MockClient().Reset()
			patchSchedules = nil
			offset = ":36:30"
			// A new connection gets Fivetran's default schedule.
			storedSchedule = map[string]interface{}{"schedule_type": "INTERVAL", "interval": 360}

			tfmock.MockClient().When(http.MethodGet, "/v1/metadata/connector-types/schedule_offset_db").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success",
						tfmock.CreateMapFromJsonString(t, connectionV2ScheduleMetadataResponse)), nil
				},
			)
			tfmock.MockClient().When(http.MethodGet, "/v1/connections/connection_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionResponse()), nil
				},
			)
			postHandler = tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					tfmock.AssertKeyDoesNotExist(t, tfmock.RequestBodyToJson(t, req), "schedule")
					return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", connectionResponse()), nil
				},
			)
			tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connection_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					body := tfmock.RequestBodyToJson(t, req)
					if schedule, ok := body["schedule"].(map[string]interface{}); ok {
						patchSchedules = append(patchSchedules, schedule)
						storedSchedule = applySchedule(schedule)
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
				// without schedule_type there is nothing to send
				Config:      connectionV2ScheduleTfConfig(`schedule = {}`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Missing Schedule Type`),
			},
			{
				// an empty set can't be sent; every day is all seven days
				Config:      connectionV2ScheduleTfConfig(timeOfDay("02:00", `[]`)),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s)days_of_week.*at least 1`),
			},
			{
				// Fivetran takes whole hours only
				Config:      connectionV2ScheduleTfConfig(timeOfDay("02:30", "")),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s)time_of_day.*value must be one of`),
			},
			{
				// The schedule object and the top-level schedule fields would both set the schedule.
				Config: connectionV2ScheduleTfConfig(timeOfDay("02:00", "") + `
			sync_frequency  = 1440
			daily_sync_time = "02:00"`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Attribute "sync_frequency" cannot be specified when "schedule" is specified`),
			},
			{
				// Continuous sync also uses the top-level schedule fields, so it conflicts with schedule.
				Config: connectionV2ScheduleTfConfig(timeOfDay("02:00", "") + `
			sync_frequency = 0`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Attribute "sync_frequency" cannot be specified when "schedule" is specified`),
			},
			{
				// create, then send the schedule; Fivetran answers 02:36:30
				Config: connectionV2ScheduleTfConfig(timeOfDay("02:00", "")),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, postHandler.Interactions, 1)
						patch := lastPatch(1)
						tfmock.AssertKeyExistsAndHasValue(t, patch, "schedule_type", "TIME_OF_DAY")
						tfmock.AssertKeyExistsAndHasValue(t, patch, "time_of_day", "02:00")
						tfmock.AssertEqual(t, storedSchedule["time_of_day"], "02:36:30")
						return nil
					},
					resource.TestCheckResourceAttr(name, "schedule.schedule_type", "TIME_OF_DAY"),
					resource.TestCheckResourceAttr(name, "schedule.time_of_day", "02:00"),
				),
			},
			// refresh reads 02:36:30 again: nothing to change
			planOnly(timeOfDay("02:00", "")),
			{
				// a new hour is sent and kept
				Config: connectionV2ScheduleTfConfig(timeOfDay("05:00", "")),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertKeyExistsAndHasValue(t, lastPatch(2), "time_of_day", "05:00")
						return nil
					},
					resource.TestCheckResourceAttr(name, "schedule.time_of_day", "05:00"),
				),
			},
			{
				// changed outside Terraform to another hour: drift
				PreConfig: func() {
					storedSchedule = map[string]interface{}{"schedule_type": "TIME_OF_DAY", "time_of_day": "09:12:00"}
				},
				Config:             connectionV2ScheduleTfConfig(timeOfDay("05:00", "")),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				// Forget the connection without deleting it, to import it again below.
				Config: `
					removed {
						from = fivetran_connection_v2.test
						lifecycle {
							destroy = false
						}
					}`,
			},
			{
				// The case from the issue: the imported connection already starts at 02:36:30 and the
				// configuration asks for 02:00. Import stores the schedule the API returns, and 02:00
				// is the hour it starts in, so the import plans no change and sends nothing.
				PreConfig: func() {
					storedSchedule = map[string]interface{}{
						"schedule_type": "TIME_OF_DAY",
						"time_of_day":   "02:36:30",
						"days_of_week":  []interface{}{"MONDAY", "TUESDAY", "WEDNESDAY", "THURSDAY", "FRIDAY", "SATURDAY", "SUNDAY"},
					}
				},
				Config: connectionV2ScheduleTfConfig(timeOfDay("02:00", "")) + `

					import {
						to = fivetran_connection_v2.test
						id = "connection_id"
					}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(name, plancheck.ResourceActionNoop),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, len(patchSchedules), 2)
						return nil
					},
					resource.TestCheckResourceAttr(name, "schedule.time_of_day", "02:36:30"),
				),
			},
			planOnly(timeOfDay("02:00", "")),
			{
				// Only the days change after import. 02:00 is sent, not the stored 02:36:30, and
				// Fivetran answers with another start time in that hour.
				PreConfig: func() { offset = ":41:00" },
				Config:    connectionV2ScheduleTfConfig(timeOfDay("02:00", `["MONDAY", "FRIDAY"]`)),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertKeyExistsAndHasValue(t, lastPatch(3), "time_of_day", "02:00")
						tfmock.AssertEqual(t, storedSchedule["time_of_day"], "02:41:00")
						return nil
					},
					resource.TestCheckResourceAttr(name, "schedule.days_of_week.#", "2"),
				),
			},
			planOnly(timeOfDay("02:00", `["MONDAY", "FRIDAY"]`)),
			{
				// Only the days change, with time_of_day left out: the plan keeps the stored start
				// time, and its hour is sent.
				PreConfig: func() { offset = ":07:15" },
				Config:    connectionV2ScheduleTfConfig(timeOfDay("", `["MONDAY"]`)),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertKeyExistsAndHasValue(t, lastPatch(4), "time_of_day", "02:00")
						tfmock.AssertEqual(t, storedSchedule["time_of_day"], "02:07:15")
						return nil
					},
					resource.TestCheckResourceAttr(name, "schedule.days_of_week.#", "1"),
				),
			},
			planOnly(timeOfDay("", `["MONDAY"]`)),
			{
				// another hour is another requested time, so it is sent
				Config: connectionV2ScheduleTfConfig(timeOfDay("01:00", `["MONDAY"]`)),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertKeyExistsAndHasValue(t, lastPatch(5), "time_of_day", "01:00")
						return nil
					},
					resource.TestCheckResourceAttr(name, "schedule.time_of_day", "01:00"),
				),
			},
			{
				// From TIME_OF_DAY to INTERVAL: the stored time and days belong to the old type, so
				// they aren't sent, and the API returns none.
				Config: connectionV2ScheduleTfConfig(`schedule = {
				schedule_type = "INTERVAL"
				interval      = 120
			}`),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						patch := lastPatch(6)
						tfmock.AssertKeyExistsAndHasValue(t, patch, "interval", float64(120))
						tfmock.AssertKeyDoesNotExist(t, patch, "time_of_day")
						tfmock.AssertKeyDoesNotExist(t, patch, "days_of_week")
						return nil
					},
					resource.TestCheckResourceAttr(name, "schedule.interval", "120"),
					resource.TestCheckNoResourceAttr(name, "schedule.time_of_day"),
					resource.TestCheckNoResourceAttr(name, "schedule.days_of_week"),
				),
			},
			{
				// From INTERVAL to CRON: the stored interval isn't sent.
				Config: connectionV2ScheduleTfConfig(`schedule = {
				schedule_type = "CRON"
				cron          = "0 3 * * *"
			}`),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						patch := lastPatch(7)
						tfmock.AssertKeyExistsAndHasValue(t, patch, "cron", "0 3 * * *")
						tfmock.AssertKeyDoesNotExist(t, patch, "interval")
						return nil
					},
					resource.TestCheckResourceAttr(name, "schedule.schedule_type", "CRON"),
					resource.TestCheckNoResourceAttr(name, "schedule.interval"),
				),
			},
			planOnly(`schedule = {
				schedule_type = "CRON"
				cron          = "0 3 * * *"
			}`),
		},
	})
}

func TestConnectionV2ContinuousSyncMock(t *testing.T) {
	const service = "continuous_sync_zero_mock"
	const name = "fivetran_connection_v2.test"

	var storedFrequency int
	var postBodies []map[string]interface{}
	var patchBodies []map[string]interface{}
	var postHandler, patchHandler, deleteHandler *mock.Handler

	config := func(frequency string) string {
		return `resource "fivetran_connection_v2" "test" {
			provider = fivetran-provider
			group_id = "group_id"
			service = "` + service + `"
			destination_schema_names = "FIVETRAN_NAMING"
			config = { schema_prefix = "scheduled" }
			schedule_type = "auto"
			sync_frequency = ` + frequency + `
		}`
	}
	connectionResponse := func() map[string]interface{} {
		return map[string]interface{}{
			"id":                       "connection_id",
			"group_id":                 "group_id",
			"service":                  service,
			"service_version":          1,
			"schema":                   "scheduled",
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
			"setup_tests":     []interface{}{},
			"config":          map[string]interface{}{"schema_prefix": "scheduled"},
			"sync_frequency":  storedFrequency,
			"schedule_type":   "auto",
			"daily_sync_time": nil,
		}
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
		postBodies = nil
		patchBodies = nil
		tfmock.MockClient().When(http.MethodGet, "/v1/metadata/connector-types/"+service).ThenCall(
			func(req *http.Request) (*http.Response, error) {
				metadataResponse := `{"id":"` + service + `","name":"Continuous Sync Mock","config":{"type":"object","properties":{"schema_prefix":{"type":"string"}}},"auth":{"type":"object","properties":{}}}`
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", tfmock.CreateMapFromJsonString(t, metadataResponse)), nil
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
				assertRequestFrequency(body, 0)
				postBodies = append(postBodies, body)
				storedFrequency = 0
				return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", connectionResponse()), nil
			},
		)
		patchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connection_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				body := tfmock.RequestBodyToJson(t, req)
				value, ok := body["sync_frequency"]
				if !ok {
					t.Errorf("PATCH body %v is missing sync_frequency", body)
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionResponse()), nil
				}
				frequency, ok := value.(float64)
				if !ok {
					t.Errorf("PATCH sync_frequency has type %T, want JSON number", value)
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionResponse()), nil
				}
				patchBodies = append(patchBodies, body)
				storedFrequency = int(frequency)
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionResponse()), nil
			},
		)
		deleteHandler = tfmock.MockClient().When(http.MethodDelete, "/v1/connections/connection_id").ThenCall(
			func(req *http.Request) (*http.Response, error) {
				return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", nil), nil
			},
		)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 preCheck,
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		CheckDestroy: func(s *terraform.State) error {
			tfmock.AssertEqual(t, deleteHandler.Interactions, 1)
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: config("0"),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, postHandler.Interactions, 1)
						tfmock.AssertEqual(t, len(postBodies), 1)
						return nil
					},
					resource.TestCheckResourceAttr(name, "id", "connection_id"),
					resource.TestCheckResourceAttr(name, "sync_frequency", "0"),
					resource.TestCheckResourceAttr(name, "schedule_type", "auto"),
				),
			},
			{
				Config: config("360"),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, patchHandler.Interactions, 1)
						assertRequestFrequency(patchBodies[0], 360)
						return nil
					},
					resource.TestCheckResourceAttr(name, "id", "connection_id"),
					resource.TestCheckResourceAttr(name, "sync_frequency", "360"),
				),
			},
			{
				Config: config("0"),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, patchHandler.Interactions, 2)
						assertRequestFrequency(patchBodies[1], 0)
						return nil
					},
					resource.TestCheckResourceAttr(name, "id", "connection_id"),
					resource.TestCheckResourceAttr(name, "sync_frequency", "0"),
				),
			},
			{
				Config:   config("0"),
				PlanOnly: true,
			},
			{
				Config: `removed {
					from = fivetran_connection_v2.test
					lifecycle { destroy = false }
				}`,
			},
			{
				Config: config("0") + `
				import {
					to = fivetran_connection_v2.test
					id = "connection_id"
				}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(name, plancheck.ResourceActionNoop),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, len(patchBodies), 2)
						return nil
					},
					resource.TestCheckResourceAttr(name, "id", "connection_id"),
					resource.TestCheckResourceAttr(name, "sync_frequency", "0"),
				),
			},
			{
				Config:   config("0"),
				PlanOnly: true,
			},
		},
	})
}

func TestConnectionV2ContinuousSyncClearsDailySyncTimeMock(t *testing.T) {
	const service = "continuous_sync_daily_time_mock"
	const name = "fivetran_connection_v2.test"

	var storedFrequency int
	var storedDailySyncTime string
	var storedSchedule map[string]interface{}
	var patchBody map[string]interface{}
	var postHandler, patchHandler, deleteHandler *mock.Handler

	config := func(schedule string) string {
		return `resource "fivetran_connection_v2" "test" {
			provider = fivetran-provider
			group_id = "group_id"
			service = "` + service + `"
			destination_schema_names = "FIVETRAN_NAMING"
			config = { schema_prefix = "scheduled" }
			schedule_type = "auto"
			` + schedule + `
		}`
	}
	connectionResponse := func() map[string]interface{} {
		var dailySyncTime interface{}
		if storedDailySyncTime != "" {
			dailySyncTime = storedDailySyncTime
		}
		return map[string]interface{}{
			"id":                       "connection_id",
			"group_id":                 "group_id",
			"service":                  service,
			"service_version":          1,
			"schema":                   "scheduled",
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
			"setup_tests":     []interface{}{},
			"config":          map[string]interface{}{"schema_prefix": "scheduled"},
			"sync_frequency":  storedFrequency,
			"schedule_type":   "auto",
			"daily_sync_time": dailySyncTime,
			"schedule":        storedSchedule,
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tfmock.MockClient().Reset()
			storedFrequency = 1440
			storedDailySyncTime = ""
			patchBody = nil
			tfmock.MockClient().When(http.MethodGet, "/v1/metadata/connector-types/"+service).ThenCall(
				func(req *http.Request) (*http.Response, error) {
					metadataResponse := `{"id":"` + service + `","name":"Continuous Sync Daily Time Mock","config":{"type":"object","properties":{"schema_prefix":{"type":"string"}}},"auth":{"type":"object","properties":{}}}`
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", tfmock.CreateMapFromJsonString(t, metadataResponse)), nil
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
					if body["sync_frequency"] != float64(1440) || body["daily_sync_time"] != "12:00" {
						t.Errorf("POST body = %v, want frequency 1440 and daily_sync_time 12:00", body)
					}
					storedDailySyncTime = "12:00"
					return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", connectionResponse()), nil
				},
			)
			patchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connection_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					patchBody = tfmock.RequestBodyToJson(t, req)
					storedSchedule, _ = patchBody["schedule"].(map[string]interface{})
					if storedSchedule != nil {
						tfmock.AssertKeyDoesNotExist(t, patchBody, "sync_frequency")
						tfmock.AssertKeyDoesNotExist(t, patchBody, "daily_sync_time")
						storedFrequency = 360
						storedDailySyncTime = ""
						if storedSchedule["schedule_type"] == "TIME_OF_DAY" {
							storedFrequency = 1440
							storedDailySyncTime = "09:00"
						}
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionResponse()), nil
					}
					if patchBody["sync_frequency"] != float64(0) {
						t.Errorf("PATCH body = %v, want sync_frequency 0", patchBody)
					}
					if _, ok := patchBody["daily_sync_time"]; ok {
						t.Errorf("PATCH body = %v, must omit daily_sync_time", patchBody)
					}
					storedFrequency = 0
					storedDailySyncTime = ""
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
			tfmock.AssertEqual(t, postHandler.Interactions, 1)
			tfmock.AssertEqual(t, patchHandler.Interactions, 3)
			tfmock.AssertEqual(t, deleteHandler.Interactions, 1)
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: config(`sync_frequency = 1440
				daily_sync_time = "12:00"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "sync_frequency", "1440"),
					resource.TestCheckResourceAttr(name, "daily_sync_time", "12:00"),
				),
			},
			{
				Config: config(`sync_frequency = 0`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "sync_frequency", "0"),
					resource.TestCheckNoResourceAttr(name, "daily_sync_time"),
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, patchHandler.Interactions, 1)
						return nil
					},
				),
			},
			{
				Config: config(`schedule = { schedule_type = "INTERVAL", interval = 360 }`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "sync_frequency", "360"),
					resource.TestCheckNoResourceAttr(name, "daily_sync_time"),
				),
			},
			{
				Config: config(`schedule = { schedule_type = "TIME_OF_DAY", time_of_day = "09:00" }`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "sync_frequency", "1440"),
					resource.TestCheckResourceAttr(name, "daily_sync_time", "09:00"),
				),
			},
		},
	})
}

func TestConnectionV2ContinuousSyncComputedInputMock(t *testing.T) {
	const service = "continuous_sync_computed_mock"
	const sourceName = "fivetran_connection_v2.source"
	const targetName = "fivetran_connection_v2.target"

	storedFrequencies := map[string]int{}
	var postBodies []map[string]interface{}
	var deleteHandlers []*mock.Handler

	config := `resource "fivetran_connection_v2" "source" {
		provider = fivetran-provider
		group_id = "group_id"
		service = "` + service + `"
		destination_schema_names = "FIVETRAN_NAMING"
		config = { schema_prefix = "source" }
		schedule_type = "auto"
		sync_frequency = 0
	}

	resource "fivetran_connection_v2" "target" {
		provider = fivetran-provider
		group_id = "group_id"
		service = "` + service + `"
		destination_schema_names = "FIVETRAN_NAMING"
		config = { schema_prefix = "target" }
		schedule_type = "auto"
		sync_frequency = fivetran_connection_v2.source.sync_frequency
	}`

	connectionResponse := func(id string) map[string]interface{} {
		return map[string]interface{}{
			"id":                       id,
			"group_id":                 "group_id",
			"service":                  service,
			"service_version":          1,
			"schema":                   id,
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
			"setup_tests":     []interface{}{},
			"config":          map[string]interface{}{"schema_prefix": map[string]string{"source_connection_id": "source", "target_connection_id": "target"}[id]},
			"sync_frequency":  storedFrequencies[id],
			"schedule_type":   "auto",
			"daily_sync_time": nil,
		}
	}

	assertZeroFrequency := func(body map[string]interface{}) {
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
		if frequency != 0 {
			t.Errorf("sync_frequency = %v, want 0", frequency)
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tfmock.MockClient().Reset()
			storedFrequencies = map[string]int{}
			postBodies = nil
			deleteHandlers = nil
			tfmock.MockClient().When(http.MethodGet, "/v1/metadata/connector-types/"+service).ThenCall(
				func(req *http.Request) (*http.Response, error) {
					metadataResponse := `{"id":"` + service + `","name":"Continuous Sync Computed Mock","config":{"type":"object","properties":{"schema_prefix":{"type":"string"}}},"auth":{"type":"object","properties":{}}}`
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", tfmock.CreateMapFromJsonString(t, metadataResponse)), nil
				},
			)
			for _, id := range []string{"source_connection_id", "target_connection_id"} {
				connectionID := id
				tfmock.MockClient().When(http.MethodGet, "/v1/connections/"+connectionID).ThenCall(
					func(req *http.Request) (*http.Response, error) {
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionResponse(connectionID)), nil
					},
				)
				deleteHandlers = append(deleteHandlers, tfmock.MockClient().When(http.MethodDelete, "/v1/connections/"+connectionID).ThenCall(
					func(req *http.Request) (*http.Response, error) {
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", nil), nil
					},
				))
			}
			tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					body := tfmock.RequestBodyToJson(t, req)
					assertZeroFrequency(body)
					postBodies = append(postBodies, body)
					id := "source_connection_id"
					if len(postBodies) == 2 {
						id = "target_connection_id"
					}
					storedFrequencies[id] = 0
					return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", connectionResponse(id)), nil
				},
			)
		},
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		CheckDestroy: func(s *terraform.State) error {
			tfmock.AssertEqual(t, len(postBodies), 2)
			for _, handler := range deleteHandlers {
				tfmock.AssertEqual(t, handler.Interactions, 1)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, len(postBodies), 2)
						assertZeroFrequency(postBodies[0])
						assertZeroFrequency(postBodies[1])
						return nil
					},
					resource.TestCheckResourceAttr(sourceName, "sync_frequency", "0"),
					resource.TestCheckResourceAttr(targetName, "sync_frequency", "0"),
					resource.TestCheckResourceAttr(sourceName, "id", "source_connection_id"),
					resource.TestCheckResourceAttr(targetName, "id", "target_connection_id"),
				),
			},
			{Config: config, PlanOnly: true},
		},
	})
}

func TestConnectionV2ContinuousSyncRejectedByAPIMock(t *testing.T) {
	const service = "continuous_sync_rejected_mock"
	const name = "fivetran_connection_v2.test"

	var storedFrequency int
	var rejectionMessage string
	var postHandler, patchHandler, deleteHandler *mock.Handler

	config := func(frequency string) string {
		return `resource "fivetran_connection_v2" "test" {
			provider = fivetran-provider
			group_id = "group_id"
			service = "` + service + `"
			destination_schema_names = "FIVETRAN_NAMING"
			config = { schema_prefix = "scheduled" }
			schedule_type = "auto"
			sync_frequency = ` + frequency + `
		}`
	}
	connectionResponse := func() map[string]interface{} {
		return map[string]interface{}{
			"id":                       "connection_id",
			"group_id":                 "group_id",
			"service":                  service,
			"service_version":          1,
			"schema":                   "scheduled",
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
			"setup_tests":     []interface{}{},
			"config":          map[string]interface{}{"schema_prefix": "scheduled"},
			"sync_frequency":  storedFrequency,
			"schedule_type":   "auto",
			"daily_sync_time": nil,
		}
	}
	errorResponse := func(req *http.Request) (*http.Response, error) {
		body := `{"code":"InvalidInput","message":"` + rejectionMessage + `"}`
		return mock.NewResponse(req, http.StatusBadRequest, body), nil
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tfmock.MockClient().Reset()
			storedFrequency = 360
			rejectionMessage = ""
			tfmock.MockClient().When(http.MethodGet, "/v1/metadata/connector-types/"+service).ThenCall(
				func(req *http.Request) (*http.Response, error) {
					metadataResponse := `{"id":"` + service + `","name":"Continuous Sync Rejected Mock","config":{"type":"object","properties":{"schema_prefix":{"type":"string"}}},"auth":{"type":"object","properties":{}}}`
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", tfmock.CreateMapFromJsonString(t, metadataResponse)), nil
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
					frequency, ok := body["sync_frequency"].(float64)
					if !ok || frequency != 360 {
						return errorResponse(req)
					}
					storedFrequency = 360
					return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", connectionResponse()), nil
				},
			)
			patchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connection_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					body := tfmock.RequestBodyToJson(t, req)
					if frequency, ok := body["sync_frequency"].(float64); ok && frequency == 0 {
						return errorResponse(req)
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
			{PreConfig: func() {
				rejectionMessage = "Unsupported sync frequency. Supported values: 1 | 5 | 15 | 30 | 60 | 120 | 180 | 360 | 480 | 720 | 1440"
			}, Config: config("-1"), ExpectError: regexp.MustCompile(`(?s)Unsupported.*sync frequency`)},
			{PreConfig: func() {
				rejectionMessage = "Unsupported sync frequency. Supported values: 1 | 5 | 15 | 30 | 60 | 120 | 180 | 360 | 480 | 720 | 1440"
			}, Config: config("7"), ExpectError: regexp.MustCompile(`(?s)Unsupported.*sync frequency`)},
			{PreConfig: func() {
				rejectionMessage = "sync_frequency 0 is only supported when ContinuouslySyncingConnector is enabled for the account"
			}, Config: config("0"), ExpectError: regexp.MustCompile(`(?s)ContinuouslySyncingConnector.*enabled`)},
			{PreConfig: func() { rejectionMessage = "Continuous sync is not supported for connections using Hybrid Deployment." }, Config: config("0"), ExpectError: regexp.MustCompile(`(?s)Continuous sync.*Hybrid Deployment`)},
			{PreConfig: func() { rejectionMessage = "Continuous sync is not supported for connections with transformations." }, Config: config("0"), ExpectError: regexp.MustCompile(`(?s)Continuous sync.*transformations`)},
			{
				Config: config("360"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "sync_frequency", "360"),
				),
			},
			{PreConfig: func() {
				rejectionMessage = "sync_frequency 0 is only supported when ContinuouslySyncingConnector is enabled for the account"
			}, Config: config("0"), ExpectError: regexp.MustCompile(`(?s)ContinuouslySyncingConnector.*enabled`)},
			{PreConfig: func() { rejectionMessage = "Continuous sync is not supported for connections using Hybrid Deployment." }, Config: config("0"), ExpectError: regexp.MustCompile(`(?s)Continuous sync.*Hybrid Deployment`)},
			{PreConfig: func() { rejectionMessage = "Continuous sync is not supported for connections with transformations." }, Config: config("0"), ExpectError: regexp.MustCompile(`(?s)Continuous sync.*transformations`)},
			{
				Config: config("360"),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, postHandler.Interactions, 6)
						tfmock.AssertEqual(t, patchHandler.Interactions, 3)
						tfmock.AssertEqual(t, storedFrequency, 360)
						return nil
					},
					resource.TestCheckResourceAttr(name, "sync_frequency", "360"),
				),
			},
		},
	})
}

func TestConnectionV2RejectsEmptyDailySyncTimeBeforeWritesMock(t *testing.T) {
	const service = "empty_daily_sync_time_mock"
	var postHandler, patchHandler *mock.Handler

	config := func(frequency string) string {
		return `resource "fivetran_connection_v2" "test" {
			provider = fivetran-provider
			group_id = "group_id"
			service = "` + service + `"
			destination_schema_names = "FIVETRAN_NAMING"
			config = { schema_prefix = "scheduled" }
			schedule_type = "auto"
			sync_frequency = ` + frequency + `
			daily_sync_time = ""
		}`
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tfmock.MockClient().Reset()
			tfmock.MockClient().When(http.MethodGet, "/v1/metadata/connector-types/"+service).ThenCall(
				func(req *http.Request) (*http.Response, error) {
					metadataResponse := `{"id":"` + service + `","name":"Empty Daily Sync Time Mock","config":{"type":"object","properties":{"schema_prefix":{"type":"string"}}},"auth":{"type":"object","properties":{}}}`
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", tfmock.CreateMapFromJsonString(t, metadataResponse)), nil
				},
			)
			postHandler = tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", map[string]interface{}{}), nil
				},
			)
			patchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connection_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", map[string]interface{}{}), nil
				},
			)
		},
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config("0"), PlanOnly: true, ExpectError: regexp.MustCompile(`Invalid Daily Sync Time`)},
			{Config: config("1440"), PlanOnly: true, ExpectError: regexp.MustCompile(`Invalid Daily Sync Time`)},
		},
	})

	tfmock.AssertEqual(t, postHandler.Interactions, 0)
	tfmock.AssertEqual(t, patchHandler.Interactions, 0)
}

func TestConnectionV2OptionalSyncFrequencyDoesNotSynthesizeZeroMock(t *testing.T) {
	const service = "optional_sync_frequency_mock"
	const name = "fivetran_connection_v2.test"

	var storedFrequency int
	var storedPauseAfterTrial bool
	var storedScheduleType string
	var returnManualFrequency bool
	var postBodies []map[string]interface{}
	var patchBodies []map[string]interface{}
	var deleteHandler *mock.Handler

	configWithScheduleType := func(frequency string, pauseAfterTrial bool, scheduleType string) string {
		fields := `group_id = "group_id"
			service = "` + service + `"
			destination_schema_names = "FIVETRAN_NAMING"
			config = { schema_prefix = "optional" }
			pause_after_trial = ` + map[bool]string{true: "true", false: "false"}[pauseAfterTrial]
		if scheduleType != "" {
			fields += "\n\t\t\tschedule_type = \"" + scheduleType + "\""
		}
		if frequency != "" {
			fields += "\n\t\t\tsync_frequency = " + frequency
		}
		return `resource "fivetran_connection_v2" "test" {
			provider = fivetran-provider
			` + fields + `
		}`
	}
	config := func(frequency string, pauseAfterTrial bool) string {
		return configWithScheduleType(frequency, pauseAfterTrial, "auto")
	}
	connectionResponse := func() map[string]interface{} {
		var responseFrequency interface{} = storedFrequency
		if storedScheduleType == "manual" && !returnManualFrequency {
			responseFrequency = nil
		}
		return map[string]interface{}{
			"id":                       "connection_id",
			"group_id":                 "group_id",
			"service":                  service,
			"service_version":          1,
			"schema":                   "optional",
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
			"setup_tests":       []interface{}{},
			"config":            map[string]interface{}{"schema_prefix": "optional"},
			"sync_frequency":    responseFrequency,
			"schedule_type":     storedScheduleType,
			"pause_after_trial": storedPauseAfterTrial,
			"daily_sync_time":   "03:00",
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tfmock.MockClient().Reset()
			storedFrequency = 60
			storedPauseAfterTrial = false
			storedScheduleType = "auto"
			returnManualFrequency = false
			postBodies = nil
			patchBodies = nil
			tfmock.MockClient().When(http.MethodGet, "/v1/metadata/connector-types/"+service).ThenCall(
				func(req *http.Request) (*http.Response, error) {
					metadataResponse := `{"id":"` + service + `","name":"Optional Frequency Mock","config":{"type":"object","properties":{"schema_prefix":{"type":"string"}}},"auth":{"type":"object","properties":{}}}`
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", tfmock.CreateMapFromJsonString(t, metadataResponse)), nil
				},
			)
			tfmock.MockClient().When(http.MethodGet, "/v1/connections/connection_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", connectionResponse()), nil
				},
			)
			tfmock.MockClient().When(http.MethodPost, "/v1/connections").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					body := tfmock.RequestBodyToJson(t, req)
					postBodies = append(postBodies, body)
					tfmock.AssertKeyDoesNotExist(t, body, "sync_frequency")
					return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", connectionResponse()), nil
				},
			)
			tfmock.MockClient().When(http.MethodPatch, "/v1/connections/connection_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					body := tfmock.RequestBodyToJson(t, req)
					patchBodies = append(patchBodies, body)
					if frequency, ok := body["sync_frequency"].(float64); ok {
						storedFrequency = int(frequency)
					}
					if pauseAfterTrial, ok := body["pause_after_trial"].(bool); ok {
						storedPauseAfterTrial = pauseAfterTrial
					}
					if scheduleType, ok := body["schedule_type"].(string); ok {
						storedScheduleType = scheduleType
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
				Config: config("null", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, len(postBodies), 1)
						return nil
					},
					resource.TestCheckResourceAttr(name, "sync_frequency", "60"),
					resource.TestCheckNoResourceAttr(name, "daily_sync_time"),
				),
			},
			{
				Config: config("null", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, len(patchBodies), 1)
						tfmock.AssertKeyDoesNotExist(t, patchBodies[0], "sync_frequency")
						return nil
					},
					resource.TestCheckResourceAttr(name, "sync_frequency", "60"),
				),
			},
			{
				Config: config("0", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, len(patchBodies), 2)
						tfmock.AssertKeyExistsAndHasValue(t, patchBodies[1], "sync_frequency", float64(0))
						return nil
					},
					resource.TestCheckResourceAttr(name, "sync_frequency", "0"),
				),
			},
			{
				Config: config("", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, len(patchBodies), 3)
						tfmock.AssertKeyDoesNotExist(t, patchBodies[2], "sync_frequency")
						return nil
					},
					resource.TestCheckResourceAttr(name, "sync_frequency", "0"),
				),
			},
			{
				Config: configWithScheduleType("", false, "manual"),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, len(patchBodies), 4)
						tfmock.AssertKeyDoesNotExist(t, patchBodies[3], "sync_frequency")
						tfmock.AssertKeyExistsAndHasValue(t, patchBodies[3], "schedule_type", "manual")
						return nil
					},
					resource.TestCheckResourceAttr(name, "schedule_type", "manual"),
					resource.TestCheckNoResourceAttr(name, "sync_frequency"),
				),
			},
			{
				PreConfig: func() {
					// Simulate a connection changed outside Terraform: the API now reports
					// continuous sync even though its schedule type is manual.
					storedFrequency = 0
					returnManualFrequency = true
				},
				Config: configWithScheduleType("", true, "manual"),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, len(patchBodies), 5)
						tfmock.AssertKeyDoesNotExist(t, patchBodies[4], "sync_frequency")
						return nil
					},
					resource.TestCheckResourceAttr(name, "schedule_type", "manual"),
					resource.TestCheckResourceAttr(name, "sync_frequency", "0"),
				),
			},
			{Config: configWithScheduleType("", true, "manual"), PlanOnly: true},
			{
				Config:      configWithScheduleType("0", true, ""),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Continuous Sync Requires Automatic Scheduling`),
			},
		},
	})
}
