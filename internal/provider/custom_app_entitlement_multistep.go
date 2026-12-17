package provider

import (
	"encoding/json"
	"io"
	"reflect"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
)

// preserveManualAssigneeStyle keeps the prior Terraform value when C1's JSON
// response only fills in a missing manual assignee with null.
func preserveManualAssigneeStyle(prior, current jsontypes.Normalized) jsontypes.Normalized {
	if prior.IsNull() || prior.IsUnknown() || current.IsNull() || current.IsUnknown() || prior.Equal(current) {
		return current
	}
	priorJSON, priorValid := multiStepWithoutNullAssignees(prior.ValueString())
	currentJSON, currentValid := multiStepWithoutNullAssignees(current.ValueString())
	if priorValid && currentValid && reflect.DeepEqual(priorJSON, currentJSON) {
		return prior
	}
	return current
}

func multiStepWithoutNullAssignees(value string) (map[string]any, bool) {
	decoder := json.NewDecoder(strings.NewReader(value))
	decoder.UseNumber()
	var policy map[string]any
	if err := decoder.Decode(&policy); err != nil {
		return nil, false
	}
	var trailing any
	if decoder.Decode(&trailing) != io.EOF {
		return nil, false
	}
	steps, ok := policy["provisionSteps"].([]any)
	if !ok {
		return nil, false
	}
	for _, raw := range steps {
		step, _ := raw.(map[string]any)
		manual, _ := step["manual"].(map[string]any)
		if manual["assignee"] == nil {
			delete(manual, "assignee")
		}
	}
	return policy, true
}
