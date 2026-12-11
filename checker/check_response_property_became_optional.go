package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponsePropertyBecameOptionalId          = "response-property-became-optional"
	ResponseWriteOnlyPropertyBecameOptionalId = "response-write-only-property-became-optional"
)

func ResponsePropertyBecameOptionalCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkRequiredChanges(operationsSources, func(change diffwalk.RequiredChange) {
			if change.Added {
				return
			}
			id := ResponsePropertyBecameOptionalId
			if change.Base.WriteOnly || change.Revision.WriteOnly {
				id = ResponseWriteOnlyPropertyBecameOptionalId
			}
			result = append(result, change.NewChange(id, []any{change.Path, info.ResponseStatus}, ""))
		})
	})

	return result
}
