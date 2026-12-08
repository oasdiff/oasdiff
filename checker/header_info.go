package checker

import (
	"github.com/oasdiff/oasdiff/diff"
)

// headerInfo is what walkModifiedResponseHeaders hands its processor.
type headerInfo struct {
	opInfo         opInfo
	responseStatus string
	responseDiff   *diff.ResponseDiff
	name           string
	headerDiff     *diff.HeaderDiff
}

// newChange returns a change to the header's own schema.
func (h headerInfo) newChange(id string, args []any, comment string) ApiChange {
	return h.opInfo.NewApiChange(id, args, comment).withSchema(h.headerDiff.SchemaDiff, h.headerDiff.SchemaDiff, "").
		withAllOfDisclaimers(false, h.headerDiff.SchemaDiff)
}
