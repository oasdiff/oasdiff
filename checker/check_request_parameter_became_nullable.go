package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/nullchange"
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
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil {
			return
		}

		if id, comment := nullchange.ChangeId(nil, p.ParamDiff.SchemaDiff, RequestParameterBecameNullableId, RequestParameterBecameNotNullableId); id != "" {
			baseSource, revisionSource := nullchange.Sources(operationsSources, p.OpInfo.Operations, p.ParamDiff.SchemaDiff)
			result = append(result, p.NewChange(
				id,
				[]any{p.Location, p.ParamName},
				comment,
			).WithSources(baseSource, revisionSource))
		}

		p.WalkProperties(func(prop diffwalk.ParamPropertyInfo) {
			if id, comment := nullchange.ChangeId(prop.Parent, prop.PropertyDiff, RequestParameterPropertyBecameNullableId, RequestParameterPropertyBecameNotNullableId); id != "" {
				baseSource, revisionSource := nullchange.Sources(operationsSources, p.OpInfo.Operations, prop.PropertyDiff)
				result = append(result, prop.NewChange(
					id,
					[]any{prop.FullName(), p.Location, p.ParamName},
					comment,
				).WithSources(baseSource, revisionSource))
			}
		})
	})
	return result
}
