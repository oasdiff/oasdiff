package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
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

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if !values.BecameNotEnum(info.SchemaDiff) {
			return
		}
		baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "enum")
		result = append(result, info.NewChange(ResponseMediaTypeBecameNotEnumId, []any{info.MediaType, info.ResponseStatus}, ResponseMediaTypeBecameNotEnumCommentId).
			WithSources(baseSource, revisionSource))
	})

	return result
}
