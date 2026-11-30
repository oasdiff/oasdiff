package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// propertyLocation is where the schema walk found a property: the part that a
// property of a body and a property of a parameter have in common, whether
// the property was modified, added or removed.
type propertyLocation struct {
	propertyPath string
	propertyName string
	underAllOf   bool
	// negated is set under an odd number of `not` keywords, where a change
	// has the opposite effect on the values the schema accepts.
	negated bool
	parent  *diff.SchemaDiff
}

func newPropertyLocation(property schemawalk.Property) propertyLocation {
	return propertyLocation{
		propertyPath: property.Path,
		propertyName: property.Name,
		underAllOf:   property.UnderAllOf,
		negated:      property.Negated,
		parent:       property.Parent,
	}
}

// fullName returns the path of the property from the schema the walk started
// from.
func (l propertyLocation) fullName() string {
	return schemawalk.PropertyFullName(l.propertyPath, l.propertyName)
}

// childName returns the path of a property or sub-schema of the property.
func (l propertyLocation) childName(name string) string {
	return schemawalk.PropertyFullName(l.fullName(), name)
}
