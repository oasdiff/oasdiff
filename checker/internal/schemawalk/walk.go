package schemawalk

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/diff"
)

// walker recurses over a schema diff's sub-schemas once, so that a walk
// using it supplies only the part that differs: what it emits, and where.
type walker struct {
	// enter is called for the node itself, before its name is appended to the
	// path, so a caller receives the two separately.
	enter func(property Property, schemaDiff *diff.SchemaDiff)
	// properties is called for a node's own properties, after its name is
	// appended, so the path already names the node they belong to.
	properties func(propertyPath string, schemaDiff *diff.SchemaDiff, underAllOf bool, negated bool)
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

// Property is a property the walk found: where it is, and what is above it.
type Property struct {
	// Path is the path of the schema the property is in, and Name the
	// property's own name. Name is empty for a sub-schema that is not a
	// property, such as items, whose Path already names it.
	Path string
	Name string
	// Parent is the schema the property is in.
	Parent *diff.SchemaDiff
	// UnderAllOf is set under an allOf branch.
	UnderAllOf bool
	// Negated is set under an odd number of `not` keywords.
	Negated bool
}

// FullName returns the path of the property from the schema the walk started
// from.
func (p Property) FullName() string {
	return PropertyFullName(p.Path, p.Name)
}

// run visits the sub-schemas of schemaDiff, starting from the schema itself.
func (w walker) run(schemaDiff *diff.SchemaDiff) {
	w.walk("", "", schemaDiff, nil, false, false)
}

func (w walker) walk(propertyPath string, propertyName string, schemaDiff *diff.SchemaDiff, parentDiff *diff.SchemaDiff, underAllOf bool, negated bool) {
	if w.seen == nil {
		w.seen = make(map[walkVisit]struct{})
	}
	nodePath := propertyPath
	if propertyName != "" {
		nodePath = PropertyFullName(propertyPath, propertyName)
	}

	visit := walkVisit{schemaDiff: schemaDiff, underAllOf: underAllOf, negated: negated}
	if w.arrive != nil {
		w.arrive(nodePath, visit)
	}
	if _, ok := w.seen[visit]; ok {
		return
	}
	w.seen[visit] = struct{}{}

	if w.enter != nil && (propertyName != "" || propertyPath != "") {
		w.enter(Property{Path: propertyPath, Name: propertyName, Parent: parentDiff, UnderAllOf: underAllOf, Negated: negated}, schemaDiff)
	}

	propertyPath = nodePath

	if schemaDiff.AllOfDiff != nil {
		for _, v := range schemaDiff.AllOfDiff.Modified {
			w.walk(PropertyFullName(propertyPath, fmt.Sprintf("allOf[%s]", v)), "", v.Diff, schemaDiff, true, negated)
		}
	}

	if schemaDiff.AnyOfDiff != nil {
		for _, v := range schemaDiff.AnyOfDiff.Modified {
			w.walk(PropertyFullName(propertyPath, fmt.Sprintf("anyOf[%s]", v)), "", v.Diff, schemaDiff, underAllOf, negated)
		}
	}

	if schemaDiff.OneOfDiff != nil {
		for _, v := range schemaDiff.OneOfDiff.Modified {
			w.walk(PropertyFullName(propertyPath, fmt.Sprintf("oneOf[%s]", v)), "", v.Diff, schemaDiff, underAllOf, negated)
		}
	}

	if schemaDiff.ItemsDiff != nil {
		w.walk(PropertyFullName(propertyPath, "items"), "", schemaDiff.ItemsDiff, schemaDiff, underAllOf, negated)
	}

	if schemaDiff.PropertiesDiff != nil {
		if w.properties != nil {
			w.properties(propertyPath, schemaDiff, underAllOf, negated)
		}
		for _, name := range slices.Sorted(maps.Keys(schemaDiff.PropertiesDiff.Modified)) {
			v := schemaDiff.PropertiesDiff.Modified[name]
			w.walk(propertyPath, name, v, schemaDiff, underAllOf, negated)
		}
	}

	if schemaDiff.AdditionalPropertiesDiff != nil {
		w.walk(PropertyFullName(propertyPath, "additionalProperties"), "", schemaDiff.AdditionalPropertiesDiff, schemaDiff, underAllOf, negated)
	}

	// OpenAPI 3.1 / JSON Schema 2020-12 sub-schema fields
	if schemaDiff.PrefixItemsDiff != nil {
		for _, v := range schemaDiff.PrefixItemsDiff.Modified {
			w.walk(fmt.Sprintf("%s/prefixItems[%s]", propertyPath, v), "", v.Diff, schemaDiff, underAllOf, negated)
		}
	}

	if schemaDiff.ContainsDiff != nil {
		w.walk(fmt.Sprintf("%s/contains", propertyPath), "", schemaDiff.ContainsDiff, schemaDiff, underAllOf, negated)
	}

	if schemaDiff.PropertyNamesDiff != nil {
		w.walk(fmt.Sprintf("%s/propertyNames", propertyPath), "", schemaDiff.PropertyNamesDiff, schemaDiff, underAllOf, negated)
	}

	if schemaDiff.UnevaluatedItemsDiff != nil {
		w.walk(fmt.Sprintf("%s/unevaluatedItems", propertyPath), "", schemaDiff.UnevaluatedItemsDiff, schemaDiff, underAllOf, negated)
	}

	if schemaDiff.UnevaluatedPropertiesDiff != nil {
		w.walk(fmt.Sprintf("%s/unevaluatedProperties", propertyPath), "", schemaDiff.UnevaluatedPropertiesDiff, schemaDiff, underAllOf, negated)
	}

	if schemaDiff.IfDiff != nil {
		w.walk(fmt.Sprintf("%s/if", propertyPath), "", schemaDiff.IfDiff, schemaDiff, underAllOf, negated)
	}

	if schemaDiff.ThenDiff != nil {
		w.walk(fmt.Sprintf("%s/then", propertyPath), "", schemaDiff.ThenDiff, schemaDiff, underAllOf, negated)
	}

	if schemaDiff.ElseDiff != nil {
		w.walk(fmt.Sprintf("%s/else", propertyPath), "", schemaDiff.ElseDiff, schemaDiff, underAllOf, negated)
	}

	if schemaDiff.NotDiff != nil {
		w.walk(fmt.Sprintf("%s/not", propertyPath), "", schemaDiff.NotDiff, schemaDiff, underAllOf, !negated)
	}

	if schemaDiff.ContentSchemaDiff != nil {
		w.walk(fmt.Sprintf("%s/contentSchema", propertyPath), "", schemaDiff.ContentSchemaDiff, schemaDiff, underAllOf, negated)
	}

	if schemaDiff.PatternPropertiesDiff != nil {
		for _, i := range slices.Sorted(maps.Keys(schemaDiff.PatternPropertiesDiff.Modified)) {
			v := schemaDiff.PatternPropertiesDiff.Modified[i]
			w.walk(fmt.Sprintf("%s/patternProperties[%s]", propertyPath, i), "", v, schemaDiff, underAllOf, negated)
		}
	}

	if schemaDiff.DependentSchemasDiff != nil {
		for _, i := range slices.Sorted(maps.Keys(schemaDiff.DependentSchemasDiff.Modified)) {
			v := schemaDiff.DependentSchemasDiff.Modified[i]
			w.walk(fmt.Sprintf("%s/dependentSchemas[%s]", propertyPath, i), "", v, schemaDiff, underAllOf, negated)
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

	walker{properties: func(propertyPath string, sd *diff.SchemaDiff, underAllOf bool, negated bool) {
		for _, name := range sd.PropertiesDiff.Added {
			processor(Property{Path: propertyPath, Name: name, Parent: sd, UnderAllOf: underAllOf, Negated: negated}, sd.Revision.Properties[name].Value)
		}
	}}.run(schemaDiff)
}

// DeletedProperties invokes processor for every property removed under
// schemaDiff.
func DeletedProperties(schemaDiff *diff.SchemaDiff, processor func(property Property, deleted *openapi3.Schema)) {
	if schemaDiff == nil {
		return
	}

	walker{properties: func(propertyPath string, sd *diff.SchemaDiff, underAllOf bool, negated bool) {
		for _, name := range sd.PropertiesDiff.Deleted {
			processor(Property{Path: propertyPath, Name: name, Parent: sd, UnderAllOf: underAllOf, Negated: negated}, sd.Base.Properties[name].Value)
		}
	}}.run(schemaDiff)
}

// PropertyFullName appends property names to a path, separated by "/". It is
// how the walk names a sub-schema, so a check that names one in a message
// uses it too.
func PropertyFullName(propertyPath string, propertyNames ...string) string {
	parts := make([]string, 0, len(propertyNames)+1)
	if propertyPath != "" {
		parts = append(parts, propertyPath)
	}
	for _, propertyName := range propertyNames {
		// A subschema is walked with a path and no name of its own.
		if propertyName != "" {
			parts = append(parts, propertyName)
		}
	}
	return strings.Join(parts, "/")
}
