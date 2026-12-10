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
		walkRequiredChanges(info, operationsSources, func(change requiredChange) {
			// a read-only property is not sent in a request
			if change.revision.ReadOnly {
				return
			}
			args := []any{change.path}
			switch {
			case !change.added:
				result = append(result, change.newChange(RequestPropertyBecameOptionalId, args, ""))
			case !change.revision.HasDefault:
				result = append(result, change.newChange(RequestPropertyBecameRequiredId, args, ""))
			default:
				// The property has a default value, but a request that omits a
				// required property is still invalid under the new contract (the
				// default is a server-side fallback, not a validity rule). So this
				// is breaking, same as the no-default case, with a comment
				// explaining why the default does not make it safe.
				result = append(result, change.newChange(RequestPropertyBecameRequiredWithDefaultId, args, RequiredRequestPropertyWithDefaultCommentId))
			}
		})
	})

	return result
}
