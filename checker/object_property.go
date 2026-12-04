package checker

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
)

// objectProperty is what an object schema says about one of its properties,
// gathered from the schema and its allOf branches.
type objectProperty struct {
	// declared is set when the schema or one of its allOf branches lists the
	// property under properties.
	declared bool
	// requiredElsewhere is set when the property is required by a required
	// list other than the one that changed. A change to a required list has
	// no effect while another one still names the property.
	requiredElsewhere bool
	// readOnly, writeOnly and hasDefault are set when any declaration of the
	// property sets them.
	readOnly, writeOnly, hasDefault bool
}

// lookupObjectProperty returns what schema says about its property name.
// changed is the schema, schema itself or one of its allOf branches, whose
// required list changed.
//
// Every allOf branch applies to the same object, so the property's
// declaration, its annotations and the required list that names it can each
// be in a different branch. A branch can have an allOf of its own, as a chain
// of schemas that extend one another does, so the branches are followed to
// any depth.
//
// The other composition keywords are not followed: a oneOf or anyOf branch
// does not have to apply to the object.
func lookupObjectProperty(schema *openapi3.Schema, changed *openapi3.Schema, name string) (property objectProperty) {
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
		if current != changed && slices.Contains(current.Required, name) {
			property.requiredElsewhere = true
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

// requiredInBase reports whether the base object requires property. The
// required list that names it can be in any allOf branch of the object, not
// only in the schema that declares the property.
func requiredInBase(property schemawalk.Property) bool {
	return requiredBy(property.Object.Base, property.Name)
}

// requiredInRevision is requiredInBase for the revision.
func requiredInRevision(property schemawalk.Property) bool {
	return requiredBy(property.Object.Revision, property.Name)
}

func requiredBy(object *openapi3.Schema, name string) bool {
	// no required list changed here, so every list of the object counts
	return lookupObjectProperty(object, nil, name).requiredElsewhere
}
