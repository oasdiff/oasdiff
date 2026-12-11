package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestPropertyBecameRequiredId            = "request-property-became-required"
	RequestPropertyBecameRequiredWithDefaultId = "request-property-became-required-with-default"
	RequestPropertyBecameOptionalId            = "request-property-became-optional"
)

func RequestPropertyRequiredUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkRequiredChanges(operationsSources, func(change diffwalk.RequiredChange) {
			// a read-only property is not sent in a request
			if change.Revision.ReadOnly {
				return
			}
			args := []any{change.Path}
			switch {
			case !change.Added:
				result = append(result, change.NewChange(RequestPropertyBecameOptionalId, args, ""))
			case !change.Revision.HasDefault:
				result = append(result, change.NewChange(RequestPropertyBecameRequiredId, args, ""))
			default:
				// The property has a default value, but a request that omits a
				// required property is still invalid under the new contract (the
				// default is a server-side fallback, not a validity rule). So this
				// is breaking, same as the no-default case, with a comment
				// explaining why the default does not make it safe.
				result = append(result, change.NewChange(RequestPropertyBecameRequiredWithDefaultId, args, RequiredRequestPropertyWithDefaultCommentId))
			}
		})
	})

	return result
}
