package checker

import (
	"github.com/oasdiff/oasdiff/diff"
)

// mediaTypeInfo is what the walkers in this file hand their processors.
//
// responseStatus is empty for request bodies and carries the status code for
// responses.
type mediaTypeInfo struct {
	path             string
	method           string
	responseStatus   string
	operationItem    *diff.MethodDiff
	mediaType        string
	mediaTypeDetails string
	schemaDiff       *diff.SchemaDiff

	config            *Config
	operationsSources diff.OperationsSourcesMap
}

// newChange returns an ApiChange with info's plumbing pre-filled, for the
// caller to decorate further.
//
// It does not append responseStatus to args, though response checks generally
// pass it: each check ID's args shape is fixed at the localization layer, so
// the check owns that decision.
func (info mediaTypeInfo) newChange(id string, args []any, comment string) ApiChange {
	return NewApiChange(
		id,
		info.config,
		args,
		comment,
		info.operationsSources,
		info.operationItem.Revision,
		info.method,
		info.path,
	).WithSchema(info.schemaDiff, info.schemaDiff, "").WithDetails(info.mediaTypeDetails).
		WithAllOfDisclaimers(false, info.schemaDiff)
}
