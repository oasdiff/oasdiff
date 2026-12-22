package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyPatternRemovedId         = "request-body-pattern-removed"
	RequestBodyPatternAddedId           = "request-body-pattern-added"
	RequestBodyPatternChangedId         = "request-body-pattern-changed"
	RequestBodyPatternGeneralizedId     = "request-body-pattern-generalized"
	RequestPropertyPatternRemovedId     = "request-property-pattern-removed"
	RequestPropertyPatternAddedId       = "request-property-pattern-added"
	RequestPropertyPatternChangedId     = "request-property-pattern-changed"
	RequestPropertyPatternGeneralizedId = "request-property-pattern-generalized"
)

func RequestPropertyPatternUpdatedCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, config, func(info diffwalk.MediaTypeInfo) {
		if patternDiff := info.SchemaDiff.PatternDiff; patternDiff != nil {
			baseSource, revisionSource := location.SchemaFieldSources(info.OpInfo, info.SchemaDiff, "pattern")

			if patternDiff.To == "" {
				result = append(result, info.NewChange(
					RequestBodyPatternRemovedId,
					[]any{info.MediaType, patternDiff.From},
					"",
				).WithSources(baseSource, revisionSource))
			} else if patternDiff.From == "" {
				result = append(result, info.NewChange(
					RequestBodyPatternAddedId,
					[]any{info.MediaType, patternDiff.To},
					PatternAddedCommentId,
				).WithSources(baseSource, revisionSource))
			} else {
				id := RequestBodyPatternChangedId
				comment := PatternChangedCommentId
				if patternDiff.To == ".*" {
					id = RequestBodyPatternGeneralizedId
					comment = ""
				}
				result = append(result, info.NewChange(
					id,
					[]any{info.MediaType, patternDiff.From, patternDiff.To},
					comment,
				).WithSources(baseSource, revisionSource))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			patternDiff := p.PropertyDiff.PatternDiff
			if patternDiff == nil {
				return
			}

			propName := p.FullName()
			propBaseSource, propRevisionSource := location.SchemaFieldSources(info.OpInfo, p.PropertyDiff, "pattern")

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
