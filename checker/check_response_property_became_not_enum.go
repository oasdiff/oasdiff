package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponsePropertyBecameNotEnumId        = "response-property-became-not-enum"
	ResponsePropertyBecameNotEnumCommentId = "response-property-became-not-enum-comment"
)

func ResponsePropertyBecameNotEnumCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	walkModifiedResponseSchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		info.walkProperties(func(p mediaTypePropertyInfo) {
			if !values.BecameNotEnum(p.propertyDiff) {
				return
			}

			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.methodDiff, p.propertyDiff, "enum")
			result = append(result, p.newChange(
				ResponsePropertyBecameNotEnumId,
				[]any{p.FullName(), info.responseStatus},
				ResponsePropertyBecameNotEnumCommentId,
			).WithSources(baseSource, revisionSource))
		})
	})

	return result
}
