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
			"setup_tests": []interface{}{},
			"config":      map[string]interface{}{"schema_prefix": "scheduled"},
			"schedule":    storedSchedule,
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
					storedSchedule = map[string]interface{}{"schedule_type": "TIME_OF_DAY", "time_of_day": "02:36:30", "days_of_week": []interface{}{"MONDAY"}}
				},
				Config: connectionV2ScheduleTfConfig(timeOfDay("02:00", `["MONDAY"]`)) + `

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
			planOnly(timeOfDay("02:00", `["MONDAY"]`)),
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
