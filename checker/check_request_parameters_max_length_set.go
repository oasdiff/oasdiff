package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterMaxLengthSetId = "request-parameter-max-length-set"
)

func RequestParameterMaxLengthSetCheck(diffReport *diff.Comparison, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, config, func(p diffwalk.ParamInfo) {
		if p.SchemaDiff == nil {
			return
		}
		maxLengthDiff := p.SchemaDiff.MaxLengthDiff
		if maxLengthDiff == nil {
			return
		}
		if maxLengthDiff.From != nil ||
			maxLengthDiff.To == nil {
			return
		}

		_, revisionSource := location.SchemaFieldSources(p.OpInfo, p.SchemaDiff, "maxLength")
		result = append(result, p.NewChange(
			RequestParameterMaxLengthSetId,
			[]any{p.Location, p.ParamName, maxLengthDiff.To},
			boundSetComment,
		).WithSources(nil, revisionSource))
	})
	return result
}
