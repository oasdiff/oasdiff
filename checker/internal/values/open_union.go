package values

import (
	"math"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// OpenUnionAccepted reports whether every base union around an enum already
// accepted value through another of its anyOf branches, as it does for
// `anyOf: [{enum: [a, b]}, {type: string}]`. A client written against that
// contract already handles any string, and a server already accepted any
// string, so adding the value to the enum widens nothing.
//
// oneOf is left out: a value that matches two branches is invalid there, so an
// enum that grows into its sibling's values narrows the union. The walk
// reports a shared enum schema once, for every place it is at, so it counts
// as accepted only when every reference to it is such a branch.
//
// property is where the walk found the schema that has the enum, and
// propertyDiff is the diff of that schema.
func OpenUnionAccepted(property schemawalk.Property, propertyDiff *diff.SchemaDiff, value any, referrers func() schemawalk.Referrers) bool {
	return everyUnionAccepts(property, propertyDiff, value, referrers, func(union *diff.SchemaDiff) *openapi3.Schema { return union.Base })
}

// OpenUnionStillAccepts is OpenUnionAccepted for a value removed from the
// enum: every revision union around it still accepts value through another
// of its anyOf branches. A request carrying the value stays valid and a
// response may still carry it, so removing it from the enum narrows nothing.
// The revision decides because it is the schema the server validates with
// after the change.
func OpenUnionStillAccepts(property schemawalk.Property, propertyDiff *diff.SchemaDiff, value any, referrers func() schemawalk.Referrers) bool {
	return everyUnionAccepts(property, propertyDiff, value, referrers, func(union *diff.SchemaDiff) *openapi3.Schema { return union.Revision })
}

// everyUnionAccepts reports whether every union around the enum accepts value
// through a sibling anyOf branch, in the schema side picks from the union.
func everyUnionAccepts(property schemawalk.Property, propertyDiff *diff.SchemaDiff, value any, referrers func() schemawalk.Referrers, side func(*diff.SchemaDiff) *openapi3.Schema) bool {
	if property.Name != "" {
		return false
	}
	unions := referrers().Parents(propertyDiff)
	// the schema of a body or of a parameter is inside no union
	if len(unions) == 0 {
		return false
	}
	return !slices.ContainsFunc(unions, func(union *diff.SchemaDiff) bool {
		return !anyOfSiblingAccepts(union, propertyDiff, value, side)
	})
}

// anyOfSiblingAccepts reports whether branch is an anyOf branch of union and
// the schema side picks from union accepts value through any of its branches.
// The branch itself never qualifies: it has an enum keyword.
func anyOfSiblingAccepts(union *diff.SchemaDiff, branch *diff.SchemaDiff, value any, side func(*diff.SchemaDiff) *openapi3.Schema) bool {
	if union == nil || union.AnyOfDiff == nil || side(union) == nil {
		return false
	}
	if !slices.ContainsFunc(union.AnyOfDiff.Modified, func(m *diff.ModifiedSubschema) bool { return m.Diff == branch }) {
		return false
	}
	return slices.ContainsFunc(side(union).AnyOf, func(sibling *openapi3.SchemaRef) bool {
		return sibling != nil && acceptsEveryValueOfType(sibling.Value, value)
	})
}

// acceptsEveryValueOfType reports whether schema accepts any value of value's
// JSON type: it validates the same as a schema with its type alone, and the
// type permits the value. Annotations such as a description, and extensions,
// are ignored.
func acceptsEveryValueOfType(schema *openapi3.Schema, value any) bool {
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
