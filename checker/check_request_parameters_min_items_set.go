package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterMinItemsSetId = "request-parameter-min-items-set"
)

func RequestParameterMinItemsSetCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil {
			return
		}
		minItemsDiff := p.ParamDiff.SchemaDiff.MinItemsDiff
		if minItemsDiff == nil {
			return
		}
		if !bound.UintSet(minItemsDiff) {
			return
		}

		_, revisionSource := location.SchemaFieldSources(p.OpInfo, p.ParamDiff.SchemaDiff, "minItems")
		result = append(result, p.NewChange(
			RequestParameterMinItemsSetId,
			[]any{p.Location, p.ParamName, minItemsDiff.To},
			boundSetComment,
		).WithSources(nil, revisionSource))
	})
	return result
}
