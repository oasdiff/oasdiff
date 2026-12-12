package diffwalk

import (
	"sync"

	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// lazyReferrers returns a function that builds the Referrers of a payload
// or parameter schema the first time a check asks, and once, however many
// properties under the schema ask: building them walks the whole schema.
func lazyReferrers(root *diff.SchemaDiff) func() schemawalk.Referrers {
	return sync.OnceValue(func() schemawalk.Referrers {
		return schemawalk.NewReferrers(root)
	})
}
