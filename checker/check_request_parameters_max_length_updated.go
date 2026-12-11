package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterMaxLengthDecreasedId = "request-parameter-max-length-decreased"
	RequestParameterMaxLengthIncreasedId = "request-parameter-max-length-increased"
)

func RequestParameterMaxLengthUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil {
			return
		}
		maxLengthDiff := p.ParamDiff.SchemaDiff.MaxLengthDiff
		if maxLengthDiff == nil {
			return
		}
		if maxLengthDiff.From == nil ||
			maxLengthDiff.To == nil {
			return
		}

		id := RequestParameterMaxLengthDecreasedId
		if !bound.Decreased(maxLengthDiff) {
			id = RequestParameterMaxLengthIncreasedId
		}

		baseSource, revisionSource := location.SchemaFieldSources(operationsSources, p.OpInfo.Operations, p.ParamDiff.SchemaDiff, "maxLength")
		result = append(result, p.NewChange(
			id,
			[]any{p.Location, p.ParamName, maxLengthDiff.From, maxLengthDiff.To},
			"",
		).WithSources(baseSource, revisionSource))
	})
	return result
}
