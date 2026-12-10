package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/object"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// requiredChange is a property of an object schema that the schema's required
// list started or stopped naming.
type requiredChange struct {
	added          bool                   // true if the property became required; false if it became optional
	path           string                 // the property path, from the schema the walk started from
	base, revision object.Property        // the property in the base and revision schemas, respectively
	schemaDiff     *diff.SchemaDiff       // the schema whose required list changed
	newChange      diffwalk.NewChangeFunc // returns a change at schemaDiff
}

// reportRequiredChanges invokes processor for every requiredChange in
// schemaDiff, which the walk found at property. newChange returns a change at
// schemaDiff.
func reportRequiredChanges(
	operationsSources diff.OperationsSourcesMap,
	operations location.Operations,
	schemaDiff *diff.SchemaDiff,
	property schemawalk.Property,
	newChange diffwalk.NewChangeFunc,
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
				newChange:  newChange.WithSources(baseSource, revisionSource),
			})
		}
	}
	report(schemaDiff.RequiredDiff.Added, true)
	report(schemaDiff.RequiredDiff.Deleted, false)
}

// walkRequiredChanges invokes processor for every property of info.SchemaDiff
// or of a schema under it that became required or optional.
func walkRequiredChanges(info diffwalk.MediaTypeInfo, operationsSources diff.OperationsSourcesMap, processor func(change requiredChange)) {
	// the body schema itself: its properties are named without a path
	reportRequiredChanges(operationsSources, info.MethodDiff, info.SchemaDiff, schemawalk.Property{}, info.NewChange, processor)
	info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
		reportRequiredChanges(operationsSources, info.MethodDiff, p.PropertyDiff, p.Property, p.NewChange, processor)
	})
}

// walkPropertiesBecameRequired invokes processor for every property of the
// parameter's schema or of a schema under it that became required. A
// read-only property is skipped: a parameter is sent in a request, and a
// read-only property is not.
func walkPropertiesBecameRequired(p diffwalk.ParamInfo, operationsSources diff.OperationsSourcesMap, processor func(change requiredChange)) {
	becameRequired := func(change requiredChange) {
		if !change.added || change.revision.ReadOnly {
			return
		}
		processor(change)
	}

	root := p.ParamDiff.SchemaDiff
	// the parameter's schema itself: its properties are named without a path
	reportRequiredChanges(operationsSources, p.OpInfo.Operations, root, schemawalk.Property{}, p.NewChange, becameRequired)
	p.WalkProperties(func(prop diffwalk.ParamPropertyInfo) {
		reportRequiredChanges(operationsSources, p.OpInfo.Operations, prop.PropertyDiff, prop.Property, prop.NewChange, func(change requiredChange) {
			// The walk is at the schema that lists the property as required,
			// and the change is about the property, so it is recorded there.
			change.newChange = change.newChange.WithSchema(root, change.schemaDiff, change.path)
			becameRequired(change)
		})
	})
}
