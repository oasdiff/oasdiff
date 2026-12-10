package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// NewChangeFunc builds a change from what a check supplies: its id, the
// arguments of its message, and its comment. The info types' NewChange
// methods are of this type, each recording the place it stands for.
type NewChangeFunc func(id string, args []any, comment string) model.ApiChange

// WithSources returns a NewChangeFunc whose changes also carry the sources.
func (f NewChangeFunc) WithSources(baseSource, revisionSource *model.Source) NewChangeFunc {
	return func(id string, args []any, comment string) model.ApiChange {
		return f(id, args, comment).WithSources(baseSource, revisionSource)
	}
}

// WithSchema returns a NewChangeFunc whose changes are recorded at the schema.
func (f NewChangeFunc) WithSchema(root *diff.SchemaDiff, schemaDiff *diff.SchemaDiff, propertyPath string) NewChangeFunc {
	return func(id string, args []any, comment string) model.ApiChange {
		return f(id, args, comment).WithSchema(root, schemaDiff, propertyPath)
	}
}
