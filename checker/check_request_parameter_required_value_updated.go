package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterBecomeRequiredId = "request-parameter-became-required"
	RequestParameterBecomeOptionalId = "request-parameter-became-optional"
)

func RequestParameterRequiredValueUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		requiredDiff := p.ParamDiff.RequiredDiff
		if requiredDiff == nil {
			return
		}
		baseSource, revisionSource := location.ParameterFieldSources(operationsSources, p.OpInfo.Operations, p.ParamDiff, "required")

		id := RequestParameterBecomeRequiredId

		if requiredDiff.To != true {
			id = RequestParameterBecomeOptionalId
		}

		result = append(result, p.OpInfo.NewApiChange(
			id,
			[]any{p.Location, p.ParamName},
			"",
		).WithSources(baseSource, revisionSource))
	})
	return result
}
