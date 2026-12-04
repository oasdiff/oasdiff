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
	// enter is called for every sub-schema the walk reaches, and not for the
	// schema it started from.
	enter func(property Property, schemaDiff *diff.SchemaDiff)
	// added and deleted are called for every property a schema added or
	// removed.
	added   func(property Property, added *openapi3.Schema)
	deleted func(property Property, deleted *openapi3.Schema)
	// A schema that several references reach is walked once, through the
	// first: walking it once per reference would multiply at every level of a
	// nested spec. NewReferences records the others.
	seen map[walkVisit]struct{}
	// arrive is called every time the walk reaches a schema, with the path it
	// took, including when the schema was already visited and the walk does
	// not go into it again.
	arrive func(path string, visit walkVisit)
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
		w.arrive(path, visit)
	}
	if _, ok := w.seen[visit]; ok {
		return
	}
	w.seen[visit] = struct{}{}

	if w.enter != nil && path != "" {
		w.enter(property, schemaDiff)
	}

	// subSchema is a sub-schema of schemaDiff that is not one of its
	// properties.
	subSchema := func(path string) Property {
		return property.subSchema(schemaDiff, path)
	}

	if schemaDiff.AllOfDiff != nil {
		for _, v := range schemaDiff.AllOfDiff.Modified {
			w.walk(property.allOfBranch(schemaDiff, propertyFullName(path, fmt.Sprintf("allOf[%s]", v))), v.Diff)
		}
	}

	if schemaDiff.AnyOfDiff != nil {
		for _, v := range schemaDiff.AnyOfDiff.Modified {
			w.walk(subSchema(propertyFullName(path, fmt.Sprintf("anyOf[%s]", v))), v.Diff)
		}
	}

	if schemaDiff.OneOfDiff != nil {
		for _, v := range schemaDiff.OneOfDiff.Modified {
			w.walk(subSchema(propertyFullName(path, fmt.Sprintf("oneOf[%s]", v))), v.Diff)
		}
	}

	if schemaDiff.ItemsDiff != nil {
		w.walk(subSchema(propertyFullName(path, "items")), schemaDiff.ItemsDiff)
	}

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

	if schemaDiff.AdditionalPropertiesDiff != nil {
		w.walk(subSchema(propertyFullName(path, "additionalProperties")), schemaDiff.AdditionalPropertiesDiff)
	}

	// OpenAPI 3.1 / JSON Schema 2020-12 sub-schema fields
	if schemaDiff.PrefixItemsDiff != nil {
		for _, v := range schemaDiff.PrefixItemsDiff.Modified {
			w.walk(subSchema(fmt.Sprintf("%s/prefixItems[%s]", path, v)), v.Diff)
		}
	}

	if schemaDiff.ContainsDiff != nil {
		w.walk(subSchema(path+"/contains"), schemaDiff.ContainsDiff)
	}

	if schemaDiff.PropertyNamesDiff != nil {
		w.walk(subSchema(path+"/propertyNames"), schemaDiff.PropertyNamesDiff)
	}

	if schemaDiff.UnevaluatedItemsDiff != nil {
		w.walk(subSchema(path+"/unevaluatedItems"), schemaDiff.UnevaluatedItemsDiff)
	}

	if schemaDiff.UnevaluatedPropertiesDiff != nil {
		w.walk(subSchema(path+"/unevaluatedProperties"), schemaDiff.UnevaluatedPropertiesDiff)
	}

	if schemaDiff.IfDiff != nil {
		w.walk(subSchema(path+"/if"), schemaDiff.IfDiff)
	}

	if schemaDiff.ThenDiff != nil {
		w.walk(subSchema(path+"/then"), schemaDiff.ThenDiff)
	}

	if schemaDiff.ElseDiff != nil {
		w.walk(subSchema(path+"/else"), schemaDiff.ElseDiff)
	}

	if schemaDiff.NotDiff != nil {
		w.walk(property.negation(schemaDiff, path+"/not"), schemaDiff.NotDiff)
	}

	if schemaDiff.ContentSchemaDiff != nil {
		w.walk(subSchema(path+"/contentSchema"), schemaDiff.ContentSchemaDiff)
	}

	if schemaDiff.PatternPropertiesDiff != nil {
		for _, i := range slices.Sorted(maps.Keys(schemaDiff.PatternPropertiesDiff.Modified)) {
			w.walk(subSchema(fmt.Sprintf("%s/patternProperties[%s]", path, i)), schemaDiff.PatternPropertiesDiff.Modified[i])
		}
	}

	if schemaDiff.DependentSchemasDiff != nil {
		for _, i := range slices.Sorted(maps.Keys(schemaDiff.DependentSchemasDiff.Modified)) {
			w.walk(subSchema(fmt.Sprintf("%s/dependentSchemas[%s]", path, i)), schemaDiff.DependentSchemasDiff.Modified[i])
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
