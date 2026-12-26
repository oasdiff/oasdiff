package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterMinIncreasedId          = "request-parameter-min-increased"
	RequestParameterMinDecreasedId          = "request-parameter-min-decreased"
	RequestParameterExclusiveMinIncreasedId = "request-parameter-exclusive-min-increased"
	RequestParameterExclusiveMinDecreasedId = "request-parameter-exclusive-min-decreased"
)

func RequestParameterMinUpdatedCheck(diffReport *diff.Comparison, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, config, func(p diffwalk.ParamInfo) {
		if p.SchemaDiff == nil {
			return
		}
		for _, entry := range []struct {
			diff        *diff.ValueDiff
			increasedId string
			decreasedId string
			field       string
		}{
			{p.SchemaDiff.MinDiff, RequestParameterMinIncreasedId, RequestParameterMinDecreasedId, "minimum"},
			{p.SchemaDiff.ExclusiveMinDiff, RequestParameterExclusiveMinIncreasedId, RequestParameterExclusiveMinDecreasedId, "exclusiveMinimum"},
		} {
			if entry.diff == nil || entry.diff.From == nil || entry.diff.To == nil {
				continue
			}
			// an incomparable pair (the 3.0 boolean form of an exclusive
			// bound, or a boolean-to-number rewrite) is not an increase
			if !bound.Increased(entry.diff) && !bound.Decreased(entry.diff) {
				continue
			}
			id := entry.increasedId
			if !bound.Increased(entry.diff) {
				id = entry.decreasedId
			}
			baseSource, revisionSource := location.SchemaFieldSources(p.OpInfo, p.SchemaDiff, entry.field)
			result = append(result, p.NewChange(
				id,
				[]any{p.Location, p.ParamName, entry.diff.From, entry.diff.To},
				"",
			).WithSources(baseSource, revisionSource))
		}
	})
	return result
}
