package checker

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// objectProperty is what an object schema says about one of its properties,
// gathered from the schema and its allOf branches.
type objectProperty struct {
	declared, requiredByAllOf, readOnly, writeOnly, hasDefault bool
}

// Every allOf branch applies to the same object. A property's declaration,
// annotations and required list can therefore live in different branches.
func lookupObjectProperty(schema *openapi3.Schema, name string) (property objectProperty) {
	seen := map[*openapi3.Schema]bool{}
	pending := []*openapi3.Schema{schema}
	for len(pending) > 0 {
		last := len(pending) - 1
		current := pending[last]
		pending = pending[:last]
		if current == nil || seen[current] {
			continue
		}
		seen[current] = true
		if current != schema && slices.Contains(current.Required, name) {
			property.requiredByAllOf = true
		}
		if ref := current.Properties[name]; ref != nil && ref.Value != nil {
			property.declared = true
			property.readOnly = property.readOnly || ref.Value.ReadOnly
			property.writeOnly = property.writeOnly || ref.Value.WriteOnly
			property.hasDefault = property.hasDefault || ref.Value.Default != nil
		}
		for _, branch := range current.AllOf {
			if branch != nil {
				pending = append(pending, branch.Value)
			}
		}
	}
	return property
}
