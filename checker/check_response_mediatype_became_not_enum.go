package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseMediaTypeBecameNotEnumId        = "response-mediatype-became-not-enum"
	ResponseMediaTypeBecameNotEnumCommentId = "response-mediatype-became-not-enum-comment"
)

func ResponseMediaTypeBecameNotEnumCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	walkModifiedResponseSchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		if !values.BecameNotEnum(info.schemaDiff) {
			return
		}
		baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.methodDiff, info.schemaDiff, "enum")
		result = append(result, info.newChange(ResponseMediaTypeBecameNotEnumId, []any{info.mediaType, info.responseStatus}, ResponseMediaTypeBecameNotEnumCommentId).
			WithSources(baseSource, revisionSource))
	})

	return result
}
