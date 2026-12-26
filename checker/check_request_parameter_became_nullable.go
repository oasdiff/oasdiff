package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/nullchange"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterBecameNullableId    = "request-parameter-became-nullable"
	RequestParameterBecameNotNullableId = "request-parameter-became-not-nullable"
)

func RequestParameterBecameNullableCheck(diffReport *diff.Comparison, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, config, func(p diffwalk.ParamInfo) {
		if p.SchemaDiff == nil {
			return
		}

		if id, comment := nullchange.ChangeId(nil, p.SchemaDiff, RequestParameterBecameNullableId, RequestParameterBecameNotNullableId); id != "" {
			baseSource, revisionSource := nullchange.Sources(p.OpInfo, p.SchemaDiff)
			result = append(result, p.NewChange(
				id,
				[]any{p.Location, p.ParamName},
				comment,
			).WithSources(baseSource, revisionSource))
		}
	})
	return result
}
