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

type esmMock struct {
	post, patch, del, accountInfo, entities *mock.Handler
	data                                    map[string]interface{}
	patchBodies                             []map[string]interface{}
	deleteFailures                          int
}

func setupEsmMock(t *testing.T, createResponse string) *esmMock {
	t.Helper()
	tfmock.MockClient().Reset()
	m := &esmMock{}

	m.post = tfmock.MockClient().When(http.MethodPost, "/v1/external-secrets-managers").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			m.data = tfmock.CreateMapFromJsonString(t, createResponse)
			return tfmock.FivetranSuccessResponse(t, req, http.StatusCreated, "", m.data), nil
		},
	)
	tfmock.MockClient().When(http.MethodGet, "/v1/external-secrets-managers/esm_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "", m.data), nil
		},
	)
	m.patch = tfmock.MockClient().When(http.MethodPatch, "/v1/external-secrets-managers/esm_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			body := tfmock.RequestBodyToJson(t, req)
			m.patchBodies = append(m.patchBodies, body)
			config := m.data["config"].(map[string]interface{})
			for k, v := range body["config"].(map[string]interface{}) {
				if v == nil {
					delete(config, k)
				} else {
					config[k] = v
				}
			}
			m.data["updated_at"] = fmt.Sprintf("2026-12-14T10:0%d:00Z", len(m.patchBodies))
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "", m.data), nil
		},
	)
	m.del = tfmock.MockClient().When(http.MethodDelete, "/v1/external-secrets-managers/esm_id").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			if m.deleteFailures > 0 {
				m.deleteFailures--
				return mock.NewResponse(req, http.StatusBadRequest,
					`{"code":"InvalidInput","message":"External secrets manager is used by 1 connection(s) and 0 destination(s)"}`), nil
			}
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "", nil), nil
		},
	)
	m.entities = tfmock.MockClient().When(http.MethodGet, "/v1/external-secrets-managers/esm_id/entities").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "", tfmock.CreateMapFromJsonString(t, `{
				"items": [{"id": "conn_id", "type": "SOURCE", "name": "my_postgres", "secret_manager_id": "esm_id"}]
			}`)), nil
		},
	)
	m.accountInfo = tfmock.MockClient().When(http.MethodGet, "/v1/account/info").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "", tfmock.CreateMapFromJsonString(t, `{
				"account_id": "account_id", "account_name": "Account", "user_id": "user_id"
			}`)), nil
		},
	)
	return m
}

const esmAwsCreateResponse = `{
	"id": "esm_id",
	"type": "AWS_SECRET_MANAGER",
	"name": "aws_esm",
	"is_hybrid_deployment": false,
	"created_at": "2026-12-14T10:00:00Z",
	"updated_at": "2026-12-14T10:00:00Z",
	"config": {"role_arn": "arn:aws:iam::123:role/one"}
}`

func TestResourceExternalSecretsManagerAwsMock(t *testing.T) {
	var m *esmMock
	config := func(roleArn string) string {
		return fmt.Sprintf(`
		resource "fivetran_external_secrets_manager" "esm" {
			provider = fivetran-provider
			type = "AWS_SECRET_MANAGER"
			name = "aws_esm"
			config = {
				role_arn = "%s"
			}
		}`, roleArn)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { m = setupEsmMock(t, esmAwsCreateResponse) },
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		CheckDestroy: func(s *terraform.State) error {
			tfmock.AssertEqual(t, m.del.Interactions, 1)
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: config("arn:aws:iam::123:role/one"),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, m.post.Interactions, 1)
						// The API didn't return external_id, so it is read from the account.
						tfmock.AssertEqual(t, m.accountInfo.Interactions > 0, true)
						return nil
					},
					resource.TestCheckResourceAttr("fivetran_external_secrets_manager.esm", "id", "esm_id"),
					resource.TestCheckResourceAttr("fivetran_external_secrets_manager.esm", "is_hybrid_deployment", "false"),
					resource.TestCheckResourceAttr("fivetran_external_secrets_manager.esm", "config.role_arn", "arn:aws:iam::123:role/one"),
					resource.TestCheckResourceAttr("fivetran_external_secrets_manager.esm", "config.external_id", "account_id"),
					resource.TestCheckNoResourceAttr("fivetran_external_secrets_manager.esm", "config.vault_url"),
				),
			},
			{
				Config: config("arn:aws:iam::123:role/two"),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, m.patch.Interactions, 1)
						tfmock.AssertEqual(t, m.post.Interactions, 1)
						body := m.patchBodies[0]
						tfmock.AssertKeyDoesNotExist(t, body, "name")
						tfmock.AssertKeyDoesNotExist(t, body, "type")
						cfg := body["config"].(map[string]interface{})
						tfmock.AssertEqual(t, cfg["role_arn"], "arn:aws:iam::123:role/two")
						tfmock.AssertEqual(t, len(cfg), 1)
						return nil
					},
					resource.TestCheckResourceAttr("fivetran_external_secrets_manager.esm", "config.role_arn", "arn:aws:iam::123:role/two"),
					resource.TestCheckResourceAttr("fivetran_external_secrets_manager.esm", "config.external_id", "account_id"),
					resource.TestCheckResourceAttr("fivetran_external_secrets_manager.esm", "updated_at", "2026-12-14T10:01:00Z"),
				),
			},
			{
				ResourceName:      "fivetran_external_secrets_manager.esm",
				ImportState:       true,
				ImportStateId:     "esm_id",
				ImportStateVerify: true,
			},
		},
	})
}

const esmVaultCreateResponse = `{
	"id": "esm_id",
	"type": "HASHICORP_VAULT",
	"name": "vault_esm",
	"is_hybrid_deployment": true,
	"created_at": "2026-12-14T10:00:00Z",
	"updated_at": "2026-12-14T10:00:00Z",
	"config": {
		"vault_address": "https://vault.example.com",
		"vault_auth_method": "KUBERNETES_JWT_OIDC",
		"vault_role": "fivetran",
		"vault_path": "auth/jwt",
		"vault_mount": "secret",
		"namespace": "team"
	}
}`

func TestResourceExternalSecretsManagerClearFieldMock(t *testing.T) {
	var m *esmMock
	base := `
		resource "fivetran_external_secrets_manager" "esm" {
			provider = fivetran-provider
			type = "HASHICORP_VAULT"
			name = "vault_esm"
			is_hybrid_deployment = true
			config = {
				vault_address = "https://vault.example.com"
				vault_auth_method = "KUBERNETES_JWT_OIDC"
				vault_role = "fivetran"
				vault_path = "auth/jwt"
				mount = "secret"
				%s
			}
		}`

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { m = setupEsmMock(t, esmVaultCreateResponse) },
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		CheckDestroy: func(s *terraform.State) error {
			tfmock.AssertEqual(t, m.del.Interactions, 1)
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(base, `namespace = "team"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, m.accountInfo.Interactions, 0)
						return nil
					},
					// The response uses vault_mount; the plan uses mount. No diff on refresh.
					resource.TestCheckResourceAttr("fivetran_external_secrets_manager.esm", "config.mount", "secret"),
					resource.TestCheckResourceAttr("fivetran_external_secrets_manager.esm", "config.namespace", "team"),
					resource.TestCheckNoResourceAttr("fivetran_external_secrets_manager.esm", "config.external_id"),
				),
			},
			{
				Config: fmt.Sprintf(base, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, m.patch.Interactions, 1)
						cfg := m.patchBodies[0]["config"].(map[string]interface{})
						v, ok := cfg["namespace"]
						tfmock.AssertEqual(t, ok, true)
						tfmock.AssertEqual(t, v, nil)
						return nil
					},
					resource.TestCheckNoResourceAttr("fivetran_external_secrets_manager.esm", "config.namespace"),
					resource.TestCheckResourceAttr("fivetran_external_secrets_manager.esm", "config.vault_address", "https://vault.example.com"),
				),
			},
		},
	})
}

func TestResourceExternalSecretsManagerDriftMock(t *testing.T) {
	var m *esmMock
	cfg := `
		resource "fivetran_external_secrets_manager" "esm" {
			provider = fivetran-provider
			type = "AWS_SECRET_MANAGER"
			name = "aws_esm"
			config = {
				role_arn = "arn:aws:iam::123:role/one"
			}
		}`

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { m = setupEsmMock(t, esmAwsCreateResponse) },
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: cfg},
			{
				// Changed outside Terraform: the next plan sets it back.
				PreConfig: func() {
					m.data["config"].(map[string]interface{})["role_arn"] = "arn:aws:iam::123:role/changed"
				},
				Config: cfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, m.patch.Interactions, 1)
						return nil
					},
					resource.TestCheckResourceAttr("fivetran_external_secrets_manager.esm", "config.role_arn", "arn:aws:iam::123:role/one"),
				),
			},
			{
				// Replacing the name creates a new instance.
				Config: `
				resource "fivetran_external_secrets_manager" "esm" {
					provider = fivetran-provider
					type = "AWS_SECRET_MANAGER"
					name = "aws_esm_renamed"
					config = {
						role_arn = "arn:aws:iam::123:role/one"
					}
				}`,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestResourceExternalSecretsManagerDeleteInUseMock(t *testing.T) {
	var m *esmMock
	cfg := `
		resource "fivetran_external_secrets_manager" "esm" {
			provider = fivetran-provider
			type = "AWS_SECRET_MANAGER"
			name = "aws_esm"
			config = {
				role_arn = "arn:aws:iam::123:role/one"
			}
		}`

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { m = setupEsmMock(t, esmAwsCreateResponse) },
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: cfg},
			{
				PreConfig:   func() { m.deleteFailures = 1 },
				Config:      cfg,
				Destroy:     true,
				ExpectError: regexp.MustCompile(`(?s)is used by:.*connection "my_postgres" \(conn_id\)`),
			},
		},
	})
}

func TestResourceExternalSecretsManagerValidationMock(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { setupEsmMock(t, esmAwsCreateResponse) },
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
				resource "fivetran_external_secrets_manager" "esm" {
					provider = fivetran-provider
					type = "AZURE_KEY_VAULT"
					name = "azure_esm"
					config = {
						vault_url = "https://my-vault.vault.azure.net/"
						role_arn = "arn:aws:iam::123:role/one"
					}
				}`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("`role_arn` can't be set for type AZURE_KEY_VAULT"),
			},
			{
				Config: `
				resource "fivetran_external_secrets_manager" "esm" {
					provider = fivetran-provider
					type = "AWS_SECRET_MANAGER"
					name = "aws_esm"
					config = {}
				}`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("`role_arn` is required for type AWS_SECRET_MANAGER"),
			},
			{
				Config: `
				resource "fivetran_external_secrets_manager" "esm" {
					provider = fivetran-provider
					type = "HASHICORP_VAULT"
					name = "vault_esm"
					config = {
						vault_address = "https://vault.example.com"
						vault_auth_method = "TOKEN"
					}
				}`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`value must be one of`),
			},
			{
				Config: `
				resource "fivetran_external_secrets_manager" "esm" {
					provider = fivetran-provider
					type = "HASHICORP_VAULT"
					name = "vault_esm"
					config = {
						vault_address = "https://vault.example.com"
						namespace = ""
					}
				}`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s)config.namespace.*length must be at least 1`),
			},
		},
	})
}

func TestResourceExternalSecretsManagerUnknownConfigValueMock(t *testing.T) {
	var m *esmMock
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { m = setupEsmMock(t, esmAwsCreateResponse) },
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// vault_url is unknown at plan time and resolves to null, so validation must not reject it.
				Config: `
				resource "terraform_data" "later" {
					input = null
				}

				resource "fivetran_external_secrets_manager" "esm" {
					provider = fivetran-provider
					type = "AWS_SECRET_MANAGER"
					name = "aws_esm"
					config = {
						role_arn = "arn:aws:iam::123:role/one"
						vault_url = terraform_data.later.output
					}
				}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, m.post.Interactions, 1)
						return nil
					},
					resource.TestCheckNoResourceAttr("fivetran_external_secrets_manager.esm", "config.vault_url"),
				),
			},
		},
	})
}
