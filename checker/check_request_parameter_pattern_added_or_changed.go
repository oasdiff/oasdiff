package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterPatternAddedId       = "request-parameter-pattern-added"
	RequestParameterPatternRemovedId     = "request-parameter-pattern-removed"
	RequestParameterPatternChangedId     = "request-parameter-pattern-changed"
	RequestParameterPatternGeneralizedId = "request-parameter-pattern-generalized"
	PatternChangedCommentId              = "pattern-changed-warn-comment"
	PatternAddedCommentId                = "pattern-added-error-comment"
)

func RequestParameterPatternAddedOrChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil {
			return
		}
		baseSource, revisionSource := location.SchemaFieldSources(operationsSources, p.OpInfo.Operations, p.ParamDiff.SchemaDiff, "pattern")
		patternDiff := p.ParamDiff.SchemaDiff.PatternDiff
		if patternDiff == nil {
			return
		}

		if patternDiff.From == "" {
			result = append(result, p.NewChange(
				RequestParameterPatternAddedId,
				[]any{patternDiff.To, p.Location, p.ParamName},
				PatternAddedCommentId,
			).WithSources(nil, revisionSource))
		} else if patternDiff.To == "" {
			result = append(result, p.NewChange(
				RequestParameterPatternRemovedId,
				[]any{patternDiff.From, p.Location, p.ParamName},
				"",
			).WithSources(baseSource, nil))
		} else {
			id := RequestParameterPatternChangedId
			comment := PatternChangedCommentId

			if patternDiff.To == ".*" {
				id = RequestParameterPatternGeneralizedId
				comment = ""
			}

			result = append(result, p.NewChange(
				id,
				[]any{p.Location, p.ParamName, patternDiff.From, patternDiff.To},
				comment,
			).WithSources(baseSource, revisionSource))
		}
	})
	return result
}
