package checker

import (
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

	walkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		if info.schemaDiff.DependentSchemasDiff != nil {
			depSchemasDiff := info.schemaDiff.DependentSchemasDiff
			for _, name := range depSchemasDiff.Added {
				revisionSource := location.SchemaMapItemSource(operationsSources, info.operationItem.Revision, depSchemasDiff.Revision, name)
				result = append(result, info.newChange(RequestBodyDependentSchemaAddedId, []any{name}, "").
					withSources(nil, revisionSource))
			}
			for _, name := range depSchemasDiff.Deleted {
				baseSource := location.SchemaMapItemSource(operationsSources, info.operationItem.Base, depSchemasDiff.Base, name)
				result = append(result, info.newChange(RequestBodyDependentSchemaRemovedId, []any{name}, "").
					withSources(baseSource, nil))
			}
		}

		info.walkProperties(func(p mediaTypePropertyInfo) {
			if p.propertyDiff.DependentSchemasDiff == nil {
				return
			}
			propName := p.FullName()
			depSchemasDiff := p.propertyDiff.DependentSchemasDiff
			for _, name := range depSchemasDiff.Added {
				revisionSource := location.SchemaMapItemSource(operationsSources, info.operationItem.Revision, depSchemasDiff.Revision, name)
				result = append(result, p.newChange(RequestPropertyDependentSchemaAddedId, []any{name, propName}, "").
					withSources(nil, revisionSource))
			}
			for _, name := range depSchemasDiff.Deleted {
				baseSource := location.SchemaMapItemSource(operationsSources, info.operationItem.Base, depSchemasDiff.Base, name)
				result = append(result, p.newChange(RequestPropertyDependentSchemaRemovedId, []any{name, propName}, "").
					withSources(baseSource, nil))
			}
		})
	})

	return result
}
