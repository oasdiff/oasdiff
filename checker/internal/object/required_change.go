package object

import (
	"slices"

	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/internal/objectschema"
)

// RequiredChangeAt returns the property of object named by a change to
// schemaDiff's required list, and whether the change is one to report here.
// schemaDiff is object or one of its allOf branches.
func RequiredChangeAt(object *diff.SchemaDiff, schemaDiff *diff.SchemaDiff, name string, added bool) (objectschema.PropertyFacts, objectschema.PropertyFacts, bool) {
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

func effectiveRequiredChange(object *diff.SchemaDiff, schemaDiff *diff.SchemaDiff, name string, added bool) (base, revision objectschema.PropertyFacts, relevant bool) {
	base = objectschema.Lookup(object.Base, name)
	revision = objectschema.Lookup(object.Revision, name)
	// A property that is not declared in the revision was removed, and a
	// property that became required without being declared in the base was
	// added. Both have their own checks. A property that became optional needs
	// no declaration in the base: a required list can name a property the
	// schema does not declare, and the object must still have it.
	if !revision.Declared || (added && !base.Declared) {
		return base, revision, false
	}
	// The change has no effect on a property that another required list of
	// the object names: one that named it in the base, when this list added
	// it, or one that names it in the revision, when this list dropped it.
	if added {
		return base, revision, !base.Required
	}
	return base, revision, !revision.Required
}
