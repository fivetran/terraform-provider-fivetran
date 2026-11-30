package resources

import (
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// rejectHostWithPrivateLink adds a plan-time error when both `private_link_id` and an
// explicit `config.host` are configured together for services where Fivetran derives the host.
// Some services (aurora, magento_mysql_rds, maria_rds, mysql_rds) with AWS_IAM authentication
// require the user to explicitly set `config.host` to the PrivateLink DNS address, so we only
// reject for other service/auth combinations where Fivetran actually derives the host.
// For sql_server_hva, Fivetran derives `agent_host` from the private link, not `host`, so `host` is always allowed.
// When service is unknown, defer this validation since it may resolve to an allowlisted service.
func rejectHostWithPrivateLink(configAttr types.Object, privateLinkId types.String, service types.String, configRoot path.Path, diags *diag.Diagnostics) {
	if privateLinkId.IsNull() || privateLinkId.IsUnknown() || privateLinkId.ValueString() == "" {
		return
	}
	if configAttr.IsNull() || configAttr.IsUnknown() {
		return
	}
	// Defer validation if service is unknown - it may resolve to an allowlisted service
	if service.IsNull() || service.IsUnknown() {
		return
	}

	configAttrs := configAttr.Attributes()
	hostVal, ok := configAttrs["host"].(types.String)
	if !ok || hostVal.IsNull() || hostVal.IsUnknown() {
		return
	}

	// Allow host when service is one that requires explicit host for AWS_IAM + PrivateLink
	configAttrsInterface := make(map[string]interface{})
	for k, v := range configAttrs {
		configAttrsInterface[k] = v
	}
	if shouldAllowHostWithPrivateLink(service, configAttrsInterface) {
		return
	}

	diags.AddAttributeError(
		configRoot.AtName("host"),
		"`host` Cannot Be Set Together With `private_link_id`",
		"Fivetran automatically derives `host` from the private link referenced by `private_link_id`. "+
			"Remove `host` from `config` and let Fivetran compute it, or remove `private_link_id` if you want to manage `host` directly.",
	)
}

// shouldAllowHostWithPrivateLink returns true for services that require explicit host configuration
// with PrivateLink: sql_server_hva, and the AWS_IAM services when using AWS_IAM authentication.
// Also returns true when auth_method is unknown to defer validation until it resolves.
func shouldAllowHostWithPrivateLink(service types.String, configAttrs map[string]interface{}) bool {
	serviceName := service.ValueString()
	// The private link replaces `agent_host`; `host` is the database address and stays user-managed
	if serviceName == "sql_server_hva" {
		return true
	}

	// Services that require explicit host with AWS_IAM + PrivateLink
	iamRequiredService := serviceName == "aurora" || serviceName == "magento_mysql_rds" ||
		serviceName == "maria_rds" || serviceName == "mysql_rds"

	if !iamRequiredService {
		return false
	}

	// Check if auth_method is AWS_IAM in the config; defer if unknown
	if authMethod, ok := configAttrs["auth_method"].(types.String); ok {
		if authMethod.IsUnknown() {
			return true // Defer validation until auth_method resolves
		}
		if !authMethod.IsNull() {
			return authMethod.ValueString() == "AWS_IAM"
		}
	}

	return false
}
