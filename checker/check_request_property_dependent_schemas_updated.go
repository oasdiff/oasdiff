package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyDependentSchemaAddedId       = "request-body-dependent-schema-added"
	RequestBodyDependentSchemaRemovedId     = "request-body-dependent-schema-removed"
	RequestPropertyDependentSchemaAddedId   = "request-property-dependent-schema-added"
	RequestPropertyDependentSchemaRemovedId = "request-property-dependent-schema-removed"
)

func RequestPropertyDependentSchemasUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if info.SchemaDiff.DependentSchemasDiff != nil {
			depSchemasDiff := info.SchemaDiff.DependentSchemasDiff
			for _, name := range depSchemasDiff.Added {
				revisionSource := location.SchemaMapItemSource(operationsSources, info.OpInfo.RevisionOperation(), depSchemasDiff.Revision, name)
				result = append(result, info.NewChange(RequestBodyDependentSchemaAddedId, []any{name}, "").
					WithSources(nil, revisionSource))
			}
			for _, name := range depSchemasDiff.Deleted {
				baseSource := location.SchemaMapItemSource(operationsSources, info.OpInfo.BaseOperation(), depSchemasDiff.Base, name)
				result = append(result, info.NewChange(RequestBodyDependentSchemaRemovedId, []any{name}, "").
					WithSources(baseSource, nil))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.PropertyDiff.DependentSchemasDiff == nil {
				return
			}
			propName := p.FullName()
			depSchemasDiff := p.PropertyDiff.DependentSchemasDiff
			for _, name := range depSchemasDiff.Added {
				revisionSource := location.SchemaMapItemSource(operationsSources, info.OpInfo.RevisionOperation(), depSchemasDiff.Revision, name)
				result = append(result, p.NewChange(RequestPropertyDependentSchemaAddedId, []any{name, propName}, "").
					WithSources(nil, revisionSource))
			}
			for _, name := range depSchemasDiff.Deleted {
				baseSource := location.SchemaMapItemSource(operationsSources, info.OpInfo.BaseOperation(), depSchemasDiff.Base, name)
				result = append(result, p.NewChange(RequestPropertyDependentSchemaRemovedId, []any{name, propName}, "").
					WithSources(baseSource, nil))
			}
		})
	})

	return result
}
