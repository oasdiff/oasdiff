package checker

import (
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponsePropertyBecameRequiredId          = "response-property-became-required"
	ResponseWriteOnlyPropertyBecameRequiredId = "response-write-only-property-became-required"
)

func ResponsePropertyBecameRequiredCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	walkModifiedResponseSchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		info.walkRequiredChanges(operationsSources, func(change requiredChange) {
			if !change.added {
				return
			}
			id := ResponsePropertyBecameRequiredId
			if change.base.writeOnly || change.revision.writeOnly {
				id = ResponseWriteOnlyPropertyBecameRequiredId
			}
			result = append(result, change.newChange(id, []any{change.path, info.responseStatus}, ""))
		})
	})

	return result
}
