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
	parent       *diff.SchemaDiff
}

// fullName returns the path of the property from the schema the walk started
// from.
func (l propertyLocation) fullName() string {
	return schemawalk.PropertyFullName(l.propertyPath, l.propertyName)
}
