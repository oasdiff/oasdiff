package object

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/internal/objectschema"
)

// RequiredInBase reports whether the base requires property in an object it
// belongs to. The required list that names it can be in any allOf branch of
// the object, not only in the schema that declares the property. Where
// several references name the schema that declares the property, each can put
// it in another object, and the property counts as required if any of them
// requires it: a change to it then reaches a place that requires it.
func RequiredInBase(referrers schemawalk.Referrers, property schemawalk.Property) bool {
	return slices.ContainsFunc(objectsOf(referrers, property), func(object *diff.SchemaDiff) bool {
		return objectschema.Lookup(object.Base, property.Name).Required
	})
}

// RequiredInRevision is RequiredInBase for the revision.
func RequiredInRevision(referrers schemawalk.Referrers, property schemawalk.Property) bool {
	return slices.ContainsFunc(objectsOf(referrers, property), func(object *diff.SchemaDiff) bool {
		return objectschema.Lookup(object.Revision, property.Name).Required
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
func ConditionallyRequiredInBase(referrers schemawalk.Referrers, property schemawalk.Property, response bool) bool {
	if response {
		if ref := property.Parent.Base.Properties[property.Name]; ref != nil && writeOnly(ref.Value) {
			return false
		}
	}
	// A property declared inside a variant can depend on a sibling
	// declared by the enclosing object. Stop at the next object boundary.
	seen := map[*diff.SchemaDiff]bool{}
	var check func(*diff.SchemaDiff) bool
	check = func(obj *diff.SchemaDiff) bool {
		if obj == nil || seen[obj] {
			return false
		}
		if response && (writeOnly(obj.Base) || objectschema.Lookup(obj.Base, property.Name).WriteOnly) {
			return false
		}
		seen[obj] = true
		// A different reference may expose the property without this condition.
		if conditionallyRequired(obj.Base, property.Name) && (!response || visibleInBaseResponse(referrers, obj, property.Name)) {
			return true
		}
		for _, ref := range referrers[obj] {
			if (ref.Variant || ref.AllOfRoot != nil) && check(ref.Parent) {
				return true
			}
		}
		return false
	}
	return check(property.Parent)
}

func conditionallyRequired(schema *openapi3.Schema, name string) bool {
	seen := map[*openapi3.Schema]bool{}
	// Only a conditional branch can introduce a conditional required list.
	// The root and its allOf branches can still declare dependencies.
	pending := objectschema.Branches(schema)
	for _, s := range pending {
		seen[s] = true
	}
	push := func(ref *openapi3.SchemaRef) bool {
		if ref == nil || seen[ref.Value] {
			return false
		}
		for _, branch := range objectschema.Branches(ref.Value) {
			if seen[branch] {
				continue
			}
			seen[branch] = true
			if slices.Contains(branch.Required, name) {
				return true
			}
			pending = append(pending, branch)
		}
		return false
	}
	for len(pending) > 0 {
		last := len(pending) - 1
		s := pending[last]
		pending = pending[:last]
		for trigger, names := range s.DependentRequired {
			if trigger != name && slices.Contains(names, name) {
				return true
			}
		}
		for trigger, ref := range s.DependentSchemas {
			if trigger != name && push(ref) {
				return true
			}
		}
		if s.If != nil && (push(s.Then) || push(s.Else)) {
			return true
		}
		if slices.ContainsFunc(s.OneOf, push) || slices.ContainsFunc(s.AnyOf, push) {
			return true
		}
	}
	return false
}
