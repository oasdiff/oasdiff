package checker

import (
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

	walkModifiedResponseSchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		if id, comment := nullabilityChangeId(nil, info.schemaDiff, ResponseBodyBecameNullableId, ResponseBodyBecameNotNullableId); id != "" {
			baseSource, revisionSource := nullabilitySources(operationsSources, info.operationItem, info.schemaDiff)
			result = append(result, info.newChange(id, nil, comment).
				withSources(baseSource, revisionSource))
		}

		info.walkProperties(func(p mediaTypePropertyInfo) {
			if id, comment := nullabilityChangeId(p.Parent, p.propertyDiff, ResponsePropertyBecameNullableId, ResponsePropertyBecameNotNullableId); id != "" {
				propBaseSource, propRevisionSource := nullabilitySources(operationsSources, info.operationItem, p.propertyDiff)
				result = append(result, p.newChange(
					id,
					[]any{p.FullName(), info.responseStatus},
					comment,
				).withSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
