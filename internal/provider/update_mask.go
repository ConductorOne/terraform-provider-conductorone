package provider

import (
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type updateMaskField struct {
	attribute string
	apiPath   string
}

// setUpdateMask selects changed writable attributes. The caller maps them to
// API paths at the granularity offered by the endpoint. A known null differs
// from a previous value and must still be named in the mask.
func setUpdateMask(req resource.UpdateRequest, operation string, mask **string, fields []updateMaskField) diag.Diagnostics {
	var diags diag.Diagnostics
	var prior, planned map[string]tftypes.Value
	if err := req.State.Raw.As(&prior); err != nil {
		diags.AddError("Cannot compute update mask", fmt.Sprintf("%s: read prior state: %v", operation, err))
		return diags
	}
	if err := req.Plan.Raw.As(&planned); err != nil {
		diags.AddError("Cannot compute update mask", fmt.Sprintf("%s: read planned state: %v", operation, err))
		return diags
	}
	var paths []string
	for _, field := range fields {
		before, inState := prior[field.attribute]
		after, inPlan := planned[field.attribute]
		if !inState || !inPlan {
			diags.AddError("Cannot compute update mask", fmt.Sprintf("%s: missing Terraform attribute %q", operation, field.attribute))
			return diags
		}
		if updateMaskValueChanged(before, after) {
			paths = append(paths, field.apiPath)
		}
	}
	*mask = nil
	if len(paths) > 0 {
		value := strings.Join(paths, ",")
		*mask = &value
	}
	return diags
}

func updateMaskValueChanged(prior, planned tftypes.Value) bool {
	if !planned.IsKnown() || planned.Equal(prior) {
		return false
	}
	if planned.IsFullyKnown() || prior.IsNull() || !prior.IsKnown() {
		return true
	}
	// An object may contain optional computed leaves that the provider keeps
	// from state. Compare its known leaves so they don't trigger a write.
	switch planned.Type().(type) {
	case tftypes.Object, tftypes.Map:
		var before, after map[string]tftypes.Value
		if prior.As(&before) != nil || planned.As(&after) != nil || len(before) != len(after) {
			return true
		}
		for key, value := range after {
			old, ok := before[key]
			if !ok || updateMaskValueChanged(old, value) {
				return true
			}
		}
	case tftypes.List, tftypes.Tuple:
		var before, after []tftypes.Value
		if prior.As(&before) != nil || planned.As(&after) != nil || len(before) != len(after) {
			return true
		}
		for i, value := range after {
			if updateMaskValueChanged(before[i], value) {
				return true
			}
		}
	}
	// Set elements with unknown values cannot be paired with prior elements.
	return false
}
