package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/conductorone/terraform-provider-conductorone/internal/sdk"
	"github.com/conductorone/terraform-provider-conductorone/internal/sdk/models/shared"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	tfresource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

type multiStepPolicyAPI struct {
	mu     sync.Mutex
	policy *shared.Policy
}

func (f *multiStepPolicyAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	const collection = "/api/v1/policies"
	const id = "fixture-policy"
	const item = collection + "/" + id
	switch {
	case r.Method == http.MethodPost && r.URL.Path == collection && f.policy == nil,
		r.Method == http.MethodPost && r.URL.Path == item && f.policy != nil:
		input := &shared.Policy{}
		decoder := json.NewDecoder(r.Body)
		var err error
		if r.URL.Path == collection {
			err = decoder.Decode(input)
		} else {
			wrapped := struct {
				Policy *shared.Policy `json:"policy"`
			}{}
			err = decoder.Decode(&wrapped)
			input = wrapped.Policy
		}
		if err != nil || input == nil {
			http.Error(w, "expected a policy request", http.StatusBadRequest)
			return
		}
		steps := input.PolicySteps["provision"].Steps
		if len(steps) != 1 || steps[0].Provision == nil || steps[0].Provision.ProvisionPolicy == nil {
			http.Error(w, "expected one provisioning policy step", http.StatusBadRequest)
			return
		}
		multi, _ := steps[0].Provision.ProvisionPolicy.MultiStep.(map[string]any)
		manualSteps, _ := multi["provisionSteps"].([]any)
		if len(manualSteps) != 2 {
			http.Error(w, "expected two manual steps", http.StatusBadRequest)
			return
		}
		for _, raw := range manualSteps {
			step, _ := raw.(map[string]any)
			manual, ok := step["manual"].(map[string]any)
			if !ok {
				http.Error(w, "expected a manual step", http.StatusBadRequest)
				return
			}
			// Match C1's response for an omitted assignee.
			if _, present := manual["assignee"]; !present {
				manual["assignee"] = nil
			}
		}
		policyID := id
		input.ID = &policyID
		f.policy = input
	case r.Method == http.MethodGet && r.URL.Path == item && f.policy != nil:
	case r.Method == http.MethodDelete && r.URL.Path == item && f.policy != nil:
		f.policy = nil
		writeJSON(w, http.StatusOK, map[string]any{})
		return
	default:
		writeJSON(w, http.StatusNotFound, map[string]any{"code": 5, "message": "policy not found"})
		return
	}
	writeJSON(w, http.StatusOK, shared.GetPolicyResponse{Policy: f.policy})
}

func TestAccPolicyMultiStepLifecycle(t *testing.T) {
	server := httptest.NewServer(&multiStepPolicyAPI{})
	t.Cleanup(server.Close)
	provider := &multiStepTestProvider{
		ConductoroneProvider: ConductoroneProvider{version: "test"},
		client:               sdk.New(sdk.WithServerURL(server.URL), sdk.WithClient(server.Client())),
	}

	const addr = "conductorone_policy.fixture"
	const config = `
resource "conductorone_policy" "fixture" {
  display_name = "Two-step provisioning"
  description  = "Fixture"
  policy_type  = "POLICY_TYPE_PROVISION"
  policy_steps = {
    provision = {
      steps = [{
        provision = {
          provision_policy = {
            multi_step = jsonencode({
              provisionSteps = [
                { manual = { instructions = "First", userIds = ["fixture-user"] } },
                { manual = { instructions = %q, userIds = ["fixture-user"] } }
              ]
            })
          }
        }
      }]
    }
  }
}

output "second_step" {
  value = jsondecode(conductorone_policy.fixture.policy_steps["provision"].steps[0].provision.provision_policy.multi_step).provisionSteps[1].manual.instructions
}
`
	updateChecks := noDriftAfterApply(t)
	updateChecks.PreApply = []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)}
	tfresource.Test(t, tfresource.TestCase{
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"conductorone": providerserver.NewProtocol6WithError(provider),
		},
		Steps: []tfresource.TestStep{
			{
				Config:           fmt.Sprintf(config, "Second"),
				ConfigPlanChecks: noDriftAfterApply(t),
				Check:            tfresource.TestCheckOutput("second_step", "Second"),
			},
			{
				Config:           fmt.Sprintf(config, "Edited second step"),
				ConfigPlanChecks: updateChecks,
				Check:            tfresource.TestCheckOutput("second_step", "Edited second step"),
			},
		},
	})
}
