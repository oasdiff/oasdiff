// Package objectschema answers what an object schema says about one of its
// properties, where the schema is composed with allOf.
package objectschema

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// PropertyFacts is what an object schema says about one of its properties, gathered
// from the schema and its allOf branches.
type PropertyFacts struct {
	// Declared is set when the schema or one of its allOf branches lists the
	// property under properties.
	Declared bool
	// Required is set when a required list of the schema or of one of its
	// allOf branches names the property.
	Required bool
	// ReadOnly, WriteOnly and HasDefault are set when any declaration of the
	// property sets them.
	ReadOnly, WriteOnly, HasDefault bool
}

// Lookup returns what schema says about its property name.
//
// Every allOf branch applies to the same object, so the property's
// declaration, its annotations and the required list that names it can each
// be in a different branch.
func Lookup(schema *openapi3.Schema, name string) (property PropertyFacts) {
	for _, branch := range Branches(schema) {
		if slices.Contains(branch.Required, name) {
			property.Required = true
		}
		if ref := branch.Properties[name]; ref != nil && ref.Value != nil {
			property.Declared = true
			property.ReadOnly = property.ReadOnly || ref.Value.ReadOnly
			property.WriteOnly = property.WriteOnly || ref.Value.WriteOnly
			property.HasDefault = property.HasDefault || ref.Value.Default != nil
		}
	}
	return property
}

// Branches returns schema and the schemas that apply to every object it
// applies to: its allOf branches. A branch can have an allOf of its own, as a
// chain of schemas that extend one another does, so the branches are followed
// to any depth. Each schema is returned once.
//
// The other composition keywords are not followed: a oneOf or anyOf branch
// does not have to apply to the object.
func Branches(schema *openapi3.Schema) []*openapi3.Schema {
	var result []*openapi3.Schema
	seen := map[*openapi3.Schema]bool{}
	pending := []*openapi3.Schema{schema}
	for len(pending) > 0 {
		last := len(pending) - 1
		current := pending[last]
		pending = pending[:last]
		// seen also ends the walk when an allOf refers back to its own schema
		if current == nil || seen[current] {
			continue
		}
		seen[current] = true
		result = append(result, current)
		for _, branch := range current.AllOf {
			if branch != nil {
				pending = append(pending, branch.Value)
			}
		}
	}
	return result
}
