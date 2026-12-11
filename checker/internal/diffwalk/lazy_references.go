package diffwalk

import (
	"sync"

	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// lazyReferences builds the references of a payload or parameter schema the
// first time a check asks, and once, however many properties under the schema
// ask: building them walks the whole schema.
type lazyReferences struct {
	once  sync.Once
	value schemawalk.References
}

func (l *lazyReferences) of(root *diff.SchemaDiff) schemawalk.References {
	// an info type that no walk built has nothing to share them through
	if l == nil {
		return schemawalk.NewReferences(root)
	}
	l.once.Do(func() { l.value = schemawalk.NewReferences(root) })
	return l.value
}
