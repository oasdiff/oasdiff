package checker

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"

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
	newChange func(id string, args []any, comment string) ApiChange
}

// walkRequiredChanges invokes processor for every requiredChange in root and
// in the schemas that walkProperties visits under it.
func walkRequiredChanges(
	operationsSources diff.OperationsSourcesMap,
	operations location.Operations,
	root *diff.SchemaDiff,
	rootNewChange func(id string, args []any, comment string) ApiChange,
	walkProperties func(func(schemaDiff *diff.SchemaDiff, property schemawalk.Property, newChange func(id string, args []any, comment string) ApiChange)),
	processor func(change requiredChange),
) {
	visit := func(schemaDiff *diff.SchemaDiff, property schemawalk.Property, newChange func(id string, args []any, comment string) ApiChange) {
		if schemaDiff == nil || schemaDiff.RequiredDiff == nil {
			return
		}
		report := func(names []string, added bool) {
			for _, name := range names {
				base, revision, relevant := requiredChangeAt(schemaDiff, name, added)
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
					newChange: func(id string, args []any, comment string) ApiChange {
						return newChange(id, args, comment).WithSources(baseSource, revisionSource)
					},
				})
			}
		}
		report(schemaDiff.RequiredDiff.Added, true)
		report(schemaDiff.RequiredDiff.Deleted, false)
	}

	// the root schema itself: its properties are named without a path
	visit(root, schemawalk.Property{}, rootNewChange)
	walkProperties(visit)
}

// requiredChangeAt returns the property named by a change to schemaDiff's
// required list, and whether the change is one to report here.
func requiredChangeAt(schemaDiff *diff.SchemaDiff, name string, added bool) (objectProperty, objectProperty, bool) {
	base, revision, relevant := effectiveRequiredChange(schemaDiff, name, added)
	if !relevant || schemaDiff.AllOfDiff == nil {
		return base, revision, relevant
	}
	// Prefer the branch's more specific location when it will report the
	// same edit. A sibling branch may own the declaration instead, in which
	// case only the outer schema has enough information to report it.
	return base, revision, !branchReportsRequiredChange(schemaDiff, name, added, map[*diff.SchemaDiff]bool{})
}

func branchReportsRequiredChange(schemaDiff *diff.SchemaDiff, name string, added bool, seen map[*diff.SchemaDiff]bool) bool {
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
				if _, _, relevant := effectiveRequiredChange(d, name, added); relevant {
					return true
				}
			}
		}
		if branchReportsRequiredChange(d, name, added, seen) {
			return true
		}
	}
	return false
}

func effectiveRequiredChange(schemaDiff *diff.SchemaDiff, name string, added bool) (base, revision objectProperty, relevant bool) {
	base = lookupObjectProperty(schemaDiff.Base, name)
	revision = lookupObjectProperty(schemaDiff.Revision, name)
	// A property that is not declared in the revision was removed, and a
	// property that became required without being declared in the base was
	// added. Both have their own checks. A property that became optional needs
	// no declaration in the base: a required list can name a property the
	// schema does not declare, and the object must still have it.
	if !revision.declared || (added && !base.declared) {
		return base, revision, false
	}
	// A change to an outer required list can repeat a requirement from an
	// allOf branch.
	if added {
		return base, revision, !base.requiredByAllOf
	}
	return base, revision, !revision.requiredByAllOf
}

// objectProperty is what an object schema says about one of its properties,
// gathered from the schema and its allOf branches.
type objectProperty struct {
	declared, requiredByAllOf, readOnly, writeOnly, hasDefault bool
}

// Every allOf branch applies to the same object. A property's declaration,
// annotations and required list can therefore live in different branches.
func lookupObjectProperty(schema *openapi3.Schema, name string) (property objectProperty) {
	seen := map[*openapi3.Schema]bool{}
	pending := []*openapi3.Schema{schema}
	for len(pending) > 0 {
		last := len(pending) - 1
		current := pending[last]
		pending = pending[:last]
		if current == nil || seen[current] {
			continue
		}
		seen[current] = true
		if current != schema && slices.Contains(current.Required, name) {
			property.requiredByAllOf = true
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
