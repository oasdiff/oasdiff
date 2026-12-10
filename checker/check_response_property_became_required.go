package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponsePropertyBecameRequiredId          = "response-property-became-required"
	ResponseWriteOnlyPropertyBecameRequiredId = "response-write-only-property-became-required"
)

func ResponsePropertyBecameRequiredCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		walkRequiredChanges(info, operationsSources, func(change requiredChange) {
			if !change.added {
				return
			}
			id := ResponsePropertyBecameRequiredId
			if change.base.WriteOnly || change.revision.WriteOnly {
				id = ResponseWriteOnlyPropertyBecameRequiredId
			}
			result = append(result, change.newChange(id, []any{change.path, info.ResponseStatus}, ""))
		})
	})

	return result
}
