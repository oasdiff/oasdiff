package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterBecameEnumId = "request-parameter-became-enum"
)

func RequestParameterBecameEnumCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil {
			return
		}
		baseSource, revisionSource := location.SchemaFieldSources(operationsSources, p.OpInfo.Operations, p.ParamDiff.SchemaDiff, "enum")

		if enumDiff := p.ParamDiff.SchemaDiff.EnumDiff; enumDiff == nil || !enumDiff.EnumAdded {
			return
		}

		result = append(result, p.NewChange(
			RequestParameterBecameEnumId,
			[]any{p.Location, p.ParamName},
			"",
		).WithSources(baseSource, revisionSource))
	})
	return result
}
