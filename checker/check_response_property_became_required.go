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
		info.WalkRequiredChanges(operationsSources, func(change diffwalk.RequiredChange) {
			if !change.Added {
				return
			}
			id := ResponsePropertyBecameRequiredId
			if change.Base.WriteOnly || change.Revision.WriteOnly {
				id = ResponseWriteOnlyPropertyBecameRequiredId
			}
			result = append(result, change.NewChange(id, []any{change.Path, info.ResponseStatus}, ""))
		})
	})

	return result
}
