package object

import (
	"slices"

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
