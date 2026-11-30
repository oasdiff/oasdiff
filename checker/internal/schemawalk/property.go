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
