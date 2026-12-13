package checker

import (
	"fmt"

	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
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

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		for _, enumVal := range values.AddedEnumValues(info.SchemaDiff) {
			baseSource, revisionSource := location.SchemaAddedItemSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "enum", fmt.Sprintf("%v", enumVal))
			result = append(result, info.NewChange(ResponseMediaTypeEnumValueAddedId, []any{enumVal, info.MediaType, info.ResponseStatus}, ResponseMediaTypeEnumValueAddedCommentId).
				WithSources(baseSource, revisionSource))
		}
	})

	return result
}
