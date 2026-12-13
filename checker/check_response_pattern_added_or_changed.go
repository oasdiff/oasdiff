package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponsePropertyPatternAddedId   = "response-property-pattern-added"
	ResponsePropertyPatternChangedId = "response-property-pattern-changed"
	ResponsePropertyPatternRemovedId = "response-property-pattern-removed"
)

func ResponsePatternAddedOrChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			patternDiff := p.PropertyDiff.PatternDiff
			if patternDiff == nil {
				return
			}

			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "pattern")
			propName := p.FullName()

			id := ResponsePropertyPatternChangedId
			args := []any{propName, patternDiff.From, patternDiff.To, info.ResponseStatus}
			if patternDiff.To == "" || patternDiff.To == nil {
				id = ResponsePropertyPatternRemovedId
				args = []any{propName, patternDiff.From, info.ResponseStatus}
			} else if patternDiff.From == "" || patternDiff.From == nil {
				id = ResponsePropertyPatternAddedId
				args = []any{propName, patternDiff.To, info.ResponseStatus}
			}

			result = append(result, p.NewChange(id, args, "").
				WithSources(propBaseSource, propRevisionSource))
		})
	})

	return result
}
