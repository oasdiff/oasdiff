package values

import (
	"math"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/diff"
)

// AnyOfSiblingAccepts reports whether branch is an anyOf branch of union and
// union's base already accepted value through any of its branches. The
// branch itself never qualifies: it has an enum keyword.
func AnyOfSiblingAccepts(union *diff.SchemaDiff, branch *diff.SchemaDiff, value any) bool {
	if union == nil || union.AnyOfDiff == nil || union.Base == nil {
		return false
	}
	if !slices.ContainsFunc(union.AnyOfDiff.Modified, func(m *diff.ModifiedSubschema) bool { return m.Diff == branch }) {
		return false
	}
	return slices.ContainsFunc(union.Base.AnyOf, func(sibling *openapi3.SchemaRef) bool {
		return sibling != nil && AcceptsEveryValueOfType(sibling.Value, value)
	})
}

// AcceptsEveryValueOfType reports whether schema accepts any value of value's
// JSON type: it validates the same as a schema with its type alone, and the
// type permits the value. Annotations such as a description, and extensions,
// are ignored.
func AcceptsEveryValueOfType(schema *openapi3.Schema, value any) bool {
	if schema == nil {
		return false
	}
	if schema.Always != nil {
		return *schema.Always
	}
	typeOnly := &openapi3.SchemaRef{Value: &openapi3.Schema{Type: schema.Type}}
	config := diff.NewConfig(diff.WithExcludeElements([]string{diff.ExcludeExtensionsOption}))
	if !diff.SchemaRefsValidationEquivalent(config, typeOnly, &openapi3.SchemaRef{Value: schema}) {
		return false
	}
	return slices.ContainsFunc(jsonTypes(value), schema.Type.Permits)
}

// jsonTypes returns the JSON Schema types that value is an instance of.
func jsonTypes(value any) []string {
	switch v := value.(type) {
	case string:
		return []string{"string"}
	case bool:
		return []string{"boolean"}
	case nil:
		return []string{"null"}
	case float64:
		if v == math.Trunc(v) {
			return []string{"number", "integer"}
		}
		return []string{"number"}
	case int, int64:
		return []string{"number", "integer"}
	}
	return nil
}
