package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestPropertyPatternRemovedId     = "request-property-pattern-removed"
	RequestPropertyPatternAddedId       = "request-property-pattern-added"
	RequestPropertyPatternChangedId     = "request-property-pattern-changed"
	RequestPropertyPatternGeneralizedId = "request-property-pattern-generalized"
)

func RequestPropertyPatternUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			patternDiff := p.PropertyDiff.PatternDiff
			if patternDiff == nil {
				return
			}

			propName := p.FullName()
			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "pattern")

			if patternDiff.To == "" {
				result = append(result, p.NewChange(
					RequestPropertyPatternRemovedId,
					[]any{patternDiff.From, propName},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			} else if patternDiff.From == "" {
				result = append(result, p.NewChange(
					RequestPropertyPatternAddedId,
					[]any{patternDiff.To, propName},
					PatternAddedCommentId,
				).WithSources(propBaseSource, propRevisionSource))
			} else {
				id := RequestPropertyPatternChangedId
				comment := PatternChangedCommentId
				if patternDiff.To == ".*" {
					id = RequestPropertyPatternGeneralizedId
					comment = ""
				}
				result = append(result, p.NewChange(
					id,
					[]any{propName, patternDiff.From, patternDiff.To},
					comment,
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
