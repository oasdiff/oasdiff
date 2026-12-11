package object

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// Property is what an object schema says about one of its properties,
// gathered from the schema and its allOf branches.
type Property struct {
	// Declared is set when the schema or one of its allOf branches lists the
	// property under properties.
	Declared bool
	// RequiredElsewhere is set when the property is required by a required
	// list other than the one that changed. A change to a required list has
	// no effect while another one still names the property.
	RequiredElsewhere bool
	// ReadOnly, WriteOnly and HasDefault are set when any declaration of the
	// property sets them.
	ReadOnly, WriteOnly, HasDefault bool
}

// Lookup returns what schema says about its property name.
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
func Lookup(schema *openapi3.Schema, changed *openapi3.Schema, name string) (property Property) {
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
			property.RequiredElsewhere = true
		}
		if ref := current.Properties[name]; ref != nil && ref.Value != nil {
			property.Declared = true
			property.ReadOnly = property.ReadOnly || ref.Value.ReadOnly
			property.WriteOnly = property.WriteOnly || ref.Value.WriteOnly
			property.HasDefault = property.HasDefault || ref.Value.Default != nil
		}
		for _, branch := range current.AllOf {
			if branch != nil {
				pending = append(pending, branch.Value)
			}
		}
	}
	return property
}

// RequiredInBase reports whether the base requires property in an object it
// belongs to. The required list that names it can be in any allOf branch of
// the object, not only in the schema that declares the property. Where
// several references name the schema that declares the property, each can put
// it in another object, and the property counts as required if any of them
// requires it: a change to it then reaches a place that requires it.
func RequiredInBase(references schemawalk.References, property schemawalk.Property) bool {
	return slices.ContainsFunc(objectsOf(references, property), func(object *diff.SchemaDiff) bool {
		return requiredBy(object.Base, property.Name)
	})
}

// RequiredInRevision is RequiredInBase for the revision.
func RequiredInRevision(references schemawalk.References, property schemawalk.Property) bool {
	return slices.ContainsFunc(objectsOf(references, property), func(object *diff.SchemaDiff) bool {
		return requiredBy(object.Revision, property.Name)
	})
}

// objectsOf returns the objects the property belongs to: the one the walk
// reached it in, and the ones the other references to its schema put it in.
func objectsOf(references schemawalk.References, property schemawalk.Property) []*diff.SchemaDiff {
	objects := []*diff.SchemaDiff{property.Object}
	for _, object := range references.Objects(property.Parent) {
		if !slices.Contains(objects, object) {
			objects = append(objects, object)
		}
	}
	return objects
}

func requiredBy(object *openapi3.Schema, name string) bool {
	// no required list changed here, so every list of the object counts
	return Lookup(object, nil, name).RequiredElsewhere
}
