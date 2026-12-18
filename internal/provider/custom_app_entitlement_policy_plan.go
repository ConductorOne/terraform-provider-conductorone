package provider

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var _ resource.ResourceWithModifyPlan = (*CustomAppEntitlementResource)(nil)

// ModifyPlan preserves unchanged plans and lets the API populate an
// unconfigured alias when the configured provisioning policy changes.
func (r *CustomAppEntitlementResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	selected, diags := selectedCustomPolicyAlias(ctx, req.Config)
	if diags.HasError() {
		return
	}
	restored, ok := unchangedPolicyAliasPlan(req.Config.Raw, resp.Plan.Raw, req.State.Raw)
	if ok {
		resp.Plan.Raw = restored
		return
	}
	if selected == "" {
		return
	}
	planned, err := deferUnconfiguredPolicyAlias(req.Config.Raw, resp.Plan.Raw, req.State.Raw, selected)
	if err != nil {
		resp.Diagnostics.AddError("Could not plan provisioning policy aliases", err.Error())
		return
	}
	resp.Plan.Raw = planned
}

// The API owns one provisioning policy. When that policy changes, the alias
// absent from configuration must remain unknown so apply can publish its new
// value from the response.
func deferUnconfiguredPolicyAlias(config, plan, state tftypes.Value, selected string) (tftypes.Value, error) {
	var configured, planned, prior map[string]tftypes.Value
	if err := errors.Join(config.As(&configured), plan.As(&planned), state.As(&prior)); err != nil {
		return plan, err
	}

	other := "provisioner_policy"
	if selected == other {
		other = "provision_policy"
		// Keep the original alias unset when only the mirror exists in state.
		if prior[other].IsNull() {
			return plan, nil
		}
	}
	previous := prior[selected]
	if previous.IsNull() {
		previous = prior[other]
	}
	if _, unchanged := unchangedPolicyAliasPlan(configured[selected], planned[selected], previous); unchanged {
		return plan, nil
	}
	planned[other] = tftypes.NewValue(planned[other].Type(), tftypes.UnknownValue)
	return tftypes.NewValue(plan.Type(), planned), nil
}

func unchangedPolicyAliasPlan(config, plan, state tftypes.Value) (tftypes.Value, bool) {
	if config.IsNull() || plan.IsNull() || state.IsNull() || !config.IsKnown() || !plan.IsKnown() || !state.IsFullyKnown() {
		return plan, false
	}
	unknownConfig := false
	err := tftypes.Walk(config, func(_ *tftypes.AttributePath, v tftypes.Value) (bool, error) {
		if !v.IsKnown() {
			unknownConfig = true
			return false, nil
		}
		return true, nil
	})
	if err != nil || unknownConfig {
		return plan, false
	}
	candidate, err := tftypes.Transform(plan, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if v.IsKnown() {
			return v, nil
		}
		old, _, err := tftypes.WalkAttributePath(state, p)
		if err != nil {
			return v, err
		}
		prior, ok := old.(tftypes.Value)
		if !ok || !prior.IsKnown() || !prior.Type().Equal(v.Type()) {
			return v, nil
		}
		return prior, nil
	})
	if err != nil || !candidate.Equal(state) {
		return plan, false
	}
	return candidate, true
}
