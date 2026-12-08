package checker

import (
	"github.com/oasdiff/oasdiff/diff"
)

// newChangeFunc builds a change from what a check supplies: its id, the
// arguments of its message, and its comment. The info types' newChange
// methods are of this type, each recording the place it stands for.
type newChangeFunc func(id string, args []any, comment string) ApiChange

// withSources returns a newChangeFunc whose changes also carry the sources.
func (f newChangeFunc) withSources(baseSource, revisionSource *Source) newChangeFunc {
	return func(id string, args []any, comment string) ApiChange {
		return f(id, args, comment).withSources(baseSource, revisionSource)
	}
}

// withSchema returns a newChangeFunc whose changes are recorded at the schema.
func (f newChangeFunc) withSchema(root *diff.SchemaDiff, schemaDiff *diff.SchemaDiff, propertyPath string) newChangeFunc {
	return func(id string, args []any, comment string) ApiChange {
		return f(id, args, comment).withSchema(root, schemaDiff, propertyPath)
	}
}
