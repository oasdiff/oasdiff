package checker

import (
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponsePropertyBecameOptionalId          = "response-property-became-optional"
	ResponseWriteOnlyPropertyBecameOptionalId = "response-write-only-property-became-optional"
)

func ResponsePropertyBecameOptionalCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	walkModifiedResponseSchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		info.walkRequiredChanges(operationsSources, func(change requiredChange) {
			if change.added {
				return
			}
			id := ResponsePropertyBecameOptionalId
			if change.base.WriteOnly || change.revision.WriteOnly {
				id = ResponseWriteOnlyPropertyBecameOptionalId
			}
			result = append(result, change.newChange(id, []any{change.path, info.responseStatus}, ""))
		})
	})

	return result
}
