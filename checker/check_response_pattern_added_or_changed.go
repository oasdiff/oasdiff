package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyPatternAddedId       = "response-body-pattern-added"
	ResponseBodyPatternChangedId     = "response-body-pattern-changed"
	ResponseBodyPatternRemovedId     = "response-body-pattern-removed"
	ResponsePropertyPatternAddedId   = "response-property-pattern-added"
	ResponsePropertyPatternChangedId = "response-property-pattern-changed"
	ResponsePropertyPatternRemovedId = "response-property-pattern-removed"
)

func ResponsePatternAddedOrChangedCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, config, func(info diffwalk.MediaTypeInfo) {
		if patternDiff := info.SchemaDiff.PatternDiff; patternDiff != nil {
			baseSource, revisionSource := location.SchemaFieldSources(info.OpInfo, info.SchemaDiff, "pattern")

			id := ResponseBodyPatternChangedId
			args := []any{info.MediaType, patternDiff.From, patternDiff.To, info.ResponseStatus}
			if patternDiff.To == "" || patternDiff.To == nil {
				id = ResponseBodyPatternRemovedId
				args = []any{info.MediaType, patternDiff.From, info.ResponseStatus}
			} else if patternDiff.From == "" || patternDiff.From == nil {
				id = ResponseBodyPatternAddedId
				args = []any{info.MediaType, patternDiff.To, info.ResponseStatus}
			}

			result = append(result, info.NewChange(id, args, "").
				WithSources(baseSource, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			patternDiff := p.PropertyDiff.PatternDiff
			if patternDiff == nil {
				return
			}

			propBaseSource, propRevisionSource := location.SchemaFieldSources(info.OpInfo, p.PropertyDiff, "pattern")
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
