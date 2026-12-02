package checker

import (
	"slices"

	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// requiredChange is a property of an object schema that the schema's required
// list started or stopped naming.
type requiredChange struct {
	// added is set when the property became required, and unset when it
	// became optional.
	added bool
	// path is the path of the property from the schema the walk started from.
	path string
	// base and property are the property before and after.
	base, property objectProperty
	// schemaDiff is the schema whose required list changed.
	schemaDiff *diff.SchemaDiff
	// newChange returns a change at that schema, with its sources.
	newChange newChangeFunc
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
	object := property.AllOfRoot
	if object == nil {
		object = schemaDiff
	}
	report := func(names []string, added bool) {
		for _, name := range names {
			base, revision, relevant := requiredChangeAt(object, schemaDiff, name, added)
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
				property:   revision,
				schemaDiff: schemaDiff,
				newChange:  newChange.withSources(baseSource, revisionSource),
			})
		}
	}
	report(schemaDiff.RequiredDiff.Added, true)
	report(schemaDiff.RequiredDiff.Deleted, false)
}

// requiredChangeAt returns the property of object named by a change to
// schemaDiff's required list, and whether the change is one to report here.
// schemaDiff is object or one of its allOf branches.
func requiredChangeAt(object *diff.SchemaDiff, schemaDiff *diff.SchemaDiff, name string, added bool) (objectProperty, objectProperty, bool) {
	base, revision, relevant := effectiveRequiredChange(object, schemaDiff, name, added)
	if !relevant || schemaDiff.AllOfDiff == nil {
		return base, revision, relevant
	}
	// A branch that makes the same edit reports it, at its more specific
	// location.
	return base, revision, !branchReportsRequiredChange(object, schemaDiff, name, added, map[*diff.SchemaDiff]bool{})
}

func branchReportsRequiredChange(object *diff.SchemaDiff, schemaDiff *diff.SchemaDiff, name string, added bool, seen map[*diff.SchemaDiff]bool) bool {
	if schemaDiff.AllOfDiff == nil || seen[schemaDiff] {
		return false
	}
	seen[schemaDiff] = true
	for _, branch := range schemaDiff.AllOfDiff.Modified {
		d := branch.Diff
		if d.RequiredDiff != nil {
			names := d.RequiredDiff.Added
			if !added {
				names = d.RequiredDiff.Deleted
			}
			if slices.Contains(names, name) {
				if _, _, relevant := effectiveRequiredChange(object, d, name, added); relevant {
					return true
				}
			}
		}
		if branchReportsRequiredChange(object, d, name, added, seen) {
			return true
		}
	}
	return false
}

func effectiveRequiredChange(object *diff.SchemaDiff, schemaDiff *diff.SchemaDiff, name string, added bool) (base, revision objectProperty, relevant bool) {
	base = lookupObjectProperty(object.Base, schemaDiff.Base, name)
	revision = lookupObjectProperty(object.Revision, schemaDiff.Revision, name)
	// A property that is not declared in the revision was removed, and a
	// property that became required without being declared in the base was
	// added. Both have their own checks. A property that became optional needs
	// no declaration in the base: a required list can name a property the
	// schema does not declare, and the object must still have it.
	if !revision.declared || (added && !base.declared) {
		return base, revision, false
	}
	// The change has no effect on a property that another required list of
	// the object names.
	if added {
		return base, revision, !base.requiredElsewhere
	}
	return base, revision, !revision.requiredElsewhere
}
