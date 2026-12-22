package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/oasdiff/oasdiff/diff"
)

// HeaderInfo is what WalkModifiedResponseHeaders hands its processor.
type HeaderInfo struct {
	SchemaInfo
	OpInfo         OpInfo
	ResponseStatus string
	ResponseDiff   *diff.ResponseDiff
	HeaderName     string
	HeaderDiff     *diff.HeaderDiff
}

// newHeaderInfo returns the info of a response header. Its SchemaDiff is the
// schema diff of headerDiff.
func newHeaderInfo(opInfo OpInfo, responseStatus string, responseDiff *diff.ResponseDiff, name string, headerDiff *diff.HeaderDiff) HeaderInfo {
	return HeaderInfo{
		SchemaInfo:     newSchemaInfo(headerDiff.SchemaDiff, rules.DirectionResponse),
		OpInfo:         opInfo,
		ResponseStatus: responseStatus,
		ResponseDiff:   responseDiff,
		HeaderName:     name,
		HeaderDiff:     headerDiff,
	}
}

// NewChange returns a change to the header's own schema.
func (h HeaderInfo) NewChange(id string, args []any, comment string) model.ApiChange {
	return h.addSchemaInfo(h.OpInfo.NewChange(id, args, comment))
}
