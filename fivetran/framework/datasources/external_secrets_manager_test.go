package datasources_test

import (
	"net/http"
	"testing"

	"github.com/fivetran/go-fivetran/tests/mock"
	tfmock "github.com/fivetran/terraform-provider-fivetran/fivetran/tests/mock"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestDataSourceExternalSecretsManagerMock(t *testing.T) {
	var handler *mock.Handler
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tfmock.MockClient().Reset()
			handler = tfmock.MockClient().When(http.MethodGet, "/v1/external-secrets-managers/esm_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "", tfmock.CreateMapFromJsonString(t, `{
						"id": "esm_id",
						"type": "AZURE_KEY_VAULT",
						"name": "azure_esm",
						"is_hybrid_deployment": false,
						"created_at": "2026-12-14T10:00:00Z",
						"updated_at": "2026-12-14T11:00:00Z",
						"config": {
							"azure_key_vault_url": "https://my-vault.vault.azure.net/",
							"tenant_id": "tenant"
						}
					}`)), nil
				},
			)
		},
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
				data "fivetran_external_secrets_manager" "esm" {
					provider = fivetran-provider
					id = "esm_id"
				}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, handler.Interactions > 0, true)
						return nil
					},
					resource.TestCheckResourceAttr("data.fivetran_external_secrets_manager.esm", "type", "AZURE_KEY_VAULT"),
					resource.TestCheckResourceAttr("data.fivetran_external_secrets_manager.esm", "name", "azure_esm"),
					resource.TestCheckResourceAttr("data.fivetran_external_secrets_manager.esm", "is_hybrid_deployment", "false"),
					resource.TestCheckResourceAttr("data.fivetran_external_secrets_manager.esm", "updated_at", "2026-12-14T11:00:00Z"),
					resource.TestCheckResourceAttr("data.fivetran_external_secrets_manager.esm", "config.vault_url", "https://my-vault.vault.azure.net/"),
					resource.TestCheckResourceAttr("data.fivetran_external_secrets_manager.esm", "config.tenant_id", "tenant"),
					resource.TestCheckNoResourceAttr("data.fivetran_external_secrets_manager.esm", "config.role_arn"),
				),
			},
		},
	})
}

func TestDataSourceExternalSecretsManagersMock(t *testing.T) {
	var handler *mock.Handler
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tfmock.MockClient().Reset()
			handler = tfmock.MockClient().When(http.MethodGet, "/v1/external-secrets-managers").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					if req.URL.Query().Get("cursor") == "" {
						return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "", tfmock.CreateMapFromJsonString(t, `{
							"items": [{"id": "esm_1", "type": "AWS_SECRET_MANAGER", "name": "one", "is_hybrid_deployment": false,
								"created_at": "c1", "updated_at": "u1"}],
							"next_cursor": "page2"
						}`)), nil
					}
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "", tfmock.CreateMapFromJsonString(t, `{
						"items": [{"id": "esm_2", "type": "HASHICORP_VAULT", "name": "two", "is_hybrid_deployment": true,
							"created_at": "c2", "updated_at": "u2"}],
						"next_cursor": null
					}`)), nil
				},
			)
		},
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
				data "fivetran_external_secrets_managers" "all" {
					provider = fivetran-provider
				}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, handler.Interactions >= 2, true)
						return nil
					},
					resource.TestCheckResourceAttr("data.fivetran_external_secrets_managers.all", "items.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs("data.fivetran_external_secrets_managers.all", "items.*", map[string]string{
						"id": "esm_1", "type": "AWS_SECRET_MANAGER", "name": "one", "is_hybrid_deployment": "false",
					}),
					resource.TestCheckTypeSetElemNestedAttrs("data.fivetran_external_secrets_managers.all", "items.*", map[string]string{
						"id": "esm_2", "type": "HASHICORP_VAULT", "name": "two", "is_hybrid_deployment": "true",
					}),
				),
			},
		},
	})
}

func TestDataSourceAccountMock(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tfmock.MockClient().Reset()
			tfmock.MockClient().When(http.MethodGet, "/v1/account/info").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "", tfmock.CreateMapFromJsonString(t, `{
						"account_id": "account_id", "account_name": "Account", "user_id": "user_id"
					}`)), nil
				},
			)
		},
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
				data "fivetran_account" "current" {
					provider = fivetran-provider
				}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.fivetran_account.current", "id", "account_id"),
					resource.TestCheckResourceAttr("data.fivetran_account.current", "account_id", "account_id"),
					resource.TestCheckResourceAttr("data.fivetran_account.current", "account_name", "Account"),
					resource.TestCheckResourceAttr("data.fivetran_account.current", "user_id", "user_id"),
				),
			},
		},
	})
}

func TestDataSourceExternalSecretsManagerAwsExternalIdMock(t *testing.T) {
	var accountInfo *mock.Handler
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tfmock.MockClient().Reset()
			tfmock.MockClient().When(http.MethodGet, "/v1/external-secrets-managers/esm_id").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "", tfmock.CreateMapFromJsonString(t, `{
						"id": "esm_id", "type": "AWS_SECRET_MANAGER", "name": "aws_esm", "is_hybrid_deployment": false,
						"created_at": "c", "updated_at": "u",
						"config": {"role_arn": "arn:aws:iam::123:role/one"}
					}`)), nil
				},
			)
			accountInfo = tfmock.MockClient().When(http.MethodGet, "/v1/account/info").ThenCall(
				func(req *http.Request) (*http.Response, error) {
					return tfmock.FivetranSuccessResponse(t, req, http.StatusOK, "", tfmock.CreateMapFromJsonString(t, `{
						"account_id": "account_id", "account_name": "Account", "user_id": "user_id"
					}`)), nil
				},
			)
		},
		ProtoV6ProviderFactories: tfmock.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
				data "fivetran_external_secrets_manager" "esm" {
					provider = fivetran-provider
					id = "esm_id"
				}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					func(s *terraform.State) error {
						tfmock.AssertEqual(t, accountInfo.Interactions > 0, true)
						return nil
					},
					resource.TestCheckResourceAttr("data.fivetran_external_secrets_manager.esm", "config.external_id", "account_id"),
				),
			},
		},
	})
}
