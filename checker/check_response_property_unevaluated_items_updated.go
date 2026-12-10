package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyUnevaluatedItemsAddedId   = "response-body-unevaluated-items-added"
	ResponseBodyUnevaluatedItemsRemovedId = "response-body-unevaluated-items-removed"

	ResponsePropertyUnevaluatedItemsAddedId   = "response-property-unevaluated-items-added"
	ResponsePropertyUnevaluatedItemsRemovedId = "response-property-unevaluated-items-removed"
)

func ResponsePropertyUnevaluatedItemsUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		result = append(result, singleSchemaKeywordChanges(info, DirectionResponse, unevaluatedItemsKeyword)...)
	})

	return result
}
