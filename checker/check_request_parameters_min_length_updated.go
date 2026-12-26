package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterMinLengthIncreasedId = "request-parameter-min-length-increased"
	RequestParameterMinLengthDecreasedId = "request-parameter-min-length-decreased"
)

func RequestParameterMinLengthUpdatedCheck(diffReport *diff.Comparison, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, config, func(p diffwalk.ParamInfo) {
		if p.SchemaDiff == nil {
			return
		}
		minLengthDiff := p.SchemaDiff.MinLengthDiff
		if minLengthDiff == nil {
			return
		}
		if bound.UintSet(minLengthDiff) || bound.UintUnset(minLengthDiff) {
			return
		}

		baseSource, revisionSource := location.SchemaFieldSources(p.OpInfo, p.SchemaDiff, "minLength")

		id := RequestParameterMinLengthIncreasedId
		if bound.Decreased(minLengthDiff) {
			id = RequestParameterMinLengthDecreasedId
		}

		result = append(result, p.NewChange(
			id,
			[]any{p.Location, p.ParamName, minLengthDiff.From, minLengthDiff.To},
			"",
		).WithSources(baseSource, revisionSource))
	})
	return result
}
