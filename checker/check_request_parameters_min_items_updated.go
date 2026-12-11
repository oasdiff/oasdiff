package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterMinItemsIncreasedId = "request-parameter-min-items-increased"
	RequestParameterMinItemsDecreasedId = "request-parameter-min-items-decreased"
)

func RequestParameterMinItemsUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil {
			return
		}
		minItemsDiff := p.ParamDiff.SchemaDiff.MinItemsDiff
		if minItemsDiff == nil {
			return
		}
		if bound.UintSet(minItemsDiff) || bound.UintUnset(minItemsDiff) {
			// reported by request-parameter-min-items-set and -unset
			return
		}

		baseSource, revisionSource := location.SchemaFieldSources(operationsSources, p.OpInfo.Operations, p.ParamDiff.SchemaDiff, "minItems")

		id := RequestParameterMinItemsIncreasedId
		if !bound.Increased(minItemsDiff) {
			id = RequestParameterMinItemsDecreasedId
		}

		result = append(result, p.NewChange(
			id,
			[]any{p.Location, p.ParamName, minItemsDiff.From, minItemsDiff.To},
			"",
		).WithSources(baseSource, revisionSource))
	})
	return result
}
