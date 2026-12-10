package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// HeaderInfo is what WalkModifiedResponseHeaders hands its processor.
type HeaderInfo struct {
	OpInfo         OpInfo
	ResponseStatus string
	ResponseDiff   *diff.ResponseDiff
	HeaderName     string
	HeaderDiff     *diff.HeaderDiff
}

// NewChange returns a change to the header's own schema.
func (h HeaderInfo) NewChange(id string, args []any, comment string) model.ApiChange {
	return h.OpInfo.NewApiChange(id, args, comment).WithSchema(h.HeaderDiff.SchemaDiff, h.HeaderDiff.SchemaDiff, "").
		WithAllOfDisclaimers(false, h.HeaderDiff.SchemaDiff)
}
