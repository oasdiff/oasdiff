package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/object"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// RequiredChange is a property of an object schema that the schema's required
// list started or stopped naming.
type RequiredChange struct {
	Added      bool                 // true if the property became required; false if it became optional
	Path       string               // the property path, from the schema the walk started from
	Base       object.PropertyFacts // the property in the base schema
	Revision   object.PropertyFacts // the property in the revision schema
	SchemaDiff *diff.SchemaDiff     // the schema whose required list changed
	NewChange  NewChangeFunc        // returns a change at SchemaDiff
}

// reportRequiredChanges invokes processor for every RequiredChange in
// schemaDiff, which the walk found at property. newChange returns a change at
// schemaDiff.
func reportRequiredChanges(
	operationsSources diff.OperationsSourcesMap,
	operations location.Operations,
	schemaDiff *diff.SchemaDiff,
	property schemawalk.Property,
	newChange NewChangeFunc,
	processor func(change RequiredChange),
) {
	if schemaDiff == nil || schemaDiff.RequiredDiff == nil {
		return
	}
	// An allOf branch describes the same object as the schema that lists it,
	// which can declare the property or require it as well.
	objectDiff := property.AllOfRoot
	if objectDiff == nil {
		objectDiff = schemaDiff
	}
	report := func(names []string, added bool) {
		for _, name := range names {
			base, revision, relevant := object.RequiredChangeAt(objectDiff, schemaDiff, name, added)
			if !relevant {
				continue
			}
			baseSource, revisionSource := location.SchemaAddedItemSources(operationsSources, operations, schemaDiff, "required", name)
			if !added {
				baseSource, revisionSource = location.SchemaDeletedItemSources(operationsSources, operations, schemaDiff, "required", name)
			}
			processor(RequiredChange{
				Added:      added,
				Path:       property.ChildName(name),
				Base:       base,
				Revision:   revision,
				SchemaDiff: schemaDiff,
				NewChange:  newChange.WithSources(baseSource, revisionSource),
			})
		}
	}
	report(schemaDiff.RequiredDiff.Added, true)
	report(schemaDiff.RequiredDiff.Deleted, false)
}
