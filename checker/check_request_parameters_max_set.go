package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterMaxSetId          = "request-parameter-max-set"
	RequestParameterExclusiveMaxSetId = "request-parameter-exclusive-max-set"
)

func RequestParameterMaxSetCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil {
			return
		}
		for _, entry := range []struct {
			id    string
			field string
			bound diff.SchemaBound
		}{
			{RequestParameterMaxSetId, "maximum", maximumBound},
			{RequestParameterExclusiveMaxSetId, "exclusiveMaximum", exclusiveMaximumBound},
		} {
			value, ok := entry.bound.WasSet(p.ParamDiff.SchemaDiff)
			if !ok {
				continue
			}
			_, revisionSource := location.SchemaFieldSources(p.OpInfo, p.ParamDiff.SchemaDiff, entry.field)
			result = append(result, p.NewChange(
				entry.id,
				[]any{p.Location, p.ParamName, value},
				boundSetComment,
			).WithSources(nil, revisionSource))
		}
	})
	return result
}
