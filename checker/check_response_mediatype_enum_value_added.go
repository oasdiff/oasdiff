package checker

import (
	"fmt"

	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseMediaTypeEnumValueAddedId        = "response-mediatype-enum-value-added"
	ResponseMediaTypeEnumValueAddedCommentId = "response-mediatype-enum-value-added-comment"
)

func ResponseMediaTypeEnumValueAddedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	walkModifiedResponseSchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		for _, enumVal := range values.AddedEnumValues(info.schemaDiff) {
			baseSource, revisionSource := location.SchemaAddedItemSources(operationsSources, info.methodDiff, info.schemaDiff, "enum", fmt.Sprintf("%v", enumVal))
			result = append(result, info.newChange(ResponseMediaTypeEnumValueAddedId, []any{enumVal, info.mediaType, info.responseStatus}, ResponseMediaTypeEnumValueAddedCommentId).
				WithSources(baseSource, revisionSource))
		}
	})

	return result
}
