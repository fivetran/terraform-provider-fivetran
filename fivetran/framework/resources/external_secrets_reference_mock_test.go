package resources_test

import (
	"encoding/json"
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

// esmReferenceMock is a connection or destination on a mock API that handles external secrets like
// Fivetran: the keys config is merged on update, the mapped fields are left out of config,
// a null external_secrets_manager_id turns external secrets off and needs every mapped field
// in config, and while external secrets are on a mapped field can only be sent as null.
type esmReferenceMock struct {
	t          *testing.T
	collection string // "connections" or "destinations"
	id         string
	service    string
	metadata   string

	config    map[string]interface{}
	managerId string
	keys      map[string]string
	exists    bool

	posts   []map[string]interface{}
	patches []map[string]interface{}
}

func (m *esmReferenceMock) response() map[string]interface{} {
	config := map[string]interface{}{}
	for k, v := range m.config {
		if _, mapped := m.keys[k]; mapped {
			continue
		}
		if k == "password" {
			v = "******"
		}
		config[k] = v
	}
	var managerId interface{}
	if m.managerId != "" {
		managerId = m.managerId
	}
	keys := map[string]interface{}{}
	for k, v := range m.keys {
		keys[k] = v
	}
	response := map[string]interface{}{
		"id":                           m.id,
		"group_id":                     "group_id",
		"service":                      m.service,
		"config":                       config,
		"external_secrets_manager_id":  managerId,
		"external_secrets_keys_config": keys,
		"setup_tests":                  []interface{}{},
	}
	if m.collection == "connections" {
		response["schema"] = m.service
		response["service_version"] = 1
		response["paused"] = true
		response["destination_schema_names"] = "FIVETRAN_NAMING"
		response["status"] = map[string]interface{}{
			"setup_state": "connected", "sync_state": "paused", "update_state": "on_schedule",
			"is_historical_sync": false, "tasks": []interface{}{}, "warnings": []interface{}{},
		}
	} else {
		response["region"] = "GCP_US_EAST4"
		response["time_zone_offset"] = "0"
		response["setup_status"] = "connected"
		response["daylight_saving_time_enabled"] = false
	}
	return response
}

func (m *esmReferenceMock) errorResponse(req *http.Request, status int, code, message string) *http.Response {
	body, _ := json.Marshal(map[string]interface{}{"code": code, "message": message})
	return mock.NewResponse(req, status, string(body))
}

func (m *esmReferenceMock) badRequest(req *http.Request, message string) (*http.Response, error) {
	return m.errorResponse(req, http.StatusBadRequest, "InvalidInput", message), nil
}

func (m *esmReferenceMock) apply(req *http.Request, body map[string]interface{}, create bool) (*http.Response, bool) {
	config, _ := body["config"].(map[string]interface{})
	keys, _ := body["external_secrets_keys_config"].(map[string]interface{})
	managerValue, managerSent := body["external_secrets_manager_id"]
	stateOn := m.managerId != ""
	for name := range keys {
		if value, ok := config[name]; ok && value != nil {
			resp, _ := m.badRequest(req, fmt.Sprintf("'%s' field in external_secrets_keys_config is duplicated in config section", name))
			return resp, false
		}
	}

	switch {
	case managerSent && managerValue == nil:
		// Turning external secrets off: every mapped field needs a value in config.
		for name := range m.keys {
			if value, ok := config[name]; !ok || value == nil {
				resp, _ := m.badRequest(req, fmt.Sprintf("'config.%s' field is expected", name))
				return resp, false
			}
		}
		m.managerId = ""
		m.keys = map[string]string{}
	case managerSent:
		m.managerId = managerValue.(string)
	case len(keys) > 0 && !stateOn && !create:
		resp, _ := m.badRequest(req, "external_secrets_manager_id is required when external_secrets_keys_config is provided")
		return resp, false
	}
	if m.managerId != "" && stateOn {
		for name, value := range config {
			if _, mapped := m.keys[name]; mapped && value != nil {
				resp, _ := m.badRequest(req, fmt.Sprintf("'config.%s' field is expected to be managed by external_secrets_keys_config", name))
				return resp, false
			}
		}
	}

	if m.config == nil {
		m.config = map[string]interface{}{}
	}
	for name, value := range config {
		if value == nil {
			delete(m.config, name)
			delete(m.keys, name)
			continue
		}
		m.config[name] = value
	}
	if m.keys == nil {
		m.keys = map[string]string{}
	}
	for name, key := range keys {
		m.keys[name] = key.(string)
		delete(m.config, name)
	}
	return nil, true
}

func (m *esmReferenceMock) setup() {
	m.config, m.managerId, m.keys, m.exists = nil, "", nil, false
	m.posts, m.patches = nil, nil
	client := tfmock.MockClient()
	client.Reset()
	metadataPath := "/v1/metadata/connector-types/" + m.service
	if m.collection == "destinations" {
		metadataPath = "/v1/metadata/destination-types/" + m.service
	}
	client.When(http.MethodGet, metadataPath).ThenCall(func(req *http.Request) (*http.Response, error) {
		return tfmock.FivetranSuccessResponse(m.t, req, http.StatusOK, "Success", tfmock.CreateMapFromJsonString(m.t, m.metadata)), nil
	})
	client.When(http.MethodGet, "/v1/"+m.collection+"/"+m.id).ThenCall(func(req *http.Request) (*http.Response, error) {
		if !m.exists {
			code := "NotFound_Connection"
			if m.collection == "destinations" {
				code = "NotFound_Destination"
			}
			return m.errorResponse(req, http.StatusNotFound, code, "not found"), nil
		}
		return tfmock.FivetranSuccessResponse(m.t, req, http.StatusOK, "Success", m.response()), nil
	})
	client.When(http.MethodPost, "/v1/"+m.collection).ThenCall(func(req *http.Request) (*http.Response, error) {
		body := tfmock.RequestBodyToJson(m.t, req)
		m.posts = append(m.posts, body)
		if resp, ok := m.apply(req, body, true); !ok {
			return resp, nil
		}
		m.exists = true
		return tfmock.FivetranSuccessResponse(m.t, req, http.StatusCreated, "Success", m.response()), nil
	})
	client.When(http.MethodPatch, "/v1/"+m.collection+"/"+m.id).ThenCall(func(req *http.Request) (*http.Response, error) {
		body := tfmock.RequestBodyToJson(m.t, req)
		m.patches = append(m.patches, body)
		if resp, ok := m.apply(req, body, false); !ok {
			return resp, nil
		}
		return tfmock.FivetranSuccessResponse(m.t, req, http.StatusOK, "Success", m.response()), nil
	})
	client.When(http.MethodDelete, "/v1/"+m.collection+"/"+m.id).ThenCall(func(req *http.Request) (*http.Response, error) {
		m.exists = false
		return tfmock.FivetranSuccessResponse(m.t, req, http.StatusOK, "Success", nil), nil
	})
}

// lastPatch returns the body of the last update and checks that the step sent exactly one.
func (m *esmReferenceMock) lastPatch(t *testing.T, before *int) map[string]interface{} {
	t.Helper()
	tfmock.AssertEqual(t, len(m.patches), *before+1)
	*before = len(m.patches)
	if len(m.patches) == 0 {
		return nil
	}
	return m.patches[len(m.patches)-1]
}

func patchConfig(body map[string]interface{}) map[string]interface{} {
	config, _ := body["config"].(map[string]interface{})
	return config
}

const postgresEsmMetadataResponse = `{
	"id": "%s",
	"name": "Postgres",
	"config": {
		"type": "object",
		"properties": {
			"host": {"type": "string"},
			"port": {"type": "integer"},
			"user": {"type": "string"},
			"password": {"type": "string", "format": "password", "nullable": true},
			"tunnel_password": {"type": "string", "format": "password", "nullable": true},
			"database": {"type": "string"}
		},
		"required": ["host", "password"]
	},
	"auth": {"type": "object", "properties": {}},
	"external_secrets_keys_config": {
		"type": "object",
		"properties": {
			"password": {"type": "string"},
			"tunnel_password": {"type": "string"}
		}
	}
}`

func connectionV2EsmConfig(service, body string) string {
	return fmt.Sprintf(`
resource "fivetran_connection_v2" "test" {
  provider = fivetran-provider
  service = %q
  group_id = "group_id"
  destination_schema_names = "FIVETRAN_NAMING"
  config = {
    host = "db.example.com"
    port = 5432
    user = "fivetran"
  }
%s
}`, service, body)
}

// TestResourceConnectionV2ExternalSecretsMock covers the lifecycle of a connection that reads its
// secrets from an External Secrets Manager: create with external secrets, change a key, add a
// key, move to another External Secrets Manager, clear a key, turn external secrets off and on
// again. Each step must apply without drift, which resource.Test checks with a plan after it.
func TestResourceConnectionV2ExternalSecretsMock(t *testing.T) {
	const service = "postgres_esm_lifecycle"
	const name = "fivetran_connection_v2.test"
	m := &esmReferenceMock{t: t, collection: "connections", id: "connection_id", service: service,
		metadata: fmt.Sprintf(postgresEsmMetadataResponse, service)}
	patches := 0
	esm := func(managerId, keys string) string {
		return connectionV2EsmConfig(service, fmt.Sprintf(`
  external_secrets_manager_id = %q
  external_secrets_keys_config = {
%s
  }`, managerId, keys))
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 m.setup,
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		CheckDestroy: func(s *terraform.State) error {
			if m.exists {
				return fmt.Errorf("connection still exists")
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				// Create: the mapped field is sent only in external_secrets_keys_config.
				Config: esm("esm_1", `    password = "prod/postgres/password"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, len(m.posts), 1)
						body := m.posts[0]
						tfmock.AssertKeyExistsAndHasValue(t, body, "external_secrets_manager_id", "esm_1")
						tfmock.AssertEqual(t, body["external_secrets_keys_config"], map[string]interface{}{"password": "prod/postgres/password"})
						tfmock.AssertKeyDoesNotExist(t, body["config"].(map[string]interface{}), "password")
						return nil
					},
					resource.TestCheckResourceAttr(name, "external_secrets_manager_id", "esm_1"),
					resource.TestCheckResourceAttr(name, "external_secrets_keys_config.password", "prod/postgres/password"),
					resource.TestCheckNoResourceAttr(name, "config.password"),
				),
			},
			{
				// Change a key: only the changed entry is sent, external secrets stay on.
				Config: esm("esm_1", `    password = "prod/postgres/password-v2"`),
				Check: func(s *terraform.State) error {
					body := m.lastPatch(t, &patches)
					tfmock.AssertKeyDoesNotExist(t, body, "external_secrets_manager_id")
					tfmock.AssertEqual(t, body["external_secrets_keys_config"], map[string]interface{}{"password": "prod/postgres/password-v2"})
					tfmock.AssertKeyDoesNotExist(t, body, "config")
					return nil
				},
			},
			{
				// Add a key: only the new entry is sent, the API merges it.
				Config: esm("esm_1", `    password = "prod/postgres/password-v2"
    tunnel_password = "prod/postgres/tunnel"`),
				Check: func(s *terraform.State) error {
					body := m.lastPatch(t, &patches)
					tfmock.AssertEqual(t, body["external_secrets_keys_config"], map[string]interface{}{"tunnel_password": "prod/postgres/tunnel"})
					return nil
				},
			},
			{
				// Move to another External Secrets Manager: the ID and every mapped field are sent.
				Config: esm("esm_2", `    password = "prod/postgres/password-v2"
    tunnel_password = "prod/postgres/tunnel"`),
				Check: func(s *terraform.State) error {
					body := m.lastPatch(t, &patches)
					tfmock.AssertKeyExistsAndHasValue(t, body, "external_secrets_manager_id", "esm_2")
					tfmock.AssertEqual(t, body["external_secrets_keys_config"], map[string]interface{}{
						"password": "prod/postgres/password-v2", "tunnel_password": "prod/postgres/tunnel"})
					return nil
				},
			},
			{
				// Move back and remove a key in the same update: the API merges the keys, so the
				// removed field is still cleared with a null in config.
				Config: esm("esm_1", `    password = "prod/postgres/password-v2"`),
				Check: func(s *terraform.State) error {
					body := m.lastPatch(t, &patches)
					tfmock.AssertKeyExistsAndHasValue(t, body, "external_secrets_manager_id", "esm_1")
					tfmock.AssertEqual(t, body["external_secrets_keys_config"], map[string]interface{}{"password": "prod/postgres/password-v2"})
					config := patchConfig(body)
					tfmock.AssertEqual(t, len(config), 1)
					tfmock.AssertKeyExistsAndHasValue(t, config, "tunnel_password", nil)
					return nil
				},
			},
			{
				// Add the key back on the same External Secrets Manager.
				Config: esm("esm_1", `    password = "prod/postgres/password-v2"
    tunnel_password = "prod/postgres/tunnel"`),
				Check: func(s *terraform.State) error {
					body := m.lastPatch(t, &patches)
					tfmock.AssertKeyDoesNotExist(t, body, "external_secrets_manager_id")
					tfmock.AssertEqual(t, body["external_secrets_keys_config"], map[string]interface{}{"tunnel_password": "prod/postgres/tunnel"})
					return nil
				},
			},
			{
				// Remove a key while external secrets stay on: the field is cleared with a null in config.
				Config: esm("esm_1", `    password = "prod/postgres/password-v2"`),
				Check: func(s *terraform.State) error {
					body := m.lastPatch(t, &patches)
					tfmock.AssertKeyDoesNotExist(t, body, "external_secrets_keys_config")
					config := patchConfig(body)
					tfmock.AssertEqual(t, len(config), 1)
					tfmock.AssertKeyExistsAndHasValue(t, config, "tunnel_password", nil)
					return nil
				},
			},
			{
				// Turn external secrets off: the ID is sent as null and the field with its value.
				Config: strings.Replace(connectionV2EsmConfig(service, ""), `user = "fivetran"`, `user = "fivetran"
    password = "real-password"`, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						body := m.lastPatch(t, &patches)
						tfmock.AssertKeyExistsAndHasValue(t, body, "external_secrets_manager_id", nil)
						tfmock.AssertKeyDoesNotExist(t, body, "external_secrets_keys_config")
						tfmock.AssertKeyExistsAndHasValue(t, patchConfig(body), "password", "real-password")
						return nil
					},
					resource.TestCheckNoResourceAttr(name, "external_secrets_manager_id"),
					resource.TestCheckNoResourceAttr(name, "external_secrets_keys_config.%"),
					resource.TestCheckResourceAttr(name, "config.password", "real-password"),
				),
			},
			{
				// Turn external secrets on again: the field leaves config without being sent as null.
				Config: esm("esm_1", `    password = "prod/postgres/password"`),
				Check: func(s *terraform.State) error {
					body := m.lastPatch(t, &patches)
					tfmock.AssertKeyExistsAndHasValue(t, body, "external_secrets_manager_id", "esm_1")
					tfmock.AssertEqual(t, body["external_secrets_keys_config"], map[string]interface{}{"password": "prod/postgres/password"})
					tfmock.AssertKeyDoesNotExist(t, body, "config")
					return nil
				},
			},
		},
	})
}

// TestResourceConnectionV2ExternalSecretsImportMock imports a connection that already reads its
// secrets from an External Secrets Manager. The mapped field isn't in config, and the matching
// configuration plans no change.
func TestResourceConnectionV2ExternalSecretsImportMock(t *testing.T) {
	const service = "postgres_esm_import"
	const name = "fivetran_connection_v2.test"
	m := &esmReferenceMock{t: t, collection: "connections", id: "connection_id", service: service,
		metadata: fmt.Sprintf(postgresEsmMetadataResponse, service)}
	config := connectionV2EsmConfig(service, `
  external_secrets_manager_id = "esm_1"
  external_secrets_keys_config = {
    password = "prod/postgres/password"
  }`)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			m.setup()
			m.exists = true
			m.config = map[string]interface{}{"host": "db.example.com", "port": float64(5432), "user": "fivetran"}
			m.managerId = "esm_1"
			m.keys = map[string]string{"password": "prod/postgres/password"}
		},
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             config,
				ResourceName:       name,
				ImportState:        true,
				ImportStateId:      "connection_id",
				ImportStatePersist: true,
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					attrs := states[0].Attributes
					tfmock.AssertEqual(t, attrs["external_secrets_manager_id"], "esm_1")
					tfmock.AssertEqual(t, attrs["external_secrets_keys_config.password"], "prod/postgres/password")
					_, hasPassword := attrs["config.password"]
					tfmock.AssertEqual(t, hasPassword, false)
					return nil
				},
			},
			{
				Config:   config,
				PlanOnly: true,
			},
		},
	})
}

// TestResourceConnectionV2ExternalSecretsValidationMock checks the plan-time errors.
func TestResourceConnectionV2ExternalSecretsValidationMock(t *testing.T) {
	const service = "postgres_esm_validation"
	m := &esmReferenceMock{t: t, collection: "connections", id: "connection_id", service: service,
		metadata: fmt.Sprintf(postgresEsmMetadataResponse, service)}
	planError := func(body, expected string) resource.TestStep {
		return resource.TestStep{
			Config:      connectionV2EsmConfig(service, body),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(expected),
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 m.setup,
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			planError(`
  external_secrets_keys_config = { password = "key" }`, "requires external_secrets_manager_id"),
			planError(`
  external_secrets_manager_id = "esm_1"`, "requires external_secrets_keys_config"),
			planError(`
  external_secrets_manager_id = "esm_1"
  external_secrets_keys_config = {}`, "at least 1"),
			planError(`
  config_secrets = { password = "secret" }
  config_secrets_version = 1
  external_secrets_manager_id = "esm_1"
  external_secrets_keys_config = { password = "key" }`, `"password" is set in both config_secrets and`),
			planError(`
  external_secrets_manager_id = "esm_1"
  external_secrets_keys_config = { password = "key", database = "key" }`, `Field "database" can't be read from an External Secrets`),
			planError(`
  config_secrets = { tunnel_password = "secret" }
  config_secrets_version = 1
  external_secrets_manager_id = "esm_1"
  external_secrets_keys_config = { password = "key" }`, `Field "tunnel_password" is read from the External Secrets`),
		},
	})
}

// TestResourceConnectionV2ExternalSecretsTurnOffValidationMock checks that turning external
// secrets off without a value for a mapped field fails at plan time.
func TestResourceConnectionV2ExternalSecretsTurnOffValidationMock(t *testing.T) {
	const service = "postgres_esm_turn_off"
	m := &esmReferenceMock{t: t, collection: "connections", id: "connection_id", service: service,
		metadata: fmt.Sprintf(postgresEsmMetadataResponse, service)}

	resource.Test(t, resource.TestCase{
		PreCheck:                 m.setup,
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: connectionV2EsmConfig(service, `
  external_secrets_manager_id = "esm_1"
  external_secrets_keys_config = { password = "key" }`),
			},
			{
				Config:      connectionV2EsmConfig(service, ""),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s)Removing external_secrets_manager_id turns external secrets off.*"password"`),
			},
		},
	})
}

const snowflakeEsmMetadataResponse = `{
	"id": "%s",
	"name": "Snowflake",
	"supported_regions": ["GCP_US_EAST4"],
	"config": {
		"type": "object",
		"properties": {
			"host": {"type": "string"},
			"user": {"type": "string"},
			"password": {"type": "string", "format": "password", "nullable": true},
			"private_key": {"type": "string", "format": "password", "nullable": true},
			"database": {"type": "string"}
		},
		"required": ["host", "password"]
	},
	"external_secrets_keys_config": {
		"type": "object",
		"properties": {
			"password": {"type": "string"},
			"private_key": {"type": "string"}
		}
	}
}`

func destinationV2EsmConfig(service, configExtra, body string) string {
	return fmt.Sprintf(`
resource "fivetran_destination_v2" "test" {
  provider = fivetran-provider
  service = %q
  group_id = "group_id"
  time_zone_offset = "0"
  region = "GCP_US_EAST4"
  config = {
    host = "account.snowflakecomputing.com"
    user = "fivetran"
%s
  }
%s
}`, service, configExtra, body)
}

// TestResourceDestinationV2ExternalSecretsMock covers a destination that reads its secrets from an
// External Secrets Manager: create with external secrets, change a key, move to another External
// Secrets Manager, and turn external secrets off with the value in config_secrets.
func TestResourceDestinationV2ExternalSecretsMock(t *testing.T) {
	const service = "snowflake_esm_lifecycle"
	const name = "fivetran_destination_v2.test"
	m := &esmReferenceMock{t: t, collection: "destinations", id: "destination_id", service: service,
		metadata: fmt.Sprintf(snowflakeEsmMetadataResponse, service)}
	patches := 0
	esm := func(managerId, key string) string {
		return destinationV2EsmConfig(service, "", fmt.Sprintf(`
  external_secrets_manager_id = %q
  external_secrets_keys_config = { password = %q }`, managerId, key))
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 m.setup,
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: esm("esm_1", "snowflake/password"),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, len(m.posts), 1)
						body := m.posts[0]
						tfmock.AssertKeyExistsAndHasValue(t, body, "external_secrets_manager_id", "esm_1")
						tfmock.AssertEqual(t, body["external_secrets_keys_config"], map[string]interface{}{"password": "snowflake/password"})
						tfmock.AssertKeyDoesNotExist(t, body["config"].(map[string]interface{}), "password")
						return nil
					},
					resource.TestCheckResourceAttr(name, "external_secrets_manager_id", "esm_1"),
					resource.TestCheckResourceAttr(name, "external_secrets_keys_config.password", "snowflake/password"),
				),
			},
			{
				Config: esm("esm_1", "snowflake/password-v2"),
				Check: func(s *terraform.State) error {
					body := m.lastPatch(t, &patches)
					tfmock.AssertKeyDoesNotExist(t, body, "external_secrets_manager_id")
					tfmock.AssertEqual(t, body["external_secrets_keys_config"], map[string]interface{}{"password": "snowflake/password-v2"})
					// go-fivetran sends config as null in every destination update.
					tfmock.AssertEqual(t, body["config"], nil)
					return nil
				},
			},
			{
				Config: esm("esm_2", "snowflake/password-v2"),
				Check: func(s *terraform.State) error {
					body := m.lastPatch(t, &patches)
					tfmock.AssertKeyExistsAndHasValue(t, body, "external_secrets_manager_id", "esm_2")
					tfmock.AssertEqual(t, body["external_secrets_keys_config"], map[string]interface{}{"password": "snowflake/password-v2"})
					return nil
				},
			},
			{
				// config_secrets is otherwise sent only when its version changes; turning external
				// secrets off sends the previously mapped field.
				Config: destinationV2EsmConfig(service, "", `
  config_secrets = { password = "real-password" }`),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						body := m.lastPatch(t, &patches)
						tfmock.AssertKeyExistsAndHasValue(t, body, "external_secrets_manager_id", nil)
						tfmock.AssertKeyExistsAndHasValue(t, patchConfig(body), "password", "real-password")
						return nil
					},
					resource.TestCheckNoResourceAttr(name, "external_secrets_manager_id"),
					resource.TestCheckNoResourceAttr(name, "external_secrets_keys_config.%"),
				),
			},
		},
	})
}

// TestResourceDestinationV2ExternalSecretsValidationMock checks the plan-time errors.
func TestResourceDestinationV2ExternalSecretsValidationMock(t *testing.T) {
	const service = "snowflake_esm_validation"
	m := &esmReferenceMock{t: t, collection: "destinations", id: "destination_id", service: service,
		metadata: fmt.Sprintf(snowflakeEsmMetadataResponse, service)}
	planError := func(configExtra, body, expected string) resource.TestStep {
		return resource.TestStep{
			Config:      destinationV2EsmConfig(service, configExtra, body),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(expected),
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 m.setup,
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			planError(`    password = "secret"`, `
  external_secrets_manager_id = "esm_1"
  external_secrets_keys_config = { password = "key" }`, `"password" is set in both config and`),
			planError(`    password = "secret"`, `
  external_secrets_keys_config = { private_key = "key" }`, "requires external_secrets_manager_id"),
			planError("", `
  external_secrets_manager_id = "esm_1"
  external_secrets_keys_config = { database = "key" }`, `Field "database" can't be read from an External Secrets`),
			planError(`    private_key = "secret"`, `
  external_secrets_manager_id = "esm_1"
  external_secrets_keys_config = { password = "key" }`, `Field "private_key" is read from the External Secrets`),
		},
	})
}
