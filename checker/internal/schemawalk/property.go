package schemawalk

import (
	"strings"

	"github.com/oasdiff/oasdiff/diff"
)

// Property is a property the walk found: where it is, and what is above it.
type Property struct {
	// Path is the path of the schema the property is in, and Name the
	// property's own name. Name is empty for a sub-schema that is not a
	// property, such as items, whose Path already names it.
	Path string
	Name string
	// Parent is the diff of the schema the property is in.
	Parent *diff.SchemaDiff
	// Object is set for a property with a Name, where AllOfRoot is not: it is
	// the diff of the schema that describes the whole object the property
	// belongs to. That is Parent, unless Parent is an allOf branch, and then
	// it is the schema whose allOf lists that branch.
	Object *diff.SchemaDiff
	// AllOfRoot is set for an allOf branch: it is the diff of the schema whose
	// allOf lists the branch, directly or through the allOf of another
	// branch. All of them describe the same value.
	AllOfRoot *diff.SchemaDiff
	// UnderAllOf is set under an allOf branch.
	UnderAllOf bool
	// Negated is set under an odd number of `not` keywords.
	Negated bool
	// inPlace is set when the walk reached this schema through an in-place
	// applicator (allOf, anyOf, oneOf, if/then/else, dependentSchemas) of
	// Parent, so Parent and this schema describe the same instance.
	inPlace bool
}

// propertyFullName appends property names to a path, separated by "/". It is
// how the walk names a sub-schema, so a check that names one in a message
// uses it too.
func propertyFullName(propertyPath string, propertyNames ...string) string {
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

// FullName returns the path of the property from the schema the walk started
// from.
func (p Property) FullName() string {
	return propertyFullName(p.Path, p.Name)
}

// ChildName returns the path of a property or sub-schema of the property.
func (p Property) ChildName(name string) string {
	return propertyFullName(p.FullName(), name)
}

// subSchema returns a sub-schema at path of schemaDiff, the schema the walk
// reached as p. What is above p is above the sub-schema too.
func (p Property) subSchema(schemaDiff *diff.SchemaDiff, path string) Property {
	return Property{Path: path, Parent: schemaDiff, UnderAllOf: p.UnderAllOf, Negated: p.Negated}
}

// member returns the property called name of schemaDiff, the schema the walk
// reached as p.
func (p Property) member(schemaDiff *diff.SchemaDiff, name string) Property {
	member := p.subSchema(schemaDiff, p.FullName())
	member.Name = name
	member.Object = schemaDiff
	if p.AllOfRoot != nil {
		member.Object = p.AllOfRoot
	}
	return member
}

// inPlaceSubSchema returns an in-place applicator sub-schema at path of
// schemaDiff, the schema the walk reached as p.
func (p Property) inPlaceSubSchema(schemaDiff *diff.SchemaDiff, path string) Property {
	sub := p.subSchema(schemaDiff, path)
	sub.inPlace = true
	return sub
}

// allOfBranch returns the allOf branch at path of schemaDiff, the schema the
// walk reached as p. A branch of a branch belongs to the same schema as the
// branch does.
func (p Property) allOfBranch(schemaDiff *diff.SchemaDiff, path string) Property {
	branch := p.inPlaceSubSchema(schemaDiff, path)
	branch.UnderAllOf = true
	branch.AllOfRoot = p.AllOfRoot
	if branch.AllOfRoot == nil {
		branch.AllOfRoot = schemaDiff
	}
	return branch
}

// negation returns the `not` schema at path of schemaDiff, the schema the
// walk reached as p.
func (p Property) negation(schemaDiff *diff.SchemaDiff, path string) Property {
	negation := p.subSchema(schemaDiff, path)
	negation.Negated = !p.Negated
	return negation
}
