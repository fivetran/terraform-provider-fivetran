package resources

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"

	"github.com/fivetran/go-fivetran/common"
	"github.com/fivetran/go-fivetran/connections"
	"github.com/fivetran/go-fivetran/metadata"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core"
	"github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core/model"
	fivetranSchema "github.com/fivetran/terraform-provider-fivetran/fivetran/framework/core/schema"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// errUnconfiguredClient means metadata is unavailable only because the provider
// client hasn't been configured yet and nothing was cached. Terraform calls
// ValidateConfig/ModifyPlan once before Configure (client nil) and again after
// (client set); callers skip silently on this specific error since the later
// call with a live client performs the real validation.
var errUnconfiguredClient = errors.New("unconfigured Fivetran client")

func ConnectionV2() resource.Resource {
	return &connectionV2{}
}

type connectionV2 struct {
	core.ProviderResource
}

const connectionV2UserAgentSuffix = "fivetran_connection_v2"

var _ resource.ResourceWithConfigure = &connectionV2{}
var _ resource.ResourceWithImportState = &connectionV2{}
var _ resource.ResourceWithModifyPlan = &connectionV2{}

func (r *connectionV2) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_connection_v2"
}

func (r *connectionV2) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = fivetranSchema.ConnectionV2ResourceSchema()
}

func (r *connectionV2) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if r.GetClient() == nil {
		resp.Diagnostics.AddError(
			"Unconfigured Fivetran Client",
			"Please report this issue to the provider developers.",
		)
		return
	}

	details, err := r.GetClient().NewConnectionDetails().ConnectionID(req.ID).DoCustomWithUserAgentSuffix(ctx, connectionV2UserAgentSuffix)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Import Connection V2 Resource.",
			fmt.Sprintf("%v; code: %v; message: %v", err, details.Code, details.Message),
		)
		return
	}

	meta, err := r.connectorMetadata(ctx, details.Data.Service)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Fetch Connection Metadata.",
			fmt.Sprintf("Unable to fetch metadata for service %q: %v", details.Data.Service, err),
		)
		return
	}

	data := model.ConnectionV2ResourceModel{
		Auth:              types.DynamicNull(),
		RunSetupTests:     types.BoolValue(false),
		TrustCertificates: types.BoolValue(false),
		TrustFingerprints: types.BoolValue(false),
		Schedule:          types.ObjectNull(model.ConnectionV2ScheduleAttrTypes()),
	}

	resp.Diagnostics.Append(data.ReadFromResponseForImport(ctx, details, meta)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(storeImportedConfigFields(ctx, resp.Private, data.Config)...)
	resp.Diagnostics.Append(setConnectionV2Imported(ctx, resp.Private, true)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.AddWarning(
		"fivetran_connection_v2 import requires HCL review",
		"Terraform imported the connection using API-visible config fields. Add the matching fivetran_connection_v2 resource block to your configuration and restore any sensitive auth values, in auth or the write-only auth_secrets, because the API does not return auth secrets.",
	)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *connectionV2) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if r.GetClient() == nil {
		resp.Diagnostics.AddError(
			"Unconfigured Fivetran Client",
			"Please report this issue to the provider developers.",
		)
		return
	}

	var data model.ConnectionV2ResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	meta, err := r.connectorMetadata(ctx, data.Service.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Fetch Connection Metadata.",
			fmt.Sprintf("Unable to fetch metadata for service %q: %v", data.Service.ValueString(), err),
		)
		return
	}

	configMap, authMap := r.dynamicPlanMaps(ctx, data, &resp.Diagnostics)
	secrets, _ := connectionV2SecretsFromConfig(ctx, req.Config, configSecretsPath, false, &resp.Diagnostics)
	authSecrets, _ := connectionV2SecretsFromConfig(ctx, req.Config, authSecretsPath, false, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	// configMap stays the state mask below, and data.Auth is what is stored for auth, so the
	// config_secrets and auth_secrets fields never reach state.
	requestConfig := core.CoerceMapToMetadata(mergeConnectionV2Secrets(configMap, secrets), &meta.Config)
	requestAuth := core.CoerceMapToMetadata(mergeConnectionV2Secrets(authMap, authSecrets), &meta.Auth)

	runSetupTestsPlan := core.GetBoolOrDefault(data.RunSetupTests, false)
	trustCertificatesPlan := core.GetBoolOrDefault(data.TrustCertificates, false)
	trustFingerprintsPlan := core.GetBoolOrDefault(data.TrustFingerprints, false)
	connectCardConfigPlan := data.ConnectCardConfig
	destinationSchemaNamesPlan := data.DestinationSchemaNames
	destinationConfigurationPlan := data.DestinationConfiguration
	schedulePlan := data.Schedule

	svc := r.GetClient().NewConnectionCreate().
		Paused(true).
		Service(data.Service.ValueString()).
		GroupID(data.GroupId.ValueString()).
		RunSetupTests(runSetupTestsPlan).
		TrustCertificates(trustCertificatesPlan).
		TrustFingerprints(trustFingerprintsPlan)

	if requestConfig != nil {
		svc.ConfigCustom(&requestConfig)
	}
	if requestAuth != nil {
		svc.AuthCustom(&requestAuth)
	}

	r.applyCreateRootFields(svc, data)
	if !data.ExternalSecretsManagerId.IsNull() && !data.ExternalSecretsManagerId.IsUnknown() {
		svc.ExternalSecretsManagerId(data.ExternalSecretsManagerId.ValueString())
	}
	if keys, _ := externalSecretsKeys(data.ExternalSecretsKeysConfig); len(keys) > 0 {
		svc.ExternalSecretsKeysConfig(keys)
	}

	response, err := svc.DoCustomWithUserAgentSuffix(ctx, connectionV2UserAgentSuffix)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create Connection V2 Resource.",
			fmt.Sprintf("%v; code: %v; message: %v", err, response.Code, response.Message),
		)
		return
	}

	// The create request can't carry the schedule object, so a configured schedule is sent in an
	// update right after it.
	var scheduleErr error
	if schedule := connectionV2ScheduleRequest(schedulePlan); schedule != nil {
		scheduleResponse, err := r.GetClient().NewConnectionUpdate().
			ConnectionID(response.Data.ID).
			RunSetupTests(false).
			TrustCertificates(trustCertificatesPlan).
			TrustFingerprints(trustFingerprintsPlan).
			Schedule(schedule).
			DoCustomWithUserAgentSuffix(ctx, connectionV2UserAgentSuffix)
		if err != nil {
			scheduleErr = fmt.Errorf("%v; code: %v; message: %v", err, scheduleResponse.Code, scheduleResponse.Message)
		} else {
			// The setup tests ran with the create request.
			scheduleResponse.Data.SetupTests = response.Data.SetupTests
			response = scheduleResponse
		}
	}

	resp.Diagnostics.Append(data.ReadFromCreateResponse(ctx, response, meta, configMap)...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Auth = preserveDynamic(data.Auth)
	data.RunSetupTests = types.BoolValue(runSetupTestsPlan)
	data.TrustCertificates = types.BoolValue(trustCertificatesPlan)
	data.TrustFingerprints = types.BoolValue(trustFingerprintsPlan)
	data.ConnectCardConfig = preserveObject(data.ConnectCardConfig, connectCardConfigPlan)
	data.DestinationSchemaNames = preserveString(data.DestinationSchemaNames, destinationSchemaNamesPlan)
	data.DestinationConfiguration = preserveObject(data.DestinationConfiguration, destinationConfigurationPlan)
	data.Schedule = preserveObject(data.Schedule, schedulePlan)

	r.warnFailedSetupTests(response.Data.SetupTests, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	if scheduleErr != nil {
		// The connection exists, so it stays in state; Terraform marks it tainted because of the error.
		resp.Diagnostics.AddError(
			"Unable to Set Connection V2 Schedule.",
			fmt.Sprintf("The connection %s was created, but setting its schedule failed: %v", response.Data.ID, scheduleErr),
		)
	}
}

func (r *connectionV2) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if r.GetClient() == nil {
		resp.Diagnostics.AddError(
			"Unconfigured Fivetran Client",
			"Please report this issue to the provider developers.",
		)
		return
	}

	var data model.ConnectionV2ResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	response, err := r.GetClient().NewConnectionDetails().ConnectionID(data.Id.ValueString()).DoCustomWithUserAgentSuffix(ctx, connectionV2UserAgentSuffix)
	if err != nil {
		if response.Code == "NotFound_Connector" || response.Code == "NotFound_Connection" {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			"Unable to Read Connection V2 Resource.",
			fmt.Sprintf("%v; code: %v; message: %v", err, response.Code, response.Message),
		)
		return
	}

	meta, err := r.connectorMetadata(ctx, response.Data.Service)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Fetch Connection Metadata.",
			fmt.Sprintf("Unable to fetch metadata for service %q: %v", response.Data.Service, err),
		)
		return
	}

	configMask, diags := core.DynamicToMap(ctx, data.Config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	auth := data.Auth
	runSetupTests := data.RunSetupTests
	trustCertificates := data.TrustCertificates
	trustFingerprints := data.TrustFingerprints
	connectCardConfig := data.ConnectCardConfig
	destinationSchemaNames := data.DestinationSchemaNames
	destinationConfiguration := data.DestinationConfiguration
	schedule := data.Schedule

	// The API leaves the fields read from an External Secrets Manager out of config.
	configMask = withoutMappedFields(configMask, response.Data.ExternalSecretsKeysConfig)

	resp.Diagnostics.Append(data.ReadFromResponse(ctx, response, meta, configMask)...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Auth = preserveDynamic(auth)
	data.RunSetupTests = runSetupTests
	data.TrustCertificates = trustCertificates
	data.TrustFingerprints = trustFingerprints
	data.ConnectCardConfig = preserveObject(data.ConnectCardConfig, connectCardConfig)
	data.DestinationSchemaNames = preserveString(data.DestinationSchemaNames, destinationSchemaNames)
	data.DestinationConfiguration = preserveObject(data.DestinationConfiguration, destinationConfiguration)
	data.Schedule = preserveObject(data.Schedule, schedule)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *connectionV2) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if r.GetClient() == nil {
		resp.Diagnostics.AddError(
			"Unconfigured Fivetran Client",
			"Please report this issue to the provider developers.",
		)
		return
	}

	var plan, state model.ConnectionV2ResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	meta, err := r.connectorMetadata(ctx, plan.Service.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Fetch Connection Metadata.",
			fmt.Sprintf("Unable to fetch metadata for service %q: %v", plan.Service.ValueString(), err),
		)
		return
	}

	planConfig, planAuth := r.dynamicPlanMaps(ctx, plan, &resp.Diagnostics)
	stateConfig, stateAuth := r.dynamicStateMaps(ctx, state, &resp.Diagnostics)
	secrets, _ := connectionV2SecretsFromConfig(ctx, req.Config, configSecretsPath, false, &resp.Diagnostics)
	authSecrets, _ := connectionV2SecretsFromConfig(ctx, req.Config, authSecretsPath, false, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	service := plan.Service.ValueString()
	configSecretsVersionChanged := !plan.ConfigSecretsVersion.Equal(state.ConfigSecretsVersion)
	authSecretsVersionChanged := !plan.AuthSecretsVersion.Equal(state.AuthSecretsVersion)
	configPatch := core.PrepareConfigPatchDynamicWithService(planConfig, stateConfig, &meta.Config, service)
	omitUndeclaredImportedConfigFields(configPatch, importedConfigPatchFilter(ctx, req.Private, planConfig, stateConfig, &resp.Diagnostics))
	if resp.Diagnostics.HasError() {
		return
	}
	configPatch = core.CoerceMapToMetadata(applyConnectionV2SecretsToPatch(configPatch, secrets, stateConfig, &meta.Config, configSecretsVersionChanged), &meta.Config)
	authPatch := core.PrepareConfigPatchDynamicWithService(planAuth, stateAuth, &meta.Auth, service)
	authPatch = core.CoerceMapToMetadata(applyConnectionV2SecretsToPatch(authPatch, authSecrets, stateAuth, &meta.Auth, authSecretsVersionChanged), &meta.Auth)

	esm := planExternalSecretsUpdate(plan.ExternalSecretsManagerId, plan.ExternalSecretsKeysConfig, state.ExternalSecretsManagerId, state.ExternalSecretsKeysConfig)
	configPatch = core.CoerceMapToMetadata(esm.applyToPatch(configPatch, mergeConnectionV2Secrets(planConfig, secrets), &meta.Config, true, &meta.Auth), &meta.Config)
	authPatch = core.CoerceMapToMetadata(esm.applyToPatch(authPatch, mergeConnectionV2Secrets(planAuth, authSecrets), &meta.Auth, false, &meta.Config), &meta.Auth)

	runSetupTestsPlan := core.GetBoolOrDefault(plan.RunSetupTests, false)
	trustCertificatesPlan := core.GetBoolOrDefault(plan.TrustCertificates, false)
	trustFingerprintsPlan := core.GetBoolOrDefault(plan.TrustFingerprints, false)
	connectCardConfigPlan := plan.ConnectCardConfig
	destinationSchemaNamesPlan := plan.DestinationSchemaNames
	destinationConfigurationPlan := plan.DestinationConfiguration
	schedulePlan := plan.Schedule

	runSetupTestsChanged := !plan.RunSetupTests.Equal(state.RunSetupTests)
	trustCertificatesChanged := !plan.TrustCertificates.Equal(state.TrustCertificates)
	trustFingerprintsChanged := !plan.TrustFingerprints.Equal(state.TrustFingerprints)
	anyTriggerFieldChanged := runSetupTestsChanged || trustCertificatesChanged || trustFingerprintsChanged

	hasOtherChanges := len(configPatch) > 0 || len(authPatch) > 0 || esm.changed || r.hasRootFieldChanges(plan, state)
	onlyTriggerFieldsChanged := anyTriggerFieldChanged && !hasOtherChanges
	// config/auth differ from state, but nothing in them has to be sent: e.g. only the order of a
	// set-typed field changed, which happens when state holds an order the API returned earlier.
	// The trigger fields are unknown in the plan when not configured, which alone must not run
	// setup tests, so only known changes of them count here.
	triggerFieldSet := fieldChanged(plan.RunSetupTests, state.RunSetupTests) ||
		fieldChanged(plan.TrustCertificates, state.TrustCertificates) ||
		fieldChanged(plan.TrustFingerprints, state.TrustFingerprints)
	// The same holds when only a secrets version changed while its secrets attribute is empty.
	nothingToSend := !triggerFieldSet && !hasOtherChanges &&
		(!reflect.DeepEqual(planConfig, stateConfig) || !reflect.DeepEqual(planAuth, stateAuth) || configSecretsVersionChanged || authSecretsVersionChanged)

	// Import stores run_setup_tests/trust_certificates/trust_fingerprints as false, because the API
	// doesn't return them. Configuring them on an imported connection only records them: on the
	// first update after import, when nothing else changes, setup tests don't run.
	imported, diags := isConnectionV2Imported(ctx, req.Private)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	onlyTriggerFieldsSetAfterImport := imported && onlyTriggerFieldsChanged

	var response connections.DetailsWithCustomConfigResponse
	var updateErr error
	if nothingToSend || onlyTriggerFieldsSetAfterImport {
		// Neither a PATCH (the API rejects one without update parameters) nor setup tests are
		// needed, so only re-read the connection below and store the planned values.
	} else if onlyTriggerFieldsChanged {
		// The Fivetran API rejects an update PATCH containing only
		// run_setup_tests/trust_certificates/trust_fingerprints ("No update
		// parameters specified"). Use the dedicated setup-tests endpoint instead,
		// which exists exactly for this case.
		response, updateErr = r.GetClient().NewConnectionSetupTests().
			ConnectionID(state.Id.ValueString()).
			TrustCertificates(trustCertificatesPlan).
			TrustFingerprints(trustFingerprintsPlan).
			DoCustom(ctx)
		if updateErr != nil {
			resp.Diagnostics.AddError(
				"Unable to Run Connection V2 Setup Tests.",
				fmt.Sprintf("%v; code: %v; message: %v", updateErr, response.Code, response.Message),
			)
			return
		}
	} else {
		// The API defaults run_setup_tests/trust_certificates/trust_fingerprints
		// to true when omitted from the PATCH, so these must always be sent
		// explicitly to reflect the current TF config, not just when changed.
		svc := r.GetClient().NewConnectionUpdate().
			ConnectionID(state.Id.ValueString()).
			RunSetupTests(runSetupTestsPlan).
			TrustCertificates(trustCertificatesPlan).
			TrustFingerprints(trustFingerprintsPlan)

		if len(configPatch) > 0 {
			svc.ConfigCustom(&configPatch)
		}
		if len(authPatch) > 0 {
			svc.AuthCustom(&authPatch)
		}
		r.applyUpdateRootFields(svc, plan, state)
		if esm.turnOff {
			svc.RemoveExternalSecretsManager()
		} else if esm.managerId != "" {
			svc.ExternalSecretsManagerId(esm.managerId)
		}
		if len(esm.keys) > 0 {
			svc.ExternalSecretsKeysConfig(esm.keys)
		}

		response, updateErr = svc.DoCustomWithUserAgentSuffix(ctx, connectionV2UserAgentSuffix)
		if updateErr != nil {
			resp.Diagnostics.AddError(
				"Unable to Update Connection V2 Resource.",
				fmt.Sprintf("%v; code: %v; message: %v", updateErr, response.Code, response.Message),
			)
			return
		}
	}

	r.warnFailedSetupTests(response.Data.SetupTests, &resp.Diagnostics)

	details, err := r.GetClient().NewConnectionDetails().ConnectionID(state.Id.ValueString()).DoCustomWithUserAgentSuffix(ctx, connectionV2UserAgentSuffix)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Read Connection V2 Resource After Update.",
			fmt.Sprintf("%v; code: %v; message: %v", err, details.Code, details.Message),
		)
		return
	}

	resp.Diagnostics.Append(plan.ReadFromResponse(ctx, details, meta, planConfig)...)
	if resp.Diagnostics.HasError() {
		return
	}
	plan.Auth = preserveDynamic(plan.Auth)
	plan.RunSetupTests = types.BoolValue(runSetupTestsPlan)
	plan.TrustCertificates = types.BoolValue(trustCertificatesPlan)
	plan.TrustFingerprints = types.BoolValue(trustFingerprintsPlan)
	plan.ConnectCardConfig = preserveObject(plan.ConnectCardConfig, connectCardConfigPlan)
	plan.DestinationSchemaNames = preserveString(plan.DestinationSchemaNames, destinationSchemaNamesPlan)
	plan.DestinationConfiguration = preserveObject(plan.DestinationConfiguration, destinationConfigurationPlan)
	plan.Schedule = preserveObject(keepPlannedTimeOfDay(plan.Schedule, schedulePlan), schedulePlan)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(updateImportedConfigFields(ctx, req, resp)...)
	// The configured immutable fields are in state now, so plans compare them as usual.
	resp.Diagnostics.Append(setConnectionV2Imported(ctx, resp.Private, false)...)
}

func (r *connectionV2) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if r.GetClient() == nil {
		resp.Diagnostics.AddError(
			"Unconfigured Fivetran Client",
			"Please report this issue to the provider developers.",
		)
		return
	}

	var data model.ConnectionV2ResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteResponse, err := r.GetClient().NewConnectionDelete().ConnectionID(data.Id.ValueString()).DoWithUserAgentSuffix(ctx, connectionV2UserAgentSuffix)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Delete Connection V2 Resource.",
			fmt.Sprintf("%v; code: %v; message: %v", err, deleteResponse.Code, deleteResponse.Message),
		)
		return
	}
}

func (r *connectionV2) connectorMetadata(ctx context.Context, service string) (*metadata.ConnectorMetadata, error) {
	cache := r.GetMetadataCache()
	if cache == nil {
		cache = &sync.Map{}
	}
	if r.GetClient() == nil {
		if meta, ok, err := core.LoadCachedConnectorMetadata(cache, service); ok || err != nil {
			return meta, err
		}
		return nil, errUnconfiguredClient
	}
	return core.GetCachedConnectorMetadataWithUserAgentSuffix(ctx, r.GetClient(), cache, service, connectionV2UserAgentSuffix)
}

func (r *connectionV2) dynamicPlanMaps(ctx context.Context, data model.ConnectionV2ResourceModel, diags *diag.Diagnostics) (map[string]interface{}, map[string]interface{}) {
	configMap, configDiags := core.DynamicToMap(ctx, data.Config)
	diags.Append(configDiags...)

	authMap, authDiags := core.DynamicToMap(ctx, data.Auth)
	diags.Append(authDiags...)

	return configMap, authMap
}

func (r *connectionV2) dynamicStateMaps(ctx context.Context, data model.ConnectionV2ResourceModel, diags *diag.Diagnostics) (map[string]interface{}, map[string]interface{}) {
	return r.dynamicPlanMaps(ctx, data, diags)
}

func (r *connectionV2) applyCreateRootFields(svc *connections.ConnectionCreateService, data model.ConnectionV2ResourceModel) {
	if !data.SyncFrequency.IsNull() && !data.SyncFrequency.IsUnknown() {
		value := int(data.SyncFrequency.ValueInt64())
		svc.SyncFrequency(&value)
	}
	if !data.ScheduleType.IsNull() && !data.ScheduleType.IsUnknown() {
		svc.ScheduleType(data.ScheduleType.ValueString())
	}
	if !data.DailySyncTime.IsNull() && !data.DailySyncTime.IsUnknown() {
		svc.DailySyncTime(data.DailySyncTime.ValueString())
	}
	if config := connectionV2ConnectCardConfigRequest(data.ConnectCardConfig); config != nil {
		svc.ConnectCardConfig(config)
	}
	if !data.DestinationSchemaNames.IsNull() && !data.DestinationSchemaNames.IsUnknown() {
		svc.DestinationSchemaNames(data.DestinationSchemaNames.ValueString())
	}
	if config := connectionV2DestinationConfigurationRequest(data.DestinationConfiguration); config != nil {
		svc.DestinationConfiguration(config)
	}
	if !data.PauseAfterTrial.IsNull() && !data.PauseAfterTrial.IsUnknown() {
		svc.PauseAfterTrial(data.PauseAfterTrial.ValueBool())
	}
	if !data.ProxyAgentId.IsNull() && !data.ProxyAgentId.IsUnknown() {
		svc.ProxyAgentId(data.ProxyAgentId.ValueString())
	}
	if !data.NetworkingMethod.IsNull() && !data.NetworkingMethod.IsUnknown() {
		svc.NetworkingMethod(data.NetworkingMethod.ValueString())
	}
	if !data.PrivateLinkId.IsNull() && !data.PrivateLinkId.IsUnknown() {
		svc.PrivateLinkId(data.PrivateLinkId.ValueString())
	}
	if !data.HybridDeploymentAgentId.IsNull() && !data.HybridDeploymentAgentId.IsUnknown() {
		svc.HybridDeploymentAgentId(data.HybridDeploymentAgentId.ValueString())
	}
	if !data.DataDelaySensitivity.IsNull() && !data.DataDelaySensitivity.IsUnknown() {
		svc.DataDelaySensitivity(data.DataDelaySensitivity.ValueString())
	}
	if !data.DataDelayThreshold.IsNull() && !data.DataDelayThreshold.IsUnknown() {
		value := int(data.DataDelayThreshold.ValueInt64())
		svc.DataDelayThreshold(&value)
	}
	if !data.DataChecks.IsNull() && !data.DataChecks.IsUnknown() {
		svc.DataChecks(data.DataChecks.ValueBool())
	}
}

// hasRootFieldChanges reports whether any root-level field applyUpdateRootFields
// would send has actually changed between plan and state.
func (r *connectionV2) hasRootFieldChanges(plan, state model.ConnectionV2ResourceModel) bool {
	fields := []struct{ plan, state attr.Value }{
		{plan.SyncFrequency, state.SyncFrequency},
		{plan.ScheduleType, state.ScheduleType},
		{plan.DailySyncTime, state.DailySyncTime},
		{plan.DestinationConfiguration, state.DestinationConfiguration},
		{plan.PauseAfterTrial, state.PauseAfterTrial},
		{plan.ProxyAgentId, state.ProxyAgentId},
		{plan.NetworkingMethod, state.NetworkingMethod},
		{plan.PrivateLinkId, state.PrivateLinkId},
		{plan.HybridDeploymentAgentId, state.HybridDeploymentAgentId},
		{plan.DataDelaySensitivity, state.DataDelaySensitivity},
		{plan.DataDelayThreshold, state.DataDelayThreshold},
		{plan.DataChecks, state.DataChecks},
	}
	for _, f := range fields {
		if fieldChanged(f.plan, f.state) {
			return true
		}
	}
	// A schedule counts only when it has a value to send, as applyUpdateRootFields sends it.
	return fieldChanged(plan.Schedule, state.Schedule) && connectionV2ScheduleRequest(plan.Schedule) != nil
}

// fieldChanged reports whether plan sets a known, non-null value that differs
// from state. Mirrors the guard every applyUpdateRootFields branch used inline.
func fieldChanged(plan, state attr.Value) bool {
	return !plan.IsNull() && !plan.IsUnknown() && !plan.Equal(state)
}

func (r *connectionV2) applyUpdateRootFields(svc *connections.ConnectionUpdateService, plan, state model.ConnectionV2ResourceModel) {
	if !plan.SyncFrequency.Equal(state.SyncFrequency) && !plan.SyncFrequency.IsNull() && !plan.SyncFrequency.IsUnknown() {
		value := int(plan.SyncFrequency.ValueInt64())
		svc.SyncFrequency(&value)
	}
	if !plan.ScheduleType.Equal(state.ScheduleType) && !plan.ScheduleType.IsNull() && !plan.ScheduleType.IsUnknown() {
		svc.ScheduleType(plan.ScheduleType.ValueString())
	}
	if !plan.DailySyncTime.Equal(state.DailySyncTime) && !plan.DailySyncTime.IsNull() && !plan.DailySyncTime.IsUnknown() {
		svc.DailySyncTime(plan.DailySyncTime.ValueString())
	}
	if fieldChanged(plan.Schedule, state.Schedule) {
		if schedule := connectionV2ScheduleRequest(plan.Schedule); schedule != nil {
			svc.Schedule(schedule)
		}
	}
	if !plan.DestinationConfiguration.Equal(state.DestinationConfiguration) && !plan.DestinationConfiguration.IsNull() && !plan.DestinationConfiguration.IsUnknown() {
		svc.DestinationConfiguration(connectionV2DestinationConfigurationRequest(plan.DestinationConfiguration))
	}
	if !plan.PauseAfterTrial.Equal(state.PauseAfterTrial) && !plan.PauseAfterTrial.IsNull() && !plan.PauseAfterTrial.IsUnknown() {
		svc.PauseAfterTrial(plan.PauseAfterTrial.ValueBool())
	}
	if !plan.ProxyAgentId.Equal(state.ProxyAgentId) && !plan.ProxyAgentId.IsNull() && !plan.ProxyAgentId.IsUnknown() {
		svc.ProxyAgentId(plan.ProxyAgentId.ValueString())
	}
	if !plan.NetworkingMethod.Equal(state.NetworkingMethod) && !plan.NetworkingMethod.IsNull() && !plan.NetworkingMethod.IsUnknown() {
		svc.NetworkingMethod(plan.NetworkingMethod.ValueString())
	}
	if !plan.PrivateLinkId.Equal(state.PrivateLinkId) && !plan.PrivateLinkId.IsNull() && !plan.PrivateLinkId.IsUnknown() {
		svc.PrivateLinkId(plan.PrivateLinkId.ValueString())
	}
	if !plan.HybridDeploymentAgentId.Equal(state.HybridDeploymentAgentId) && !plan.HybridDeploymentAgentId.IsNull() && !plan.HybridDeploymentAgentId.IsUnknown() {
		svc.HybridDeploymentAgentId(plan.HybridDeploymentAgentId.ValueString())
	}
	if !plan.DataDelaySensitivity.Equal(state.DataDelaySensitivity) && !plan.DataDelaySensitivity.IsNull() && !plan.DataDelaySensitivity.IsUnknown() {
		svc.DataDelaySensitivity(plan.DataDelaySensitivity.ValueString())
	}
	if !plan.DataDelayThreshold.Equal(state.DataDelayThreshold) && !plan.DataDelayThreshold.IsNull() && !plan.DataDelayThreshold.IsUnknown() {
		value := int(plan.DataDelayThreshold.ValueInt64())
		svc.DataDelayThreshold(&value)
	}
	if !plan.DataChecks.Equal(state.DataChecks) && !plan.DataChecks.IsNull() && !plan.DataChecks.IsUnknown() {
		svc.DataChecks(plan.DataChecks.ValueBool())
	}
}

func (r *connectionV2) warnFailedSetupTests(setupTests []common.SetupTestResponse, diags *diag.Diagnostics) {
	for _, tr := range setupTests {
		if tr.Status != "PASSED" && tr.Status != "SKIPPED" {
			diags.AddWarning(
				fmt.Sprintf("Connection setup test `%v` has status `%v`", tr.Title, tr.Status),
				tr.Message,
			)
		}
	}
}

func preserveDynamic(value types.Dynamic) types.Dynamic {
	if value.IsUnknown() {
		return types.DynamicNull()
	}
	return value
}

func preserveString(value, fallback types.String) types.String {
	if value.IsNull() && !fallback.IsUnknown() {
		return fallback
	}
	if value.IsUnknown() {
		return fallback
	}
	return value
}

func preserveObject(value, fallback types.Object) types.Object {
	if value.IsNull() && !fallback.IsUnknown() {
		return fallback
	}
	if value.IsUnknown() {
		return fallback
	}
	return value
}

// connectionV2ScheduleRequest returns the schedule to send, with the known values of a configured
// schedule object, or nil when there is none. time_of_day is sent as the hour it was requested
// as: the plan can hold a stored actual start time (02:36:30), configured or kept from state
// (see timeOfDayOffsetPlanModifier), and Fivetran accepts whole hours only.
func connectionV2ScheduleRequest(value types.Object) *connections.ConnectorSchedule {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	attrs := value.Attributes()
	schedule := &connections.ConnectorSchedule{}
	set := false
	knownString := func(name string) *string {
		if v, ok := attrs[name].(types.String); ok && !v.IsNull() && !v.IsUnknown() {
			s := v.ValueString()
			set = true
			return &s
		}
		return nil
	}
	schedule.ScheduleType = knownString("schedule_type")
	schedule.TimeOfDay = knownString("time_of_day")
	if schedule.TimeOfDay != nil {
		requested := core.RequestedTimeOfDay(*schedule.TimeOfDay)
		schedule.TimeOfDay = &requested
	}
	schedule.Cron = knownString("cron")
	if v, ok := attrs["interval"].(types.Int64); ok && !v.IsNull() && !v.IsUnknown() {
		interval := int(v.ValueInt64())
		schedule.Interval = &interval
		set = true
	}
	if v, ok := attrs["days_of_week"].(types.Set); ok && !v.IsNull() && !v.IsUnknown() {
		for _, element := range v.Elements() {
			if day, ok := element.(types.String); ok && !day.IsNull() && !day.IsUnknown() {
				schedule.DaysOfWeek = append(schedule.DaysOfWeek, day.ValueString())
			}
		}
		set = true
	}
	if !set {
		return nil
	}
	return schedule
}

// keepPlannedTimeOfDay returns the schedule read after an update with the planned time_of_day
// when the API returned a start time of the hour that was sent (see connectionV2ScheduleRequest).
// The plan can hold a stored start time (02:36:30) while 02:00 is sent, and Fivetran can answer
// with another start time in that hour (02:41:00), which is the same schedule.
func keepPlannedTimeOfDay(read, planned types.Object) types.Object {
	if read.IsNull() || read.IsUnknown() || planned.IsNull() || planned.IsUnknown() {
		return read
	}
	readTime, ok := read.Attributes()["time_of_day"].(types.String)
	if !ok || readTime.IsNull() || readTime.IsUnknown() {
		return read
	}
	plannedTime, ok := planned.Attributes()["time_of_day"].(types.String)
	if !ok || plannedTime.IsNull() || plannedTime.IsUnknown() || plannedTime.Equal(readTime) {
		return read
	}
	if !core.TimeOfDayWithinOffset(core.RequestedTimeOfDay(plannedTime.ValueString()), readTime.ValueString()) {
		return read
	}
	attrs := read.Attributes()
	values := make(map[string]attr.Value, len(attrs))
	for k, v := range attrs {
		values[k] = v
	}
	values["time_of_day"] = plannedTime
	return types.ObjectValueMust(read.AttributeTypes(context.Background()), values)
}

func connectionV2ConnectCardConfigRequest(value types.Object) *connections.ConnectCardConfig {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	attrs := value.Attributes()
	return &connections.ConnectCardConfig{
		RedirectUri:    stringObjectAttr(attrs, "redirect_uri"),
		HideSetupGuide: boolObjectAttr(attrs, "hide_setup_guide"),
		AllFields:      boolObjectAttr(attrs, "all_fields"),
	}
}

func connectionV2DestinationConfigurationRequest(value types.Object) *connections.DestinationConfiguration {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	return &connections.DestinationConfiguration{
		VirtualWarehouse: stringObjectAttr(value.Attributes(), "virtual_warehouse"),
	}
}

func stringObjectAttr(attrs map[string]attr.Value, name string) *string {
	value, ok := attrs[name].(types.String)
	if !ok || value.IsNull() || value.IsUnknown() {
		return nil
	}
	result := value.ValueString()
	return &result
}

func boolObjectAttr(attrs map[string]attr.Value, name string) *bool {
	value, ok := attrs[name].(types.Bool)
	if !ok || value.IsNull() || value.IsUnknown() {
		return nil
	}
	result := value.ValueBool()
	return &result
}
