package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func runIntegrationImport(t *testing.T, r resource.Resource, id string) *resource.ImportStateResponse {
	t.Helper()
	ctx := context.Background()

	schemaResp := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema: %v", schemaResp.Diagnostics)
	}

	importer, ok := r.(resource.ResourceWithImportState)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithImportState", r)
	}

	// Mirror the framework: import starts from an all-null state object.
	resp := &resource.ImportStateResponse{
		State: tfsdk.State{
			Schema: schemaResp.Schema,
			Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
		},
	}
	importer.ImportState(ctx, resource.ImportStateRequest{ID: id}, resp)
	return resp
}

func integrationTypeName(r resource.Resource) string {
	m := &resource.MetadataResponse{}
	r.Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "conductorone"}, m)
	return m.TypeName
}

func TestIntegrationResourcesImportState(t *testing.T) {
	ctx := context.Background()
	constructors := getIntegrationResources()
	if len(constructors) == 0 {
		t.Fatal("no integration resources registered")
	}
	// Generated integration resources that exist in the package but are not yet
	// returned by getIntegrationResources(). Cover them too so every generated
	// ImportState is exercised.
	constructors = append(constructors,
		NewIntegrationAzureKubernetesServicesResource,
		NewIntegrationBeelineResource,
		NewIntegrationDocusignV2Resource,
		NewIntegrationIroncladResource,
		NewIntegrationLucidchartResource,
		NewIntegrationMicrosoftDynamics365Resource,
		NewIntegrationNotionResource,
		NewIntegrationOracleCloudInfrastructureResource,
		NewIntegrationOracleIdcsResource,
		NewIntegrationZuperResource,
	)

	for _, newResource := range constructors {
		r := newResource()
		t.Run(integrationTypeName(r), func(t *testing.T) {
			resp := runIntegrationImport(t, r, `{"app_id": "app-123", "id": "conn-456"}`)
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}

			var appID, id types.String
			resp.Diagnostics.Append(resp.State.GetAttribute(ctx, path.Root("app_id"), &appID)...)
			resp.Diagnostics.Append(resp.State.GetAttribute(ctx, path.Root("id"), &id)...)
			if resp.Diagnostics.HasError() {
				t.Fatalf("reading state: %v", resp.Diagnostics)
			}
			if appID.ValueString() != "app-123" {
				t.Errorf("app_id = %q, want %q", appID.ValueString(), "app-123")
			}
			if id.ValueString() != "conn-456" {
				t.Errorf("id = %q, want %q", id.ValueString(), "conn-456")
			}
		})
	}
}

func TestIntegrationImportStateInvalidIDs(t *testing.T) {
	r := NewIntegrationAirbyteResource()

	cases := map[string]struct {
		id      string
		summary string
	}{
		"plain string":   {id: "conn-456", summary: "Invalid ID"},
		"unknown field":  {id: `{"app_id": "a", "id": "b", "extra": "c"}`, summary: "Invalid ID"},
		"missing app_id": {id: `{"id": "b"}`, summary: "Missing required field"},
		"missing id":     {id: `{"app_id": "a"}`, summary: "Missing required field"},
		"empty object":   {id: `{}`, summary: "Missing required field"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			resp := runIntegrationImport(t, r, tc.id)
			if !resp.Diagnostics.HasError() {
				t.Fatal("expected an error diagnostic")
			}
			if got := resp.Diagnostics.Errors()[0].Summary(); got != tc.summary {
				t.Errorf("summary = %q, want %q", got, tc.summary)
			}
		})
	}
}
