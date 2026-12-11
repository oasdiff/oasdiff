package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterMaxDecreasedId          = "request-parameter-max-decreased"
	RequestParameterMaxIncreasedId          = "request-parameter-max-increased"
	RequestParameterExclusiveMaxDecreasedId = "request-parameter-exclusive-max-decreased"
	RequestParameterExclusiveMaxIncreasedId = "request-parameter-exclusive-max-increased"
)

func RequestParameterMaxUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil {
			return
		}
		for _, entry := range []struct {
			diff        *diff.ValueDiff
			decreasedId string
			increasedId string
			field       string
		}{
			{p.ParamDiff.SchemaDiff.MaxDiff, RequestParameterMaxDecreasedId, RequestParameterMaxIncreasedId, "maximum"},
			{p.ParamDiff.SchemaDiff.ExclusiveMaxDiff, RequestParameterExclusiveMaxDecreasedId, RequestParameterExclusiveMaxIncreasedId, "exclusiveMaximum"},
		} {
			if entry.diff == nil || entry.diff.From == nil || entry.diff.To == nil {
				continue
			}
			// an incomparable pair (the 3.0 boolean form of an exclusive
			// bound, or a boolean-to-number rewrite) is not an increase
			if !bound.Increased(entry.diff) && !bound.Decreased(entry.diff) {
				continue
			}
			id := entry.decreasedId
			if !bound.Decreased(entry.diff) {
				id = entry.increasedId
			}
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, p.OpInfo.Operations, p.ParamDiff.SchemaDiff, entry.field)
			result = append(result, p.NewChange(
				id,
				[]any{p.Location, p.ParamName, entry.diff.From, entry.diff.To},
				"",
			).WithSources(baseSource, revisionSource))
		}
	})
	return result
}
