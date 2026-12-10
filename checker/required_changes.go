package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/object"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// requiredChange is a property of an object schema that the schema's required
// list started or stopped naming.
type requiredChange struct {
	added          bool             // true if the property became required; false if it became optional
	path           string           // the property path, from the schema the walk started from
	base, revision object.Property  // the property in the base and revision schemas, respectively
	schemaDiff     *diff.SchemaDiff // the schema whose required list changed
	newChange      newChangeFunc    // returns a change at schemaDiff
}

// reportRequiredChanges invokes processor for every requiredChange in
// schemaDiff, which the walk found at property. newChange returns a change at
// schemaDiff.
func reportRequiredChanges(
	operationsSources diff.OperationsSourcesMap,
	operations location.Operations,
	schemaDiff *diff.SchemaDiff,
	property schemawalk.Property,
	newChange newChangeFunc,
	processor func(change requiredChange),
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
			processor(requiredChange{
				added:      added,
				path:       property.ChildName(name),
				base:       base,
				revision:   revision,
				schemaDiff: schemaDiff,
				newChange:  newChange.withSources(baseSource, revisionSource),
			})
		}
	}
	report(schemaDiff.RequiredDiff.Added, true)
	report(schemaDiff.RequiredDiff.Deleted, false)
}
