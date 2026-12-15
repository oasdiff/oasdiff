package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyPatternPropertyAddedId       = "request-body-pattern-property-added"
	RequestBodyPatternPropertyRemovedId     = "request-body-pattern-property-removed"
	RequestPropertyPatternPropertyAddedId   = "request-property-pattern-property-added"
	RequestPropertyPatternPropertyRemovedId = "request-property-pattern-property-removed"
)

func RequestPropertyPatternPropertiesUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if info.SchemaDiff.PatternPropertiesDiff != nil {
			patPropsDiff := info.SchemaDiff.PatternPropertiesDiff
			for _, pattern := range patPropsDiff.Added {
				revisionSource := location.SchemaMapItemSource(operationsSources, info.OpInfo.RevisionOperation(), patPropsDiff.Revision, pattern)
				result = append(result, info.NewChange(RequestBodyPatternPropertyAddedId, []any{pattern}, "").
					WithSources(nil, revisionSource))
			}
			for _, pattern := range patPropsDiff.Deleted {
				baseSource := location.SchemaMapItemSource(operationsSources, info.OpInfo.BaseOperation(), patPropsDiff.Base, pattern)
				result = append(result, info.NewChange(RequestBodyPatternPropertyRemovedId, []any{pattern}, "").
					WithSources(baseSource, nil))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.PropertyDiff.PatternPropertiesDiff == nil {
				return
			}
			propName := p.FullName()
			patPropsDiff := p.PropertyDiff.PatternPropertiesDiff
			for _, pattern := range patPropsDiff.Added {
				revisionSource := location.SchemaMapItemSource(operationsSources, info.OpInfo.RevisionOperation(), patPropsDiff.Revision, pattern)
				result = append(result, p.NewChange(RequestPropertyPatternPropertyAddedId, []any{pattern, propName}, "").
					WithSources(nil, revisionSource))
			}
			for _, pattern := range patPropsDiff.Deleted {
				baseSource := location.SchemaMapItemSource(operationsSources, info.OpInfo.BaseOperation(), patPropsDiff.Base, pattern)
				result = append(result, p.NewChange(RequestPropertyPatternPropertyRemovedId, []any{pattern, propName}, "").
					WithSources(baseSource, nil))
			}
		})
	})

	return result
}
