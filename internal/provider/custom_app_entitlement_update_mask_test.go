package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/conductorone/terraform-provider-conductorone/internal/sdk"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	tfresource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const maskEntitlementCollection = "/api/v1/apps/fixture-app/entitlements"
const maskEntitlementID = "fixture-masked-entitlement"

type maskedEntitlementAPI struct {
	mu   sync.Mutex
	row  map[string]any
	mask string
}

func (f *maskedEntitlementAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	const item = maskEntitlementCollection + "/" + maskEntitlementID
	switch {
	case r.Method == http.MethodPost && r.URL.Path == maskEntitlementCollection && f.row == nil:
		if err := json.NewDecoder(r.Body).Decode(&f.row); err != nil || f.row == nil {
			http.Error(w, "expected a create request", http.StatusBadRequest)
			return
		}
		f.row["id"] = maskEntitlementID
		f.row["appId"] = "fixture-app"
		f.row["provisionerPolicy"] = f.row["provisionPolicy"]
		delete(f.row, "provisionPolicy")
	case r.Method == http.MethodPost && r.URL.Path == item && f.row != nil:
		var input struct {
			Entitlement map[string]any `json:"entitlement"`
			UpdateMask  string         `json:"updateMask"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Entitlement == nil {
			http.Error(w, "expected an update request", http.StatusBadRequest)
			return
		}
		if input.UpdateMask == "" {
			http.Error(w, "fixture requires an update mask", http.StatusBadRequest)
			return
		}
		f.mask = input.UpdateMask
		for _, path := range strings.Split(f.mask, ",") {
			switch path {
			case "durationGrant":
				delete(f.row, "durationUnset")
			case "durationUnset":
				delete(f.row, "durationGrant")
			}
			if value, ok := input.Entitlement[path]; ok {
				f.row[path] = value
			} else {
				delete(f.row, path)
			}
		}
	case r.Method == http.MethodGet && r.URL.Path == item && f.row != nil:
	case r.Method == http.MethodDelete && r.URL.Path == item && f.row != nil:
		f.row = nil
		writeJSON(w, http.StatusOK, map[string]any{})
		return
	default:
		writeJSON(w, http.StatusNotFound, map[string]any{"code": 5, "message": "entitlement not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"appEntitlementView": map[string]any{"appEntitlement": f.row},
	})
}

func TestAccCustomAppEntitlementMaskedUpdates(t *testing.T) {
	fixture := &maskedEntitlementAPI{}
	server := httptest.NewServer(fixture)
	t.Cleanup(server.Close)
	provider := &multiStepTestProvider{
		ConductoroneProvider: ConductoroneProvider{version: "test"},
		client:               sdk.New(sdk.WithServerURL(server.URL), sdk.WithClient(server.Client())),
	}

	const addr = "conductorone_custom_app_entitlement.test"
	const manual = `manual = { instructions = "Keep this policy", user_ids = ["fixture-user"] }`
	const delegated = `delegated = { app_id = "another-app", entitlement_id = "another-entitlement" }`
	const config = `
resource "conductorone_custom_app_entitlement" "test" {
  app_id               = "fixture-app"
  app_resource_id      = "fixture-resource"
  app_resource_type_id = "fixture-type"
  display_name         = "Keep this name"
  description          = %q
  slug                 = "fixture"
  grant_policy_id      = %q
  revoke_policy_id     = %q
  %s
  provision_policy = {
    %s
  }
}
`
	cases := []struct {
		mask, description, grant, revoke, duration, provision string
	}{
		{"", "Keep this description", "grant1", "revoke1", `duration_grant = "1200s"`, manual},
		{"grantPolicyId", "Keep this description", "grant2", "revoke1", `duration_grant = "1200s"`, manual},
		{"revokePolicyId", "Keep this description", "grant2", "revoke2", `duration_grant = "1200s"`, manual},
		{"durationGrant", "Keep this description", "grant2", "revoke2", `duration_grant = "1800s"`, manual},
		{"durationUnset", "Keep this description", "grant2", "revoke2", `duration_unset = {}`, manual},
		{"description", "", "grant2", "revoke2", `duration_unset = {}`, manual},
		{"provisionerPolicy", "", "grant2", "revoke2", `duration_unset = {}`, delegated},
	}
	steps := make([]tfresource.TestStep, 0, len(cases))
	for _, tc := range cases {
		checks := noDriftAfterApply(t)
		if tc.mask != "" {
			checks.PreApply = []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)}
		}
		steps = append(steps, tfresource.TestStep{
			Config:           fmt.Sprintf(config, tc.description, tc.grant, tc.revoke, tc.duration, tc.provision),
			ConfigPlanChecks: checks,
			Check: func(*terraform.State) error {
				fixture.mu.Lock()
				defer fixture.mu.Unlock()
				if fixture.mask != tc.mask {
					return fmt.Errorf("update mask = %q, want %q", fixture.mask, tc.mask)
				}
				want := map[string]string{
					"id": maskEntitlementID, "displayName": "Keep this name", "description": tc.description,
					"grantPolicyId": tc.grant, "revokePolicyId": tc.revoke,
				}
				for field, value := range want {
					if fixture.row[field] != value {
						return fmt.Errorf("stored %s = %v, want %q", field, fixture.row[field], value)
					}
				}
				return nil
			},
		})
	}
	tfresource.Test(t, tfresource.TestCase{
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"conductorone": providerserver.NewProtocol6WithError(provider),
		},
		Steps: steps,
	})
}
