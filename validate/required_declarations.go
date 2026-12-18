package validate

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/internal/objectschema"
)

// requiredDeclarations returns the properties that object requires and
// declares with a keyword, each with the declaration that has the keyword.
// has tells whether a declaration has it.
//
// The required list and the declaration can be in different allOf branches of
// object. A property that one branch both requires and declares with the
// keyword is left to that branch, so that a schema extending another does not
// repeat its finding.
func requiredDeclarations(object *openapi3.Schema, has func(*openapi3.Schema) bool) map[string]*openapi3.Schema {
	result := map[string]*openapi3.Schema{}
	for _, schema := range objectschema.Branches(object) {
		for name := range schema.Properties {
			declaration := requiredDeclaration(object, name, has)
			if declaration == nil || slices.ContainsFunc(object.AllOf, func(branch *openapi3.SchemaRef) bool {
				return branch != nil && requiredDeclaration(branch.Value, name, has) != nil
			}) {
				continue
			}
			result[name] = declaration
		}
	}
	return result
}

// requiredDeclaration returns the declaration of the property name that has
// the keyword, if object requires the property, and nil otherwise.
func requiredDeclaration(object *openapi3.Schema, name string, has func(*openapi3.Schema) bool) *openapi3.Schema {
	if !objectschema.Lookup(object, name).Required {
		return nil
	}
	for _, schema := range objectschema.Branches(object) {
		if ref := schema.Properties[name]; ref != nil && ref.Value != nil && has(ref.Value) {
			return ref.Value
		}
	}
	return nil
}
