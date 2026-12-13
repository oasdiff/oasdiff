package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/nullchange"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyBecomeNotNullableId     = "request-body-became-not-nullable"
	RequestBodyBecomeNullableId        = "request-body-became-nullable"
	RequestPropertyBecomeNotNullableId = "request-property-became-not-nullable"
	RequestPropertyBecomeNullableId    = "request-property-became-nullable"
)

func RequestPropertyBecameNotNullableCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if id, comment := nullchange.ChangeId(nil, info.SchemaDiff, RequestBodyBecomeNullableId, RequestBodyBecomeNotNullableId); id != "" {
			baseSource, revisionSource := nullchange.Sources(operationsSources, info.OpInfo.Operations, info.SchemaDiff)
			result = append(result, info.NewChange(id, nil, comment).
				WithSources(baseSource, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if id, comment := nullchange.ChangeId(p.Parent, p.PropertyDiff, RequestPropertyBecomeNullableId, RequestPropertyBecomeNotNullableId); id != "" {
				propBaseSource, propRevisionSource := nullchange.Sources(operationsSources, info.OpInfo.Operations, p.PropertyDiff)
				result = append(result, p.NewChange(id, []any{p.FullName()}, comment).
					WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
