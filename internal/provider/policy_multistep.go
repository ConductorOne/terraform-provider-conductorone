package provider

import tfTypes "github.com/conductorone/terraform-provider-conductorone/internal/provider/types"

// Reconcile the API's null assignee default for corresponding provisioning steps.
func preservePolicyMultiStepState(prior, current map[string]tfTypes.PolicySteps) {
	for name, group := range current {
		priorSteps := prior[name].Steps
		for i := range min(len(priorSteps), len(group.Steps)) {
			before, after := priorSteps[i].Provision, group.Steps[i].Provision
			if before == nil || after == nil || before.ProvisionPolicy == nil || after.ProvisionPolicy == nil {
				continue
			}
			after.ProvisionPolicy.MultiStep = preserveManualAssigneeStyle(
				before.ProvisionPolicy.MultiStep,
				after.ProvisionPolicy.MultiStep,
			)
		}
	}
}
