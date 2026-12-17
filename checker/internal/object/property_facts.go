package object

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// PropertyFacts is what an object schema says about one of its properties,
// gathered from the schema and its allOf branches.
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
// be in a different branch. A branch can have an allOf of its own, as a chain
// of schemas that extend one another does, so the branches are followed to
// any depth.
//
// The other composition keywords are not followed: a oneOf or anyOf branch
// does not have to apply to the object.
func Lookup(schema *openapi3.Schema, name string) (property PropertyFacts) {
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
		if slices.Contains(current.Required, name) {
			property.Required = true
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
func RequiredInBase(referrers schemawalk.Referrers, property schemawalk.Property) bool {
	return slices.ContainsFunc(objectsOf(referrers, property), func(object *diff.SchemaDiff) bool {
		return Lookup(object.Base, property.Name).Required
	})
}

// RequiredInRevision is RequiredInBase for the revision.
func RequiredInRevision(referrers schemawalk.Referrers, property schemawalk.Property) bool {
	return slices.ContainsFunc(objectsOf(referrers, property), func(object *diff.SchemaDiff) bool {
		return Lookup(object.Revision, property.Name).Required
	})
}

// objectsOf returns the objects the property belongs to: the one the walk
// reached it in, and the ones the other references to its schema put it in.
func objectsOf(referrers schemawalk.Referrers, property schemawalk.Property) []*diff.SchemaDiff {
	objects := []*diff.SchemaDiff{property.Object}
	for _, object := range referrers.Objects(property.Parent) {
		if !slices.Contains(objects, object) {
			objects = append(objects, object)
		}
	}
	return objects
}

// ConditionallyRequiredInBase reports a possible requirement for a property
// that is not always required. It does not try to prove branch reachability.
func ConditionallyRequiredInBase(referrers schemawalk.Referrers, property schemawalk.Property) bool {
	return slices.ContainsFunc(objectsOf(referrers, property), func(object *diff.SchemaDiff) bool {
		return conditionallyRequired(object.Base, property.Name)
	})
}

func conditionallyRequired(schema *openapi3.Schema, name string) bool {
	seen := map[*openapi3.Schema]bool{}
	pending := []*openapi3.Schema{schema}
	push := func(ref *openapi3.SchemaRef) {
		if ref != nil && ref.Value != nil {
			pending = append(pending, ref.Value)
		}
	}
	for len(pending) > 0 {
		last := len(pending) - 1
		s := pending[last]
		pending = pending[:last]
		if s == nil || seen[s] {
			continue
		}
		seen[s] = true
		if slices.Contains(s.Required, name) {
			return true
		}
		for trigger, names := range s.DependentRequired {
			if trigger != name && slices.Contains(names, name) {
				return true
			}
		}
		for trigger, ref := range s.DependentSchemas {
			if trigger != name {
				push(ref)
			}
		}
		if s.If != nil {
			push(s.Then)
			push(s.Else)
		}
		for _, branches := range []openapi3.SchemaRefs{s.AllOf, s.OneOf, s.AnyOf} {
			for _, ref := range branches {
				push(ref)
			}
		}
	}
	return false
}
