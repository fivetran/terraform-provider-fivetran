package resources_test

import (
    "net/http"
    "regexp"
    "testing"

    "github.com/fivetran/go-fivetran/tests/mock"
    tfmock "github.com/fivetran/terraform-provider-fivetran/fivetran/tests/mock"
    "github.com/hashicorp/terraform-plugin-testing/helper/resource"
    "github.com/hashicorp/terraform-plugin-testing/knownvalue"
    "github.com/hashicorp/terraform-plugin-testing/plancheck"
    "github.com/hashicorp/terraform-plugin-testing/terraform"
    "github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

var (
    transformationGitPostHandler            *mock.Handler
    transformationGitPatchHandler           *mock.Handler
    transformationQuickstartPatchHandler    *mock.Handler
    transformationQuickstartPostHandler     *mock.Handler
    transformationData                      map[string]interface{}
    transformationGitData                   map[string]interface{}
    transformationQuickstartData            map[string]interface{}

    transformationGitDeleteHandler          *mock.Handler
    transformationQuickstartDeleteHandler   *mock.Handler

    gitResponse = `{
    "id": "transformation_id",
    "status": "status",
    "schedule": {
      "cron": [
        "cron1","cron2"
      ],
      "interval": 601,
      "smart_syncing": true,
      "connection_ids": [
        "connection_id1",
        "connection_id2"
      ],
      "schedule_type": "schedule_type1",
      "days_of_week": [
        "days_of_week1",
        "days_of_week2"
      ],
      "time_of_day": "time_of_day1"
    },
    "type": "DBT_CORE",
    "paused": true,
    "created_at": "created_at",
    "output_model_names": [
      "output_model_name1",
      "output_model_name2"
    ],
    "created_by_id": "created_by_id",
    "transformation_config": {
      "project_id": "project_id",
      "name": "name",
      "steps": [
        {
          "name": "name1",
          "command": "command1"
        },
        {
          "name": "name2",
          "command": "command2"
        }
      ]
    }
  }`

    gitPatchedResponse = `{
    "id": "transformation_id",
    "status": "status",
    "schedule": {
      "cron": [
        "cron1","cron2"
      ],
      "interval": 601,
      "smart_syncing": true,
      "connection_ids": [
        "connection_id1",
        "connection_id2"
      ],
      "schedule_type": "schedule_type1",
      "days_of_week": [
        "days_of_week1",
        "days_of_week2"
      ],
      "time_of_day": "time_of_day1"
    },
    "type": "DBT_CORE",
    "paused": true,
    "created_at": "created_at",
    "output_model_names": [
      "output_model_name1",
      "output_model_name2"
    ],
    "created_by_id": "created_by_id",
    "transformation_config": {
      "project_id": "project_id",
      "name": "name2",
      "steps": [
        {
          "name": "name1",
          "command": "command1"
        },
        {
          "name": "name3",
          "command": "command3"
        }
      ]
    }
  }`

 quickstartResponse = `{
    "id": "transformation_id",
    "status": "status",
    "schedule": {
      "cron": [
        "cron1","cron2"
      ],
      "interval": 601,
      "smart_syncing": true,
      "schedule_type": "schedule_type1",
      "days_of_week": [
        "days_of_week1",
        "days_of_week2"
      ],
      "connection_ids": [
        "connection_id1",
        "connection_id2"
      ],
      "time_of_day": "time_of_day1"
    },
    "type": "QUICKSTART",
    "paused": true,
    "created_at": "created_at",
    "output_model_names": [
      "output_model_name1",
      "output_model_name2"
    ],
    "created_by_id": "created_by_id",
    "transformation_config": {
      "package_name": "package_name",
      "connection_ids": [
        "connection_id1",
        "connection_id2"
      ],
      "excluded_models": [
        "excluded_model1","excluded_model2"
      ],
      "upgrade_available": true,
      "configurable_variables": {
        "start_date": "2020-01-01",
        "use_full_refresh": "true"
      }
    }
  }`

 quickstartPatchedResponse = `{
    "id": "transformation_id",
    "status": "status",
    "schedule": {
      "cron": [
        "cron1","cron2"
      ],
      "smart_syncing": true,
      "schedule_type": "schedule_type1",
      "days_of_week": [
        "days_of_week1",
        "days_of_week2"
      ],
      "connection_ids": [
        "connection_id1",
        "connection_id2"
      ],
      "time_of_day": "14:00"
    },
    "type": "QUICKSTART",
    "paused": true,
    "created_at": "created_at",
    "output_model_names": [
      "output_model_name1",
      "output_model_name2"
    ],
    "created_by_id": "created_by_id",
    "transformation_config": {
      "package_name": "package_name",
      "connection_ids": [
        "connection_id1",
        "connection_id2"
      ],
      "excluded_models": [
        "excluded_model1","excluded_model2"
      ],
      "upgrade_available": true,
      "configurable_variables": {
        "start_date": "2020-01-01",
        "use_full_refresh": "true"
      }
    }
  }`
)

func setupMockClientTransformationGitResource(t *testing.T) {
    tfmock.MockClient().Reset()

    transformationGitPostHandler = tfmock.MockClient().When(http.MethodPost, "/v1/transformations").ThenCall(
        func(req *http.Request) (*http.Response, error) {
            body := tfmock.RequestBodyToJson(t, req)
            tfmock.AssertKeyExistsAndHasValue(t, body, "type", "DBT_CORE")
            tfmock.AssertKeyExistsAndHasValue(t, body, "paused", true)

            tfmock.AssertKeyExists(t, body, "transformation_config")
            config := body["transformation_config"].(map[string]interface{})
            tfmock.AssertKeyExistsAndHasValue(t, config, "project_id", "project_id")
            tfmock.AssertKeyExistsAndHasValue(t, config, "name", "name")

            steps := config["steps"].([]interface{})
            tfmock.AssertKeyExistsAndHasValue(t, steps[0].(map[string]interface{}), "name", "name1")
            tfmock.AssertKeyExistsAndHasValue(t, steps[0].(map[string]interface{}), "command", "command1")
            tfmock.AssertKeyExistsAndHasValue(t, steps[1].(map[string]interface{}), "name", "name2")
            tfmock.AssertKeyExistsAndHasValue(t, steps[1].(map[string]interface{}), "command", "command2")

            tfmock.AssertKeyExists(t, body, "schedule")
            schedule := body["schedule"].(map[string]interface{})
            tfmock.AssertKeyExistsAndHasValue(t, schedule, "interval", float64(601))
            tfmock.AssertKeyExistsAndHasValue(t, schedule, "smart_syncing", true)
            tfmock.AssertKeyExistsAndHasValue(t, schedule, "schedule_type", "schedule_type1")
            tfmock.AssertKeyExistsAndHasValue(t, schedule, "time_of_day", "time_of_day1")

            cron := schedule["cron"].([]interface{})
            tfmock.AssertEqual(t, len(cron), 2)
            tfmock.AssertEqual(t, cron[0], "cron1")
            tfmock.AssertEqual(t, cron[1], "cron2")

            connectionIds := schedule["connection_ids"].([]interface{})
            tfmock.AssertEqual(t, len(connectionIds), 2)
            tfmock.AssertEqual(t, connectionIds[0], "connection_id1")
            tfmock.AssertEqual(t, connectionIds[1], "connection_id2")

            daysOfWeek := schedule["days_of_week"].([]interface{})
            tfmock.AssertEqual(t, len(daysOfWeek), 2)
            tfmock.AssertEqual(t, daysOfWeek[0], "days_of_week1")
            tfmock.AssertEqual(t, daysOfWeek[1], "days_of_week2")

            transformationGitData = tfmock.CreateMapFromJsonString(t, gitResponse)
            return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", transformationGitData), nil
        },
    )

    transformationGitPatchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/transformations/transformation_id").ThenCall(
        func(req *http.Request) (*http.Response, error) {
            body := tfmock.RequestBodyToJson(t, req)
            tfmock.AssertKeyDoesNotExist(t, body, "type")
            tfmock.AssertKeyDoesNotExist(t, body, "paused")

            tfmock.AssertKeyExists(t, body, "transformation_config")
            config := body["transformation_config"].(map[string]interface{})
            tfmock.AssertKeyDoesNotExist(t, config, "project_id")
            tfmock.AssertKeyExistsAndHasValue(t, config, "name", "name2")
            steps := config["steps"].([]interface{})
            tfmock.AssertKeyExistsAndHasValue(t, steps[0].(map[string]interface{}), "name", "name1")
            tfmock.AssertKeyExistsAndHasValue(t, steps[0].(map[string]interface{}), "command", "command1")
            tfmock.AssertKeyExistsAndHasValue(t, steps[1].(map[string]interface{}), "name", "name3")
            tfmock.AssertKeyExistsAndHasValue(t, steps[1].(map[string]interface{}), "command", "command3")

            tfmock.AssertKeyDoesNotExist(t, body, "schedule")

            transformationGitData = tfmock.CreateMapFromJsonString(t, gitPatchedResponse)
            return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", transformationGitData), nil
        },
    )

    tfmock.MockClient().When(http.MethodGet, "/v1/transformations/transformation_id").ThenCall(
        func(req *http.Request) (*http.Response, error) {
            tfmock.AssertNotEmpty(t, transformationGitData)
            response := tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "", transformationGitData)
            return response, nil
        },
    )

    transformationGitDeleteHandler = tfmock.MockClient().When(http.MethodDelete, "/v1/transformations/transformation_id").ThenCall(
        func(req *http.Request) (*http.Response, error) {
            tfmock.AssertNotEmpty(t, transformationGitData)
            transformationGitData = nil
            response := tfmock.FivetranSuccessResponse(t, req, 200, "", nil)
            return response, nil
        },
    )
}

func setupMockClientTransformationQuickstartResource(t *testing.T) {
    tfmock.MockClient().Reset()

    transformationQuickstartPostHandler = tfmock.MockClient().When(http.MethodPost, "/v1/transformations").ThenCall(
        func(req *http.Request) (*http.Response, error) {
            body := tfmock.RequestBodyToJson(t, req)
            tfmock.AssertKeyExistsAndHasValue(t, body, "type", "QUICKSTART")
            tfmock.AssertKeyExistsAndHasValue(t, body, "paused", true)

            tfmock.AssertKeyExists(t, body, "transformation_config")
            config := body["transformation_config"].(map[string]interface{})
            tfmock.AssertKeyExistsAndHasValue(t, config, "package_name", "package_name")
            connectionIds := config["connection_ids"].([]interface{})
            tfmock.AssertEqual(t, len(connectionIds), 2)
            tfmock.AssertEqual(t, connectionIds[0], "connection_id1")
            tfmock.AssertEqual(t, connectionIds[1], "connection_id2")
            excludedModels := config["excluded_models"].([]interface{})
            tfmock.AssertEqual(t, len(excludedModels), 2)
            tfmock.AssertEqual(t, excludedModels[0], "excluded_model1")
            tfmock.AssertEqual(t, excludedModels[1], "excluded_model2")

            configurableVars := config["configurable_variables"].(map[string]interface{})
            tfmock.AssertKeyExistsAndHasValue(t, configurableVars, "start_date", "2020-01-01")
            tfmock.AssertKeyExistsAndHasValue(t, configurableVars, "use_full_refresh", "true")

            tfmock.AssertKeyExists(t, body, "schedule")
            schedule := body["schedule"].(map[string]interface{})
            tfmock.AssertKeyExistsAndHasValue(t, schedule, "interval", float64(601))
            tfmock.AssertKeyExistsAndHasValue(t, schedule, "smart_syncing", true)
            tfmock.AssertKeyExistsAndHasValue(t, schedule, "schedule_type", "schedule_type1")
            tfmock.AssertKeyExistsAndHasValue(t, schedule, "time_of_day", "time_of_day1")

            cron := schedule["cron"].([]interface{})
            tfmock.AssertEqual(t, len(cron), 2)
            tfmock.AssertEqual(t, cron[0], "cron1")
            tfmock.AssertEqual(t, cron[1], "cron2")

            daysOfWeek := schedule["days_of_week"].([]interface{})
            tfmock.AssertEqual(t, len(daysOfWeek), 2)
            tfmock.AssertEqual(t, daysOfWeek[0], "days_of_week1")
            tfmock.AssertEqual(t, daysOfWeek[1], "days_of_week2")

            transformationQuickstartData = tfmock.CreateMapFromJsonString(t, quickstartResponse)
            return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", transformationQuickstartData), nil
        },
    )

    transformationQuickstartPatchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/transformations/transformation_id").ThenCall(
        func(req *http.Request) (*http.Response, error) {
            body := tfmock.RequestBodyToJson(t, req)
            tfmock.AssertKeyDoesNotExist(t, body, "type")
            tfmock.AssertKeyDoesNotExist(t, body, "paused")

            tfmock.AssertKeyDoesNotExist(t, body, "transformation_config")

            tfmock.AssertKeyExists(t, body, "schedule")
            schedule := body["schedule"].(map[string]interface{})
            tfmock.AssertKeyDoesNotExist(t, schedule, "interval")
            tfmock.AssertKeyDoesNotExist(t, schedule, "smart_syncing")
            tfmock.AssertKeyDoesNotExist(t, schedule, "schedule_type")
            tfmock.AssertKeyExists(t, schedule, "time_of_day")
            tfmock.AssertKeyDoesNotExist(t, schedule, "cron")
            tfmock.AssertKeyDoesNotExist(t, schedule, "days_of_week")

            transformationQuickstartData = tfmock.CreateMapFromJsonString(t, quickstartPatchedResponse)
            return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", transformationQuickstartData), nil
        },
    )

    tfmock.MockClient().When(http.MethodGet, "/v1/transformations/transformation_id").ThenCall(
        func(req *http.Request) (*http.Response, error) {
            tfmock.AssertNotEmpty(t, transformationQuickstartData)
            response := tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "", transformationQuickstartData)
            return response, nil
        },
    )

    transformationQuickstartDeleteHandler = tfmock.MockClient().When(http.MethodDelete, "/v1/transformations/transformation_id").ThenCall(
        func(req *http.Request) (*http.Response, error) {
            tfmock.AssertNotEmpty(t, transformationQuickstartData)
            transformationQuickstartData = nil
            response := tfmock.FivetranSuccessResponse(t, req, 200, "", nil)
            return response, nil
        },
    )
}

func TestResourceTransformationGitMock(t *testing.T) {
    step1 := resource.TestStep{
        Config: `
        resource "fivetran_transformation" "transformation" {
            provider = fivetran-provider

            type = "DBT_CORE"
            paused = true

            schedule {
                cron = ["cron1","cron2"]
                interval = 601
                smart_syncing = true
                connection_ids = ["connection_id1", "connection_id2"]
                schedule_type = "schedule_type1"
                days_of_week = ["days_of_week1","days_of_week2"]
                time_of_day = "time_of_day1"
            }

            transformation_config {
                project_id = "project_id"
                name = "name"
                steps = [
                    {
                        name = "name1"
                        command = "command1"
                    },
                    {
                        name = "name2"
                        command = "command2"
                    }
                ]
            }
        }
        `,

        Check: resource.ComposeAggregateTestCheckFunc(
            func(s *terraform.State) error {
                tfmock.AssertEqual(t, transformationGitPostHandler.Interactions, 1)
                return nil
            },
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "id", "transformation_id"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "status", "status"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "created_at", "created_at"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "created_by_id", "created_by_id"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "type", "DBT_CORE"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "paused", "true"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "output_model_names.0", "output_model_name1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "output_model_names.1", "output_model_name2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.project_id", "project_id"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.name", "name"),
            resource.TestCheckNoResourceAttr("fivetran_transformation.transformation", "transformation_config.schema_name"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.steps.0.name", "name1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.steps.0.command", "command1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.steps.1.name", "name2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.steps.1.command", "command2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.smart_syncing", "true"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.interval", "601"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.schedule_type", "schedule_type1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.cron.0", "cron1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.cron.1", "cron2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.connection_ids.0", "connection_id1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.connection_ids.1", "connection_id2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.days_of_week.0", "days_of_week1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.days_of_week.1", "days_of_week2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.time_of_day", "time_of_day1"),
        ),
    }

    step2 := resource.TestStep{
        Config: `
        resource "fivetran_transformation" "transformation" {
            provider = fivetran-provider

            type = "DBT_CORE"
            paused = true

            schedule {
                cron = ["cron1","cron2"]
                interval = 601
                smart_syncing = true
                connection_ids = ["connection_id1", "connection_id2"]
                schedule_type = "schedule_type1"
                days_of_week = ["days_of_week1","days_of_week2"]
                time_of_day = "time_of_day1"
            }

            transformation_config {
                project_id = "project_id"
                name = "name2"
                steps = [
                    {
                        name = "name1"
                        command = "command1"
                    },
                    {
                        name = "name3"
                        command = "command3"
                    }
                ]
            }
        }
        `,

        Check: resource.ComposeAggregateTestCheckFunc(
            func(s *terraform.State) error {
                tfmock.AssertEqual(t, transformationGitPostHandler.Interactions, 1)
                return nil
            },
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "id", "transformation_id"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "status", "status"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "created_at", "created_at"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "created_by_id", "created_by_id"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "type", "DBT_CORE"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "paused", "true"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "output_model_names.0", "output_model_name1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "output_model_names.1", "output_model_name2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.project_id", "project_id"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.name", "name2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.steps.0.name", "name1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.steps.0.command", "command1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.steps.1.name", "name3"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.steps.1.command", "command3"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.smart_syncing", "true"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.interval", "601"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.schedule_type", "schedule_type1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.cron.0", "cron1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.cron.1", "cron2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.connection_ids.0", "connection_id1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.connection_ids.1", "connection_id2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.days_of_week.0", "days_of_week1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.days_of_week.1", "days_of_week2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.time_of_day", "time_of_day1"),
        ),
    }

    resource.Test(
        t,
        resource.TestCase{
            PreCheck: func() {
                setupMockClientTransformationGitResource(t)
            },
            ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
            CheckDestroy: func(s *terraform.State) error {
                tfmock.AssertEqual(t, transformationGitDeleteHandler.Interactions, 1)
                tfmock.AssertEmpty(t, transformationData)
                return nil
            },

            Steps: []resource.TestStep{
                step1,
                step2,
            },
        },
    )
}

func TestResourceTransformationQuickstartMock(t *testing.T) {
    step1 := resource.TestStep{
        Config: `
        resource "fivetran_transformation" "transformation" {
            provider = fivetran-provider

            type = "QUICKSTART"
            paused = true

            schedule {
                cron = ["cron1","cron2"]
                interval = 601
                smart_syncing = true
                schedule_type = "schedule_type1"
                days_of_week = ["days_of_week1","days_of_week2"]
                time_of_day = "time_of_day1"
            }

            transformation_config {
                package_name = "package_name"
                connection_ids = ["connection_id1", "connection_id2"]
                excluded_models = ["excluded_model1", "excluded_model2"]
                configurable_variables = {
                    start_date       = "2020-01-01"
                    use_full_refresh = "true"
                }
            }
        }
        `,

        Check: resource.ComposeAggregateTestCheckFunc(
            func(s *terraform.State) error {
                tfmock.AssertEqual(t, transformationQuickstartPostHandler.Interactions, 1)
                return nil
            },
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "id", "transformation_id"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "status", "status"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "created_at", "created_at"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "created_by_id", "created_by_id"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "type", "QUICKSTART"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "paused", "true"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "output_model_names.0", "output_model_name1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "output_model_names.1", "output_model_name2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.package_name", "package_name"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.connection_ids.0", "connection_id1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.connection_ids.1", "connection_id2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.excluded_models.0", "excluded_model1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.excluded_models.1", "excluded_model2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.upgrade_available", "true"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.configurable_variables.start_date", "2020-01-01"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.configurable_variables.use_full_refresh", "true"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.smart_syncing", "true"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.interval", "601"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.schedule_type", "schedule_type1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.cron.0", "cron1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.cron.1", "cron2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.days_of_week.0", "days_of_week1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.days_of_week.1", "days_of_week2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.time_of_day", "time_of_day1"),
        ),
    }

    step2 := resource.TestStep{
        Config: `
        resource "fivetran_transformation" "transformation" {
            provider = fivetran-provider

            type = "QUICKSTART"
            paused = true

            schedule {
                cron = ["cron1","cron2"]
                interval = 601
                smart_syncing = true
                schedule_type = "schedule_type1"
                days_of_week = ["days_of_week1","days_of_week2"]
                time_of_day = "14:00"
            }

            transformation_config {
                package_name = "package_name"
                connection_ids = ["connection_id1", "connection_id2"]
                excluded_models = ["excluded_model1", "excluded_model2"]
                configurable_variables = {
                    start_date       = "2020-01-01"
                    use_full_refresh = "true"
                }
            }
        }
        `,

        Check: resource.ComposeAggregateTestCheckFunc(
            func(s *terraform.State) error {
                tfmock.AssertEqual(t, transformationQuickstartPostHandler.Interactions, 1)
                return nil
            },
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "id", "transformation_id"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "status", "status"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "created_at", "created_at"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "created_by_id", "created_by_id"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "type", "QUICKSTART"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "paused", "true"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "output_model_names.0", "output_model_name1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "output_model_names.1", "output_model_name2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.package_name", "package_name"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.connection_ids.0", "connection_id1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.connection_ids.1", "connection_id2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.excluded_models.0", "excluded_model1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.excluded_models.1", "excluded_model2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.upgrade_available", "true"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.configurable_variables.start_date", "2020-01-01"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "transformation_config.configurable_variables.use_full_refresh", "true"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.smart_syncing", "true"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.interval", "601"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.schedule_type", "schedule_type1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.cron.0", "cron1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.cron.1", "cron2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.days_of_week.0", "days_of_week1"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.days_of_week.1", "days_of_week2"),
            resource.TestCheckResourceAttr("fivetran_transformation.transformation", "schedule.time_of_day", "14:00"),
        ),
    }

    resource.Test(
        t,
        resource.TestCase{
            PreCheck: func() {
                setupMockClientTransformationQuickstartResource(t)
            },
            ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
            CheckDestroy: func(s *terraform.State) error {
                tfmock.AssertEqual(t, transformationQuickstartDeleteHandler.Interactions, 1)
                return nil
            },

            Steps: []resource.TestStep{
                step1,
                step2,
            },
        },
    )
}
var (
    transformationSchemaNamePostHandler     *mock.Handler
    transformationSchemaNamePatchHandler    *mock.Handler
    transformationSchemaNameDeleteHandler   *mock.Handler
    transformationSchemaNameData            map[string]interface{}
    transformationSchemaNameLastPostBody    map[string]interface{}
    transformationSchemaNameLastPatchBody   map[string]interface{}
)

const transformationSchemaNameDefault = "quickstart_default"

// Keeps the transformation state on the mock server: POST stores schema_name (or the API default when it's
// omitted), PATCH applies schema_name, excluded_models and schedule.time_of_day.
func setupMockClientTransformationSchemaNameResource(t *testing.T) {
    tfmock.MockClient().Reset()
    transformationSchemaNameData = nil
    transformationSchemaNameLastPostBody = nil
    transformationSchemaNameLastPatchBody = nil

    transformationSchemaNamePostHandler = tfmock.MockClient().When(http.MethodPost, "/v1/transformations").ThenCall(
        func(req *http.Request) (*http.Response, error) {
            body := tfmock.RequestBodyToJson(t, req)
            transformationSchemaNameLastPostBody = body
            tfmock.AssertKeyExistsAndHasValue(t, body, "type", "QUICKSTART")

            data := tfmock.CreateMapFromJsonString(t, quickstartResponse)
            config := data["transformation_config"].(map[string]interface{})
            config["schema_name"] = transformationSchemaNameDefault
            if reqConfig, ok := body["transformation_config"].(map[string]interface{}); ok {
                if schemaName, ok := reqConfig["schema_name"]; ok {
                    config["schema_name"] = schemaName
                }
            }

            transformationSchemaNameData = data
            return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "Success", transformationSchemaNameData), nil
        },
    )

    transformationSchemaNamePatchHandler = tfmock.MockClient().When(http.MethodPatch, "/v1/transformations/transformation_id").ThenCall(
        func(req *http.Request) (*http.Response, error) {
            tfmock.AssertNotEmpty(t, transformationSchemaNameData)
            body := tfmock.RequestBodyToJson(t, req)
            transformationSchemaNameLastPatchBody = body

            if reqConfig, ok := body["transformation_config"].(map[string]interface{}); ok {
                config := transformationSchemaNameData["transformation_config"].(map[string]interface{})
                for _, key := range []string{"schema_name", "excluded_models"} {
                    if value, ok := reqConfig[key]; ok {
                        config[key] = value
                    }
                }
            }
            if reqSchedule, ok := body["schedule"].(map[string]interface{}); ok {
                if value, ok := reqSchedule["time_of_day"]; ok {
                    transformationSchemaNameData["schedule"].(map[string]interface{})["time_of_day"] = value
                }
            }

            return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "Success", transformationSchemaNameData), nil
        },
    )

    tfmock.MockClient().When(http.MethodGet, "/v1/transformations/transformation_id").ThenCall(
        func(req *http.Request) (*http.Response, error) {
            tfmock.AssertNotEmpty(t, transformationSchemaNameData)
            return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "", transformationSchemaNameData), nil
        },
    )

    transformationSchemaNameDeleteHandler = tfmock.MockClient().When(http.MethodDelete, "/v1/transformations/transformation_id").ThenCall(
        func(req *http.Request) (*http.Response, error) {
            tfmock.AssertNotEmpty(t, transformationSchemaNameData)
            transformationSchemaNameData = nil
            return tfmock.FivetranSuccessResponse(t, req, 200, "", nil), nil
        },
    )
}

func transformationSchemaNameConfig(timeOfDay string, excludedModels string, schemaName string) string {
    schemaNameLine := ""
    if schemaName != "" {
        schemaNameLine = `schema_name = "` + schemaName + `"`
    }
    return `
        resource "fivetran_transformation" "transformation" {
            provider = fivetran-provider

            type = "QUICKSTART"
            paused = true

            schedule {
                cron = ["cron1","cron2"]
                interval = 601
                smart_syncing = true
                schedule_type = "schedule_type1"
                days_of_week = ["days_of_week1","days_of_week2"]
                time_of_day = "` + timeOfDay + `"
            }

            transformation_config {
                package_name = "package_name"
                connection_ids = ["connection_id1", "connection_id2"]
                excluded_models = ` + excludedModels + `
                configurable_variables = {
                    start_date       = "2020-01-01"
                    use_full_refresh = "true"
                }
                ` + schemaNameLine + `
            }
        }
        `
}

func transformationPatchConfig(t *testing.T) map[string]interface{} {
    tfmock.AssertNotEmpty(t, transformationSchemaNameLastPatchBody)
    if config, ok := transformationSchemaNameLastPatchBody["transformation_config"].(map[string]interface{}); ok {
        return config
    }
    return map[string]interface{}{}
}

func TestResourceTransformationQuickstartSchemaNameMock(t *testing.T) {
    const resourceName = "fivetran_transformation.transformation"
    schemaNamePath := tfjsonpath.New("transformation_config").AtMapKey("schema_name")
    allModels := `["excluded_model1", "excluded_model2"]`

    // schema_name isn't set: nothing is sent, the default name the API returns is stored in state.
    step1 := resource.TestStep{
        Config: transformationSchemaNameConfig("time_of_day1", allModels, ""),
        Check: resource.ComposeAggregateTestCheckFunc(
            func(s *terraform.State) error {
                tfmock.AssertEqual(t, transformationSchemaNamePostHandler.Interactions, 1)
                tfmock.AssertKeyDoesNotExist(t, transformationSchemaNameLastPostBody["transformation_config"].(map[string]interface{}), "schema_name")
                return nil
            },
            resource.TestCheckResourceAttr(resourceName, "transformation_config.schema_name", transformationSchemaNameDefault),
        ),
    }

    // Another field changes while schema_name stays unset: the plan keeps the default name (not unknown)
    // and the PATCH doesn't carry schema_name.
    step2 := resource.TestStep{
        Config: transformationSchemaNameConfig("14:00", allModels, ""),
        ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
            plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
            plancheck.ExpectKnownValue(resourceName, schemaNamePath, knownvalue.StringExact(transformationSchemaNameDefault)),
        }},
        Check: resource.ComposeAggregateTestCheckFunc(
            func(s *terraform.State) error {
                tfmock.AssertEqual(t, transformationSchemaNamePatchHandler.Interactions, 1)
                tfmock.AssertKeyDoesNotExist(t, transformationPatchConfig(t), "schema_name")
                return nil
            },
            resource.TestCheckResourceAttr(resourceName, "transformation_config.schema_name", transformationSchemaNameDefault),
            resource.TestCheckResourceAttr(resourceName, "schedule.time_of_day", "14:00"),
        ),
    }

    // schema_name changes: updated in place with PATCH, not recreated.
    step3 := resource.TestStep{
        Config: transformationSchemaNameConfig("14:00", allModels, "custom_schema"),
        ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
            plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
            plancheck.ExpectKnownValue(resourceName, schemaNamePath, knownvalue.StringExact("custom_schema")),
        }},
        Check: resource.ComposeAggregateTestCheckFunc(
            func(s *terraform.State) error {
                tfmock.AssertEqual(t, transformationSchemaNamePostHandler.Interactions, 1)
                tfmock.AssertEqual(t, transformationSchemaNameDeleteHandler.Interactions, 0)
                tfmock.AssertEqual(t, transformationSchemaNamePatchHandler.Interactions, 2)
                tfmock.AssertKeyExistsAndHasValue(t, transformationPatchConfig(t), "schema_name", "custom_schema")
                return nil
            },
            resource.TestCheckResourceAttr(resourceName, "id", "transformation_id"),
            resource.TestCheckResourceAttr(resourceName, "transformation_config.schema_name", "custom_schema"),
        ),
    }

    // Another config field changes with schema_name unchanged: the PATCH doesn't carry schema_name.
    step4 := resource.TestStep{
        Config: transformationSchemaNameConfig("14:00", `["excluded_model1"]`, "custom_schema"),
        ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
            plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
        }},
        Check: resource.ComposeAggregateTestCheckFunc(
            func(s *terraform.State) error {
                tfmock.AssertEqual(t, transformationSchemaNamePatchHandler.Interactions, 3)
                config := transformationPatchConfig(t)
                tfmock.AssertKeyExists(t, config, "excluded_models")
                tfmock.AssertKeyDoesNotExist(t, config, "schema_name")
                return nil
            },
            resource.TestCheckResourceAttr(resourceName, "transformation_config.schema_name", "custom_schema"),
            resource.TestCheckResourceAttr(resourceName, "transformation_config.excluded_models.#", "1"),
        ),
    }

    // Re-applying the same config: no changes, no PATCH.
    step5 := resource.TestStep{
        Config: transformationSchemaNameConfig("14:00", `["excluded_model1"]`, "custom_schema"),
        ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
            plancheck.ExpectEmptyPlan(),
        }},
        Check: func(s *terraform.State) error {
            tfmock.AssertEqual(t, transformationSchemaNamePatchHandler.Interactions, 3)
            return nil
        },
    }

    // schema_name removed from config: the current name is kept, nothing to apply.
    step6 := resource.TestStep{
        Config: transformationSchemaNameConfig("14:00", `["excluded_model1"]`, ""),
        ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
            plancheck.ExpectEmptyPlan(),
        }},
        Check: resource.ComposeAggregateTestCheckFunc(
            func(s *terraform.State) error {
                tfmock.AssertEqual(t, transformationSchemaNamePatchHandler.Interactions, 3)
                return nil
            },
            resource.TestCheckResourceAttr(resourceName, "transformation_config.schema_name", "custom_schema"),
        ),
    }

    resource.Test(
        t,
        resource.TestCase{
            PreCheck: func() {
                setupMockClientTransformationSchemaNameResource(t)
            },
            ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
            CheckDestroy: func(s *terraform.State) error {
                tfmock.AssertEqual(t, transformationSchemaNameDeleteHandler.Interactions, 1)
                return nil
            },
            Steps: []resource.TestStep{
                step1,
                step2,
                step3,
                step4,
                step5,
                step6,
            },
        },
    )
}

func TestResourceTransformationQuickstartSchemaNameOnCreateMock(t *testing.T) {
    const resourceName = "fivetran_transformation.transformation"
    allModels := `["excluded_model1", "excluded_model2"]`

    step1 := resource.TestStep{
        Config: transformationSchemaNameConfig("time_of_day1", allModels, "my_schema"),
        Check: resource.ComposeAggregateTestCheckFunc(
            func(s *terraform.State) error {
                tfmock.AssertEqual(t, transformationSchemaNamePostHandler.Interactions, 1)
                tfmock.AssertKeyExistsAndHasValue(t, transformationSchemaNameLastPostBody["transformation_config"].(map[string]interface{}), "schema_name", "my_schema")
                return nil
            },
            resource.TestCheckResourceAttr(resourceName, "transformation_config.schema_name", "my_schema"),
        ),
    }

    step2 := resource.TestStep{
        Config: transformationSchemaNameConfig("time_of_day1", allModels, "my_schema"),
        ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
            plancheck.ExpectEmptyPlan(),
        }},
        Check: func(s *terraform.State) error {
            tfmock.AssertEqual(t, transformationSchemaNamePatchHandler.Interactions, 0)
            return nil
        },
    }

    resource.Test(
        t,
        resource.TestCase{
            PreCheck: func() {
                setupMockClientTransformationSchemaNameResource(t)
            },
            ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
            CheckDestroy: func(s *terraform.State) error {
                tfmock.AssertEqual(t, transformationSchemaNameDeleteHandler.Interactions, 1)
                return nil
            },
            Steps: []resource.TestStep{
                step1,
                step2,
            },
        },
    )
}

func TestResourceTransformationDbtCoreSchemaNameMock(t *testing.T) {
    step1 := resource.TestStep{
        Config: `
        resource "fivetran_transformation" "transformation" {
            provider = fivetran-provider

            type = "DBT_CORE"
            paused = true

            transformation_config {
                project_id = "project_id"
                name = "name"
                schema_name = "my_schema"
                steps = [
                    {
                        name = "name1"
                        command = "command1"
                    }
                ]
            }
        }
        `,
        ExpectError: regexp.MustCompile("The parameter `transformation_config.schema_name` can be set only for\\s+QUICKSTART type transformation"),
    }

    resource.Test(
        t,
        resource.TestCase{
            PreCheck: func() {
                setupMockClientTransformationGitResource(t)
            },
            ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
            CheckDestroy: func(s *terraform.State) error {
                tfmock.AssertEqual(t, transformationGitPostHandler.Interactions, 0)
                return nil
            },
            Steps: []resource.TestStep{
                step1,
            },
        },
    )
}
