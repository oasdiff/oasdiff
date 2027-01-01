package diff

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/diff/internal/merge"
)

type state struct {
	graph schemaGraph

	// The name of each document's components.schemas entries.
	baseComponents     map[*openapi3.Schema]string
	revisionComponents map[*openapi3.Schema]string

	// The callback pairs being compared. A callback can reach itself through
	// its operations' callbacks.
	callbacksInProgress map[callbackPair]struct{}

	// What the merge records about the operations of each side. The diff of
	// an operation takes from it the names that the operation declares for
	// its path parameters, to match one of the base with one of the revision.
	baseOperations     merge.Operations
	revisionOperations merge.Operations

	// The compiled path and extension filters, set on first use.
	filters *pathFilters
}

type callbackPair struct {
	base, revision *openapi3.Callback
}

func newState() *state {
	return &state{graph: newSchemaGraph(), callbacksInProgress: map[callbackPair]struct{}{}}
}
