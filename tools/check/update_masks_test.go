package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestMaskedTerraformUpdates(t *testing.T) {
	const specYAML = `
paths:
  /thing:
    post:
      operationId: api.update
      x-speakeasy-entity-operation:
        terraform-resource:
          - entityOperation: Thing#update#2
      requestBody:
        content:
          application/json:
            schema:
              allOf:
                - $ref: '#/components/schemas/Request'
    get:
      operationId: api.read
      x-speakeasy-entity-operation:
        terraform-datasource: Thing#read
      parameters:
        - {name: updateMask, in: query}
components:
  schemas:
    Request:
      properties:
        updateMask: {type: string}
`
	var spec maskSpec
	if err := yaml.Unmarshal([]byte(specYAML), &spec); err != nil {
		t.Fatal(err)
	}
	updates, err := spec.maskedUpdates()
	if err != nil || len(updates) != 1 || updates["api.update"] != "POST /thing" {
		t.Fatalf("updates = %v, err = %v", updates, err)
	}
}

func TestUpdateMaskWiringUsesSentRequest(t *testing.T) {
	const prefix = `package provider
func (r *ThingResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {`
	const mask = `setUpdateMask(req, "api.update", &request.Body.UpdateMask, fields)`
	const send = `r.client.Thing.Update(ctx, *request)`
	for _, tt := range []struct {
		name, body string
		want       bool
	}{
		{"wired", mask + "\n" + send, true},
		{"absent", send, false},
		{"different request", mask + `
			r.client.Thing.Update(ctx, *other)`, false},
		{"different plan", `setUpdateMask(other, "api.update", &request.Body.UpdateMask, fields)` + "\n" + send, false},
		{"too late", send + "\n" + mask, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			file, err := parser.ParseFile(token.NewFileSet(), "resource.go", prefix+"\n"+tt.body+"\n}", 0)
			if err != nil {
				t.Fatal(err)
			}
			if got := wiredUpdateMasks([]*ast.File{file})["api.update"]; got != tt.want {
				t.Fatalf("wired = %t, want %t", got, tt.want)
			}
		})
	}
}
