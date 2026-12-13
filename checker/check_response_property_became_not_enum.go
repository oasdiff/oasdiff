package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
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

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if !values.BecameNotEnum(p.PropertyDiff) {
				return
			}

			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "enum")
			result = append(result, p.NewChange(
				ResponsePropertyBecameNotEnumId,
				[]any{p.FullName(), info.ResponseStatus},
				ResponsePropertyBecameNotEnumCommentId,
			).WithSources(baseSource, revisionSource))
		})
	})

	return result
}
