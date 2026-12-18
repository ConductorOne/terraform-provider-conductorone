package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/conductorone/terraform-provider-conductorone/internal/sdk"
	"github.com/conductorone/terraform-provider-conductorone/internal/sdk/models/shared"
	tfprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	tfresource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

type multiStepTestProvider struct {
	ConductoroneProvider
	client *sdk.ConductoroneAPI
}

func (p *multiStepTestProvider) Configure(_ context.Context, _ tfprovider.ConfigureRequest, resp *tfprovider.ConfigureResponse) {
	resp.ResourceData = p.client
	resp.DataSourceData = p.client
}

type multiStepEntitlementAPI struct {
	mu          sync.Mutex
	entitlement map[string]any
	policyField string
}

func (f *multiStepEntitlementAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	const collection = "/api/v1/apps/fixture-app/entitlements"
	const id = "fixture-entitlement"
	const item = collection + "/" + id

	switch {
	case r.URL.Path == collection && r.Method == http.MethodPost && f.entitlement == nil,
		r.URL.Path == item && r.Method == http.MethodPost && f.entitlement != nil:
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		entitlement := body
		if r.URL.Path == item {
			entitlement, _ = body["entitlement"].(map[string]any)
		}
		if policy, ok := entitlement["provisionPolicy"]; ok {
			entitlement["provisionerPolicy"] = policy
			delete(entitlement, "provisionPolicy")
		}
		policy, _ := entitlement[f.policyField].(map[string]any)
		multiStep, _ := policy["multiStep"].(map[string]any)
		steps, _ := multiStep["provisionSteps"].([]any)
		if len(steps) != 2 {
			http.Error(w, "expected two provision steps", http.StatusBadRequest)
			return
		}
		for _, step := range steps {
			fields, _ := step.(map[string]any)
			manual, ok := fields["manual"].(map[string]any)
			if !ok {
				http.Error(w, "expected a manual provision step", http.StatusBadRequest)
				return
			}
			// C1 returns an explicit JSON null for an omitted assignee.
			if _, exists := manual["assignee"]; !exists {
				manual["assignee"] = nil
			}
		}
		entitlement["id"] = id
		entitlement["appId"] = "fixture-app"
		f.entitlement = entitlement
	case r.URL.Path == item && r.Method == http.MethodGet && f.entitlement != nil:
	case r.URL.Path == item && r.Method == http.MethodDelete && f.entitlement != nil:
		f.entitlement = nil
		writeJSON(w, http.StatusOK, map[string]any{})
		return
	default:
		writeJSON(w, http.StatusNotFound, map[string]any{"code": 5, "message": "entitlement not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"appEntitlementView": map[string]any{"appEntitlement": f.entitlement},
	})
}

func TestAccCustomAppEntitlementMultiStepLifecycle(t *testing.T) {
	const identity = `
  app_resource_id      = "fixture-resource"
  app_resource_type_id = "fixture-type"
`
	for _, tc := range []struct {
		attribute   string
		policyField string
	}{
		{"deprovisioner_policy", "deprovisionerPolicy"},
		{"provision_policy", "provisionerPolicy"},
		{"provisioner_policy", "provisionerPolicy"},
	} {
		t.Run(tc.attribute, func(t *testing.T) {
			testAppEntitlementMultiStepLifecycle(t, "conductorone_custom_app_entitlement", identity, tc.attribute,
				&multiStepEntitlementAPI{policyField: tc.policyField})
		})
	}
}

func TestAccAdoptedAppEntitlementMultiStepLifecycle(t *testing.T) {
	const identity = `  id = "fixture-entitlement"`
	for _, tc := range []struct {
		attribute   string
		policyField string
	}{
		{"deprovisioner_policy", "deprovisionerPolicy"},
		{"provision_policy", "provisionerPolicy"},
	} {
		t.Run(tc.attribute, func(t *testing.T) {
			testAppEntitlementMultiStepLifecycle(t, "conductorone_app_entitlement", identity, tc.attribute, &multiStepEntitlementAPI{
				policyField: tc.policyField,
				entitlement: map[string]any{"id": "fixture-entitlement", "appId": "fixture-app"},
			})
		})
	}
}

func testAppEntitlementMultiStepLifecycle(t *testing.T, resourceName, identity, attribute string, api *multiStepEntitlementAPI) {
	t.Helper()
	server := httptest.NewServer(api)
	t.Cleanup(server.Close)
	client := sdk.New(sdk.WithServerURL(server.URL), sdk.WithClient(server.Client()),
		sdk.WithSecurity(shared.Security{BearerAuth: "fixture-token"}))
	provider := &multiStepTestProvider{
		ConductoroneProvider: ConductoroneProvider{version: "test"},
		client:               client,
	}

	const config = `
resource %q "test" {
  app_id       = "fixture-app"
  display_name = "Fixture"
  description  = "Fixture"
  slug         = "fixture"
%s

  %s = {
    multi_step = jsonencode({
      provisionSteps = [
        {
          manual = {
            instructions = "Remove application access"
            userIds      = ["fixture-app-admin"]
          }
        },
        {
          manual = {
            instructions = %q
            userIds      = ["fixture-security-admin"]
          }
        }
      ]
    })
  }
}
`
	address := resourceName + ".test"
	const initialInstructions = "Revoke remaining credentials"
	const updatedInstructions = "Revoke and rotate remaining credentials"
	initialConfig := fmt.Sprintf(config, resourceName, identity, attribute, initialInstructions)
	updatedConfig := fmt.Sprintf(config, resourceName, identity, attribute, updatedInstructions)
	var initialCheck, updatedCheck tfresource.TestCheckFunc
	if resourceName == "conductorone_custom_app_entitlement" && attribute == "provision_policy" {
		mirrorOutput := fmt.Sprintf(`
output "mirrored_step" {
  value = jsondecode(%s.provisioner_policy.multi_step).provisionSteps[1].manual.instructions
}
`, address)
		initialConfig += mirrorOutput
		updatedConfig += mirrorOutput
		initialCheck = tfresource.TestCheckOutput("mirrored_step", initialInstructions)
		updatedCheck = tfresource.TestCheckOutput("mirrored_step", updatedInstructions)
	}
	updateChecks := noDriftAfterApply(t)
	updateChecks.PreApply = []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)}
	tfresource.Test(t, tfresource.TestCase{
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"conductorone": providerserver.NewProtocol6WithError(provider),
		},
		Steps: []tfresource.TestStep{
			{
				Config:           initialConfig,
				Check:            initialCheck,
				ConfigPlanChecks: noDriftAfterApply(t),
			},
			{
				Config:           updatedConfig,
				Check:            updatedCheck,
				ConfigPlanChecks: updateChecks,
			},
		},
	})
}
