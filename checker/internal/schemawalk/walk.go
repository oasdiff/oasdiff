package schemawalk

import (
	"fmt"
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/diff"
)

// walker recurses over a schema diff's sub-schemas once, so that a walk
// using it supplies only the part that differs: what it emits, and where.
type walker struct {
	// arrive is called every time the walk reaches a schema: once per
	// reference for a schema that several references reach, and once for the
	// schema the walk started from.
	arrive func(property Property, visit walkVisit)
	// enter is called the first time the walk reaches a sub-schema: once for
	// a schema that several references reach, through the first of them. It
	// is not called for the schema the walk started from.
	enter func(property Property, schemaDiff *diff.SchemaDiff)
	// added and deleted are called for every property a schema added or
	// removed.
	added   func(property Property, added *openapi3.Schema)
	deleted func(property Property, deleted *openapi3.Schema)
	// seen holds the schemas the walk went into. The walk goes into a schema
	// once: going into it once per reference would multiply at every level
	// of a nested spec.
	seen map[walkVisit]struct{}
}

type walkVisit struct {
	schemaDiff *diff.SchemaDiff
	underAllOf bool
	// negated is set under an odd number of `not` keywords, where a change
	// has the opposite effect on the values the schema accepts. A schema
	// reached both ways is walked once for each.
	negated bool
}

// run visits the sub-schemas of schemaDiff, starting from the schema itself.
func (w walker) run(schemaDiff *diff.SchemaDiff) {
	w.walk(Property{}, schemaDiff)
}

// walk visits schemaDiff, which the walk reached as property, and then its
// sub-schemas.
func (w walker) walk(property Property, schemaDiff *diff.SchemaDiff) {
	if w.seen == nil {
		w.seen = make(map[walkVisit]struct{})
	}
	path := property.FullName()

	visit := walkVisit{schemaDiff: schemaDiff, underAllOf: property.UnderAllOf, negated: property.Negated}
	if w.arrive != nil {
		w.arrive(property, visit)
	}
	if _, ok := w.seen[visit]; ok {
		return
	}
	w.seen[visit] = struct{}{}

	if w.enter != nil && path != "" {
		w.enter(property, schemaDiff)
	}

	// walkSubSchema walks a sub-schema of schemaDiff that is not one of its
	// properties, if it changed.
	walkSubSchema := func(path string, subSchemaDiff *diff.SchemaDiff) {
		if subSchemaDiff != nil {
			w.walk(property.subSchema(schemaDiff, path), subSchemaDiff)
		}
	}
	// walkInPlaceSubSchema walks an in-place applicator sub-schema of
	// schemaDiff, if it changed.
	walkInPlaceSubSchema := func(path string, subSchemaDiff *diff.SchemaDiff) {
		if subSchemaDiff != nil {
			w.walk(property.inPlaceSubSchema(schemaDiff, path), subSchemaDiff)
		}
	}

	if schemaDiff.AllOfDiff != nil {
		for _, v := range schemaDiff.AllOfDiff.Modified {
			w.walk(property.allOfBranch(schemaDiff, propertyFullName(path, fmt.Sprintf("allOf[%s]", v))), v.Diff)
		}
	}

	if schemaDiff.AnyOfDiff != nil {
		for _, v := range schemaDiff.AnyOfDiff.Modified {
			walkInPlaceSubSchema(propertyFullName(path, fmt.Sprintf("anyOf[%s]", v)), v.Diff)
		}
	}

	if schemaDiff.OneOfDiff != nil {
		for _, v := range schemaDiff.OneOfDiff.Modified {
			walkInPlaceSubSchema(propertyFullName(path, fmt.Sprintf("oneOf[%s]", v)), v.Diff)
		}
	}

	walkSubSchema(propertyFullName(path, "items"), schemaDiff.ItemsDiff)

	if schemaDiff.PropertiesDiff != nil {
		if w.added != nil {
			for _, name := range schemaDiff.PropertiesDiff.Added {
				w.added(property.member(schemaDiff, name), schemaDiff.Revision.Properties[name].Value)
			}
		}
		if w.deleted != nil {
			for _, name := range schemaDiff.PropertiesDiff.Deleted {
				w.deleted(property.member(schemaDiff, name), schemaDiff.Base.Properties[name].Value)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(schemaDiff.PropertiesDiff.Modified)) {
			w.walk(property.member(schemaDiff, name), schemaDiff.PropertiesDiff.Modified[name])
		}
	}

	walkSubSchema(propertyFullName(path, "additionalProperties"), schemaDiff.AdditionalPropertiesDiff)

	// OpenAPI 3.1 / JSON Schema 2020-12 sub-schema fields
	if schemaDiff.PrefixItemsDiff != nil {
		for _, v := range schemaDiff.PrefixItemsDiff.Modified {
			walkSubSchema(fmt.Sprintf("%s/prefixItems[%s]", path, v), v.Diff)
		}
	}

	walkSubSchema(path+"/contains", schemaDiff.ContainsDiff)
	walkSubSchema(path+"/propertyNames", schemaDiff.PropertyNamesDiff)
	walkSubSchema(path+"/unevaluatedItems", schemaDiff.UnevaluatedItemsDiff)
	walkSubSchema(path+"/unevaluatedProperties", schemaDiff.UnevaluatedPropertiesDiff)
	walkInPlaceSubSchema(path+"/if", schemaDiff.IfDiff)
	walkInPlaceSubSchema(path+"/then", schemaDiff.ThenDiff)
	walkInPlaceSubSchema(path+"/else", schemaDiff.ElseDiff)

	if schemaDiff.NotDiff != nil {
		w.walk(property.negation(schemaDiff, path+"/not"), schemaDiff.NotDiff)
	}

	walkSubSchema(path+"/contentSchema", schemaDiff.ContentSchemaDiff)

	if schemaDiff.PatternPropertiesDiff != nil {
		for _, i := range slices.Sorted(maps.Keys(schemaDiff.PatternPropertiesDiff.Modified)) {
			walkSubSchema(fmt.Sprintf("%s/patternProperties[%s]", path, i), schemaDiff.PatternPropertiesDiff.Modified[i])
		}
	}

	if schemaDiff.DependentSchemasDiff != nil {
		for _, i := range slices.Sorted(maps.Keys(schemaDiff.DependentSchemasDiff.Modified)) {
			walkInPlaceSubSchema(fmt.Sprintf("%s/dependentSchemas[%s]", path, i), schemaDiff.DependentSchemasDiff.Modified[i])
		}
	}
}

// ModifiedProperties invokes processor for every modified sub-schema under
// schemaDiff.
func ModifiedProperties(schemaDiff *diff.SchemaDiff, processor func(property Property, propertyDiff *diff.SchemaDiff)) {
	if schemaDiff == nil {
		return
	}

	walker{enter: processor}.run(schemaDiff)
}

// AddedProperties invokes processor for every property added under schemaDiff.
func AddedProperties(schemaDiff *diff.SchemaDiff, processor func(property Property, added *openapi3.Schema)) {
	if schemaDiff == nil {
		return
	}

	walker{added: processor}.run(schemaDiff)
}

// DeletedProperties invokes processor for every property removed under
// schemaDiff.
func DeletedProperties(schemaDiff *diff.SchemaDiff, processor func(property Property, deleted *openapi3.Schema)) {
	if schemaDiff == nil {
		return
	}

	walker{deleted: processor}.run(schemaDiff)
}
