package diff

import (
	"github.com/getkin/kin-openapi/openapi3"
)

type state struct {
	graph schemaGraph

	// The name of each document's components.schemas entries.
	baseComponents     map[*openapi3.Schema]string
	revisionComponents map[*openapi3.Schema]string

	// The callback pairs being compared. A callback can reach itself through
	// its operations' callbacks.
	callbacksInProgress map[callbackPair]struct{}

	// For each side, the path parameter names of the operations that are
	// declared under other names than those of the path they are merged
	// under. The diff of an operation uses them to match a path parameter of
	// the base with one of the revision.
	baseDeclaredNames     declaredNames
	revisionDeclaredNames declaredNames

	// The compiled path and extension filters, set on first use.
	filters *pathFilters
}

type callbackPair struct {
	base, revision *openapi3.Callback
}

func newState() *state {
	return &state{graph: newSchemaGraph(), callbacksInProgress: map[callbackPair]struct{}{}}
}
