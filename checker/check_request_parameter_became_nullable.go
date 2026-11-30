package checker

import (
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterBecameNullableId            = "request-parameter-became-nullable"
	RequestParameterBecameNotNullableId         = "request-parameter-became-not-nullable"
	RequestParameterPropertyBecameNullableId    = "request-parameter-property-became-nullable"
	RequestParameterPropertyBecameNotNullableId = "request-parameter-property-became-not-nullable"
)

func RequestParameterBecameNullableCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	walkModifiedParameters(diffReport, operationsSources, config, func(p paramInfo) {
		if p.paramDiff.SchemaDiff == nil {
			return
		}

		if id, comment := nullabilityChangeId(nil, p.paramDiff.SchemaDiff, RequestParameterBecameNullableId, RequestParameterBecameNotNullableId); id != "" {
			baseSource, revisionSource := nullabilitySources(operationsSources, p.opInfo.operations, p.paramDiff.SchemaDiff)
			result = append(result, p.newChange(
				id,
				[]any{p.location, p.name},
				comment,
			).WithSources(baseSource, revisionSource))
		}

		p.walkProperties(func(prop paramPropertyInfo) {
			if prop.propertyDiff == nil || prop.propertyDiff.Base == nil || prop.propertyDiff.Revision == nil {
				return
			}
			if id, comment := nullabilityChangeId(prop.parent, prop.propertyDiff, RequestParameterPropertyBecameNullableId, RequestParameterPropertyBecameNotNullableId); id != "" {
				baseSource, revisionSource := nullabilitySources(operationsSources, p.opInfo.operations, prop.propertyDiff)
				result = append(result, prop.newChange(
					id,
					[]any{prop.fullName(), p.location, p.name},
					comment,
				).WithSources(baseSource, revisionSource))
			}
		})
	})
	return result
}
