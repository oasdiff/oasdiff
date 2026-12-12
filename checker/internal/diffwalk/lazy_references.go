package diffwalk

import (
	"sync"

	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// lazyReferences returns a function that builds the references of a payload
// or parameter schema the first time a check asks, and once, however many
// properties under the schema ask: building them walks the whole schema.
func lazyReferences(root *diff.SchemaDiff) func() schemawalk.References {
	return sync.OnceValue(func() schemawalk.References {
		return schemawalk.NewReferences(root)
	})
}
