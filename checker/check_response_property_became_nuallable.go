package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/nullchange"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponsePropertyBecameNullableId    = "response-property-became-nullable"
	ResponseBodyBecameNullableId        = "response-body-became-nullable"
	ResponsePropertyBecameNotNullableId = "response-property-became-not-nullable"
	ResponseBodyBecameNotNullableId     = "response-body-became-not-nullable"
)

func ResponsePropertyBecameNullableCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if id, comment := nullchange.ChangeId(nil, info.SchemaDiff, ResponseBodyBecameNullableId, ResponseBodyBecameNotNullableId); id != "" {
			baseSource, revisionSource := nullchange.Sources(operationsSources, info.OpInfo.Operations, info.SchemaDiff)
			result = append(result, info.NewChange(id, nil, comment).
				WithSources(baseSource, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if id, comment := nullchange.ChangeId(p.Parent, p.PropertyDiff, ResponsePropertyBecameNullableId, ResponsePropertyBecameNotNullableId); id != "" {
				propBaseSource, propRevisionSource := nullchange.Sources(operationsSources, info.OpInfo.Operations, p.PropertyDiff)
				result = append(result, p.NewChange(
					id,
					[]any{p.FullName(), info.ResponseStatus},
					comment,
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
