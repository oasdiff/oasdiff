package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterConstAddedId   = "request-parameter-const-added"
	RequestParameterConstRemovedId = "request-parameter-const-removed"
	RequestParameterConstChangedId = "request-parameter-const-changed"
)

func RequestParameterConstChangedCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil || p.ParamDiff.SchemaDiff.ConstDiff == nil {
			return
		}

		constDiff := p.ParamDiff.SchemaDiff.ConstDiff
		baseSource, revisionSource := location.SchemaFieldSources(p.OpInfo, p.ParamDiff.SchemaDiff, "const")

		if constDiff.From == nil {
			result = append(result, p.NewChange(
				RequestParameterConstAddedId,
				[]any{constDiff.To, p.Location, p.ParamName},
				"",
			).WithSources(nil, revisionSource))
		} else if constDiff.To == nil {
			result = append(result, p.NewChange(
				RequestParameterConstRemovedId,
				[]any{constDiff.From, p.Location, p.ParamName},
				"",
			).WithSources(baseSource, nil))
		} else {
			result = append(result, p.NewChange(
				RequestParameterConstChangedId,
				[]any{p.Location, p.ParamName, constDiff.From, constDiff.To},
				"",
			).WithSources(baseSource, revisionSource))
		}
	})
	return result
}
