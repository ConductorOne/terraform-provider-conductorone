package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/conductorone/terraform-provider-conductorone/internal/sdk"
	"github.com/conductorone/terraform-provider-conductorone/internal/sdk/models/shared"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

type integrationImportTestProvider struct {
	provider.Provider
	client *sdk.ConductoroneAPI
}

func (p integrationImportTestProvider) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	resp.ResourceData = p.client
}

func TestIntegrationImportHydratesConfigOnFirstRead(t *testing.T) {
	const resourceType = "conductorone_integration_okta"
	var reads atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet || req.URL.Path != "/api/v1/apps/app-1/connectors/connector-1" {
			t.Errorf("unexpected API request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		config := map[string]map[string]string{
			"okta_domain":                  {"stringValue": "fixture.okta.com"},
			"okta_dont_sync_inactive_apps": {"stringValue": "true"},
			"okta_api_key":                 {"stringValue": "redacted"},
		}
		if reads.Add(1) > 1 {
			config["okta_extract_aws_saml_roles"] = map[string]string{"stringValue": "true"}
		}
		w.Header().Set("Content-Type", "application/json")
		err := json.NewEncoder(w).Encode(map[string]any{"connectorView": map[string]any{"connector": map[string]any{
			"appId": "app-1", "id": "connector-1",
			"config": map[string]any{"@type": envConfigType, "configuration": config},
		}}})
		if err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(api.Close)

	ctx := t.Context()
	client := sdk.New(sdk.WithServerURL(api.URL), sdk.WithSecurity(shared.Security{BearerAuth: "fixture", Oauth: "fixture"}))
	server := providerserver.NewProtocol6(integrationImportTestProvider{Provider: New("test")(), client: client})()
	schemas, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	require.NoError(t, err)
	require.Empty(t, schemas.Diagnostics)
	providerType := schemas.Provider.ValueType()
	config, err := tfprotov6.NewDynamicValue(providerType, tftypes.NewValue(providerType, nil))
	require.NoError(t, err)
	configured, err := server.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: &config})
	require.NoError(t, err)
	require.Empty(t, configured.Diagnostics)

	for _, id := range []string{"connector-1", `{"app_id":"app-1"}`, `{"app_id":"app-1","id":"connector-1","extra":true}`, `{"app_id":"app-1","id":"connector-1"} {}`} {
		result, err := server.ImportResourceState(ctx, &tfprotov6.ImportResourceStateRequest{TypeName: resourceType, ID: id})
		require.NoError(t, err)
		require.NotEmpty(t, result.Diagnostics, "import accepted %q", id)
		require.Empty(t, result.ImportedResources)
	}
	imported, err := server.ImportResourceState(ctx, &tfprotov6.ImportResourceStateRequest{
		TypeName: resourceType, ID: `{"app_id":"app-1","id":"connector-1"}`,
	})
	require.NoError(t, err)
	require.Empty(t, imported.Diagnostics)
	require.Len(t, imported.ImportedResources, 1)
	require.Zero(t, reads.Load())
	pending := imported.ImportedResources[0]
	stateType := schemas.ResourceSchemas[resourceType].ValueType()
	first, err := server.ReadResource(ctx, &tfprotov6.ReadResourceRequest{
		TypeName: resourceType, CurrentState: pending.State, Private: pending.Private,
	})
	require.NoError(t, err)
	require.Empty(t, first.Diagnostics)
	value, err := first.NewState.Unmarshal(stateType)
	require.NoError(t, err)
	var attrs map[string]tftypes.Value
	require.NoError(t, value.As(&attrs))
	require.True(t, attrs["okta_dont_sync_inactive_apps"].Equal(tftypes.NewValue(tftypes.Bool, true)))
	require.True(t, attrs["okta_domain"].Equal(tftypes.NewValue(tftypes.String, "fixture.okta.com")))
	require.True(t, attrs["okta_api_key"].IsNull())

	second, err := server.ReadResource(ctx, &tfprotov6.ReadResourceRequest{
		TypeName: resourceType, CurrentState: first.NewState, Private: first.Private,
	})
	require.NoError(t, err)
	require.Empty(t, second.Diagnostics)
	value, err = second.NewState.Unmarshal(stateType)
	require.NoError(t, err)
	require.NoError(t, value.As(&attrs))
	require.True(t, attrs["okta_extract_aws_saml_roles"].IsNull())
	require.Equal(t, int32(2), reads.Load())
}
