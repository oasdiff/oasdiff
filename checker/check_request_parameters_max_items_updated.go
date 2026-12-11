package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterMaxItemsIncreasedId = "request-parameter-max-items-increased"
	RequestParameterMaxItemsDecreasedId = "request-parameter-max-items-decreased"
)

func RequestParameterMaxItemsUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil {
			return
		}

		// Check for maxItems on the parameter schema itself (for array parameters)
		maxItemsDiff := p.ParamDiff.SchemaDiff.MaxItemsDiff
		if maxItemsDiff == nil && p.ParamDiff.SchemaDiff.ItemsDiff != nil {
			// Fallback: check for maxItems on the items schema (legacy behavior)
			maxItemsDiff = p.ParamDiff.SchemaDiff.ItemsDiff.MaxItemsDiff
		}

		if maxItemsDiff == nil {
			return
		}
		if maxItemsDiff.From == nil ||
			maxItemsDiff.To == nil {
			return
		}

		baseSource, revisionSource := location.SchemaFieldSources(operationsSources, p.OpInfo.Operations, p.ParamDiff.SchemaDiff, "maxItems")

		id := RequestParameterMaxItemsDecreasedId
		if bound.Increased(maxItemsDiff) {
			id = RequestParameterMaxItemsIncreasedId
		}

		result = append(result, p.NewChange(
			id,
			[]any{p.Location, p.ParamName, maxItemsDiff.From, maxItemsDiff.To},
			"",
		).WithSources(baseSource, revisionSource))
	})
	return result
}
