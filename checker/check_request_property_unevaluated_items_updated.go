package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyUnevaluatedItemsAddedId   = "request-body-unevaluated-items-added"
	RequestBodyUnevaluatedItemsRemovedId = "request-body-unevaluated-items-removed"

	RequestPropertyUnevaluatedItemsAddedId   = "request-property-unevaluated-items-added"
	RequestPropertyUnevaluatedItemsRemovedId = "request-property-unevaluated-items-removed"
)

func RequestPropertyUnevaluatedItemsUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		result = append(result, singleSchemaKeywordChanges(info, DirectionRequest, unevaluatedItemsKeyword)...)
	})

	return result
}
