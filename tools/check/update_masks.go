package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

var updateMaskSpecPath = flag.String("spec", "openapi-applied.yaml", "effective OpenAPI for the update-masks check")

type maskSpec struct {
	Paths      map[string]map[string]yaml.Node
	Components struct {
		Schemas       map[string]maskSchema
		RequestBodies map[string]maskRequestBody `yaml:"requestBodies"`
	}
}

type maskSchema struct {
	Ref        string `yaml:"$ref"`
	ReadOnly   bool   `yaml:"readOnly"`
	Properties map[string]maskSchema
	AllOf      []maskSchema `yaml:"allOf"`
	AnyOf      []maskSchema `yaml:"anyOf"`
	OneOf      []maskSchema `yaml:"oneOf"`
}

type maskRequestBody struct {
	Ref     string `yaml:"$ref"`
	Content map[string]struct{ Schema maskSchema }
}

type maskOperation struct {
	ID              string          `yaml:"operationId"`
	EntityOperation any             `yaml:"x-speakeasy-entity-operation"`
	RequestBody     maskRequestBody `yaml:"requestBody"`
	Parameters      []struct{ Name, In string }
}

func terraformUpdate(operation any) bool {
	switch value := operation.(type) {
	case string:
		parts := strings.Split(value, "#")
		return len(parts) > 1 && strings.Contains(","+parts[1]+",", ",update,")
	case []any:
		for _, entry := range value {
			if terraformUpdate(entry) {
				return true
			}
		}
	case map[string]any:
		return terraformUpdate(value["terraform-resource"]) || terraformUpdate(value["entityOperation"])
	}
	return false
}

func localRefName(ref, prefix string) string {
	return strings.NewReplacer("~1", "/", "~0", "~").Replace(strings.TrimPrefix(ref, prefix))
}

func (spec maskSpec) hasMask(schema maskSchema, seen map[string]bool) bool {
	for name, field := range schema.Properties {
		if (name == "updateMask" || name == "update_mask") && !field.ReadOnly {
			return true
		}
	}
	if strings.HasPrefix(schema.Ref, "#/components/schemas/") && !seen[schema.Ref] {
		seen[schema.Ref] = true
		if spec.hasMask(spec.Components.Schemas[localRefName(schema.Ref, "#/components/schemas/")], seen) {
			return true
		}
	}
	for _, variants := range [][]maskSchema{schema.AllOf, schema.AnyOf, schema.OneOf} {
		for _, variant := range variants {
			if spec.hasMask(variant, seen) {
				return true
			}
		}
	}
	return false
}

func (spec maskSpec) maskedUpdates() (map[string]string, error) {
	updates := map[string]string{}
	for path, methods := range spec.Paths {
		for method, node := range methods {
			switch method {
			case "post", "put", "patch", "get", "delete", "head", "options", "trace":
			default:
				continue
			}
			var operation maskOperation
			if err := node.Decode(&operation); err != nil {
				return nil, fmt.Errorf("decode %s %s: %w", method, path, err)
			}
			if !terraformUpdate(operation.EntityOperation) {
				continue
			}
			body := operation.RequestBody
			if strings.HasPrefix(body.Ref, "#/components/requestBodies/") {
				body = spec.Components.RequestBodies[localRefName(body.Ref, "#/components/requestBodies/")]
			}
			masked := false
			for _, media := range body.Content {
				masked = masked || spec.hasMask(media.Schema, map[string]bool{})
			}
			for _, parameter := range operation.Parameters {
				masked = masked || (parameter.In == "query" && (parameter.Name == "updateMask" || parameter.Name == "update_mask"))
			}
			if masked {
				if operation.ID == "" {
					return nil, fmt.Errorf("masked Terraform update has no operationId: %s %s", method, path)
				}
				updates[operation.ID] = strings.ToUpper(method) + " " + path
			}
		}
	}
	return updates, nil
}

func maskRequestVariable(expr ast.Expr) string {
	address, ok := expr.(*ast.UnaryExpr)
	if !ok || address.Op != token.AND {
		return ""
	}
	selector, ok := address.X.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "UpdateMask" {
		return ""
	}
	root := selector.X
	for {
		part, ok := root.(*ast.SelectorExpr)
		if !ok {
			break
		}
		root = part.X
	}
	if variable, ok := root.(*ast.Ident); ok {
		return variable.Name
	}
	return ""
}

// Check the generated Update method invokes the helper on the same request
// variable passed to the SDK, before sending it. Patch files aren't evidence
// that the compiled provider actually contains the call.
func wiredUpdateMasks(files []*ast.File) map[string]bool {
	wired := map[string]bool{}
	for _, file := range files {
		for _, decl := range file.Decls {
			method, ok := decl.(*ast.FuncDecl)
			if !ok || method.Recv == nil || method.Name.Name != "Update" || method.Body == nil || len(method.Type.Params.List) < 2 {
				continue
			}
			parameter := method.Type.Params.List[1]
			requestType, ok := parameter.Type.(*ast.SelectorExpr)
			if !ok || requestType.Sel.Name != "UpdateRequest" || len(parameter.Names) != 1 {
				continue
			}
			maskCalls := map[string]string{}
			ast.Inspect(method.Body, func(node ast.Node) bool {
				if _, nested := node.(*ast.FuncLit); nested {
					return false
				}
				call, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				if fn, ok := call.Fun.(*ast.Ident); ok && fn.Name == "setUpdateMask" && len(call.Args) == 4 {
					req, ok := call.Args[0].(*ast.Ident)
					if !ok || req.Name != parameter.Names[0].Name {
						return true
					}
					if id, ok := call.Args[1].(*ast.BasicLit); ok && id.Kind == token.STRING {
						if name := maskRequestVariable(call.Args[2]); name != "" {
							operation, _ := strconv.Unquote(id.Value)
							maskCalls[name] = operation
						}
					}
					return true
				}
				fn, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				group, ok := fn.X.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				client, ok := group.X.(*ast.SelectorExpr)
				if !ok || client.Sel.Name != "client" {
					return true
				}
				for _, arg := range call.Args {
					if deref, ok := arg.(*ast.StarExpr); ok {
						arg = deref.X
					}
					if variable, ok := arg.(*ast.Ident); ok && maskCalls[variable.Name] != "" {
						wired[maskCalls[variable.Name]] = true
					}
				}
				return true
			})
		}
	}
	return wired
}

func runUpdateMasks() (int, error) {
	data, err := os.ReadFile(*updateMaskSpecPath)
	if err != nil {
		return 0, err
	}
	var spec maskSpec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return 0, err
	}
	updates, err := spec.maskedUpdates()
	if err != nil {
		return 0, err
	}
	paths, err := filepath.Glob("internal/provider/*.go")
	if err != nil {
		return 0, err
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return 0, err
		}
		files = append(files, file)
	}
	wired := wiredUpdateMasks(files)
	baseline, err := os.ReadFile("tools/check/update_masks_baseline.txt")
	if err != nil {
		return 0, err
	}
	known := map[string]bool{}
	for _, line := range strings.Split(string(baseline), "\n") {
		if id := strings.TrimSpace(line); id != "" && !strings.HasPrefix(id, "#") {
			known[id] = true
		}
	}
	var missing []string
	for id, route := range updates {
		if !wired[id] && !known[id] {
			missing = append(missing, fmt.Sprintf("%s (%s)", id, route))
		}
	}
	sort.Strings(missing)
	for _, entry := range missing {
		pf(os.Stderr, "Terraform update has updateMask but does not call setUpdateMask: %s\n", entry)
	}
	return len(missing), nil
}
