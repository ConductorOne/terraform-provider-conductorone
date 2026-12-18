package provider

import (
	"context"
	"reflect"
	"strings"

	"github.com/conductorone/terraform-provider-conductorone/internal/sdk/models/shared"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
)

// setCustomEntitlementUpdateMask compares the canonical API values after
// Terraform has merged the plan and pruned the unselected policy arms.
func setCustomEntitlementUpdateMask(ctx context.Context, state tfsdk.State, planned *CustomAppEntitlementResourceModel, request *shared.UpdateAppEntitlementRequest) diag.Diagnostics {
	var prior CustomAppEntitlementResourceModel
	diags := state.Get(ctx, &prior)
	if diags.HasError() {
		return diags
	}

	// The API read populates ProvisionerPolicy. Older state may have only the
	// configured ProvisionPolicy value. The SDK serializes the canonical alias.
	if prior.ProvisionerPolicy != nil {
		prior.ProvisionPolicy = prior.ProvisionerPolicy
	}
	if prior.ProvisionPolicy != nil && planned.ProvisionPolicy != nil {
		prior.ProvisionPolicy.MultiStep = preserveManualAssigneeStyle(planned.ProvisionPolicy.MultiStep, prior.ProvisionPolicy.MultiStep)
	}
	if prior.DeprovisionerPolicy != nil && planned.DeprovisionerPolicy != nil {
		prior.DeprovisionerPolicy.MultiStep = preserveManualAssigneeStyle(planned.DeprovisionerPolicy.MultiStep, prior.DeprovisionerPolicy.MultiStep)
	}

	before, priorDiags := prior.ToSharedAppEntitlementInput(ctx)
	diags.Append(priorDiags...)
	if diags.HasError() {
		return diags
	}
	after := request.Entitlement

	var paths []string
	for _, field := range []struct {
		path          string
		before, after any
	}{
		{"alias", before.Alias, after.Alias},
		{"annotations", before.Annotations, after.Annotations},
		{"certifyPolicyId", before.CertifyPolicyID, after.CertifyPolicyID},
		{"complianceFrameworkValueIds", before.ComplianceFrameworkValueIds, after.ComplianceFrameworkValueIds},
		{"deprovisionerPolicy", before.DeprovisionerPolicy, after.DeprovisionerPolicy},
		{"description", before.Description, after.Description},
		{"displayName", before.DisplayName, after.DisplayName},
		{"emergencyGrantEnabled", before.EmergencyGrantEnabled, after.EmergencyGrantEnabled},
		{"emergencyGrantPolicyId", before.EmergencyGrantPolicyID, after.EmergencyGrantPolicyID},
		{"grantPolicyId", before.GrantPolicyID, after.GrantPolicyID},
		{"matchBatonId", before.MatchBatonID, after.MatchBatonID},
		{"overrideAccessRequestsDefaults", before.OverrideAccessRequestsDefaults, after.OverrideAccessRequestsDefaults},
		{"provisionerPolicy", before.ProvisionerPolicy, after.ProvisionerPolicy},
		{"purpose", before.Purpose, after.Purpose},
		{"revokePolicyId", before.RevokePolicyID, after.RevokePolicyID},
		{"riskLevelValueId", before.RiskLevelValueID, after.RiskLevelValueID},
		{"slug", before.Slug, after.Slug},
	} {
		if !reflect.DeepEqual(field.before, field.after) {
			paths = append(paths, field.path)
		}
	}

	switch {
	case after.DurationGrant != nil && !reflect.DeepEqual(before.DurationGrant, after.DurationGrant):
		paths = append(paths, "durationGrant")
	case after.DurationGrant == nil && (before.DurationGrant != nil || (before.DurationUnset == nil && after.DurationUnset != nil)):
		// C1 represents clearing a grant duration by selecting durationUnset.
		after.DurationUnset = &shared.AppEntitlementDurationUnset{}
		paths = append(paths, "durationUnset")
	}

	if len(paths) != 0 {
		mask := strings.Join(paths, ",")
		request.UpdateMask = &mask
	}
	return diags
}
