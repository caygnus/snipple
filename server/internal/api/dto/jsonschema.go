package dto

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect" //nolint:depguard // Huma's registry takes a reflect.Type; this is the only use

	"github.com/danielgtaylor/huma/v2"

	"github.com/caygnus/snipple/server/pkg/sources"
)

var errNoSchema = errors.New("schema not registered")

const (
	savedPostID   = "https://github.com/caygnus/snipple/blob/main/api/schemas/saved-post.v1.json"
	draft202012   = "https://json-schema.org/draft/2020-12/schema"
	componentsRef = "#/components/schemas/"
	defsRef       = "#/$defs/"
)

// RegisterSavedPost puts SavedPost in the components: CreateItemRequest flattens it, so no operation names it.
func RegisterSavedPost(api huma.API) {
	api.OpenAPI().Components.Schemas.Schema(reflect.TypeFor[sources.SavedPost](), true, "")
}

// SavedPostJSONSchema is api/schemas/saved-post.v1.json: the SavedPost schema from the registry
// as a standalone JSON Schema 2020-12 document, its parts under $defs.
func SavedPostJSONSchema(api huma.API) ([]byte, error) {
	reg := api.OpenAPI().Components.Schemas

	root, err := schemaMap(reg, "SavedPost")
	if err != nil {
		return nil, err
	}

	defs := map[string]any{}

	for queue := rewriteRefs(root); len(queue) > 0; queue = queue[1:] {
		name := queue[0]
		if _, done := defs[name]; done {
			continue
		}

		part, err := schemaMap(reg, name)
		if err != nil {
			return nil, err
		}

		defs[name] = part
		queue = append(queue, rewriteRefs(part)...)
	}

	root["$schema"] = draft202012
	root["$id"] = savedPostID
	root["title"] = sources.Format
	root["$defs"] = defs

	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal saved post schema: %w", err)
	}

	return append(out, '\n'), nil
}

// schemaMap decodes one registered schema into a map.
func schemaMap(reg huma.Registry, name string) (map[string]any, error) {
	schema, ok := reg.Map()[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", errNoSchema, name)
	}

	raw, err := json.Marshal(schema)
	if err != nil {
		return nil, fmt.Errorf("marshal schema %s: %w", name, err)
	}

	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("decode schema %s: %w", name, err)
	}

	return out, nil
}

// rewriteRefs points every $ref under v at $defs and returns the names it found.
func rewriteRefs(v any) []string {
	var names []string

	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			if ref, ok := val.(string); ok && k == "$ref" {
				name := ref[len(componentsRef):]
				x[k] = defsRef + name
				names = append(names, name)
			} else {
				names = append(names, rewriteRefs(val)...)
			}
		}
	case []any:
		for _, val := range x {
			names = append(names, rewriteRefs(val)...)
		}
	}

	return names
}
