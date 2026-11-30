package checker

import (
	"github.com/oasdiff/oasdiff/diff"
)

// paramInfo is what walkModifiedParameters hands its processor.
type paramInfo struct {
	opInfo    opInfo
	location  string
	name      string
	paramDiff *diff.ParameterDiff
}

// newChange returns a change to the parameter's own schema.
func (p paramInfo) newChange(id string, args []any, comment string) ApiChange {
	return p.opInfo.NewApiChange(id, args, comment).WithSchema(p.paramDiff.SchemaDiff, p.paramDiff.SchemaDiff, "").
		WithAllOfDisclaimers(false, p.paramDiff.SchemaDiff)
}
