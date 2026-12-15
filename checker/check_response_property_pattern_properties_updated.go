package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyPatternPropertyAddedId       = "response-body-pattern-property-added"
	ResponseBodyPatternPropertyRemovedId     = "response-body-pattern-property-removed"
	ResponsePropertyPatternPropertyAddedId   = "response-property-pattern-property-added"
	ResponsePropertyPatternPropertyRemovedId = "response-property-pattern-property-removed"
)

func ResponsePropertyPatternPropertiesUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if info.SchemaDiff.PatternPropertiesDiff != nil {
			patPropsDiff := info.SchemaDiff.PatternPropertiesDiff
			for _, pattern := range patPropsDiff.Added {
				revisionSource := location.SchemaMapItemSource(operationsSources, info.OpInfo.RevisionOperation(), patPropsDiff.Revision, pattern)
				result = append(result, info.NewChange(ResponseBodyPatternPropertyAddedId, []any{pattern, info.ResponseStatus}, "").
					WithSources(nil, revisionSource))
			}
			for _, pattern := range patPropsDiff.Deleted {
				baseSource := location.SchemaMapItemSource(operationsSources, info.OpInfo.BaseOperation(), patPropsDiff.Base, pattern)
				result = append(result, info.NewChange(ResponseBodyPatternPropertyRemovedId, []any{pattern, info.ResponseStatus}, "").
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
				result = append(result, p.NewChange(ResponsePropertyPatternPropertyAddedId, []any{pattern, propName, info.ResponseStatus}, "").
					WithSources(nil, revisionSource))
			}
			for _, pattern := range patPropsDiff.Deleted {
				baseSource := location.SchemaMapItemSource(operationsSources, info.OpInfo.BaseOperation(), patPropsDiff.Base, pattern)
				result = append(result, p.NewChange(ResponsePropertyPatternPropertyRemovedId, []any{pattern, propName, info.ResponseStatus}, "").
					WithSources(baseSource, nil))
			}
		})
	})

	return result
}
