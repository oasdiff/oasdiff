package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyDependentSchemaAddedId       = "response-body-dependent-schema-added"
	ResponseBodyDependentSchemaRemovedId     = "response-body-dependent-schema-removed"
	ResponsePropertyDependentSchemaAddedId   = "response-property-dependent-schema-added"
	ResponsePropertyDependentSchemaRemovedId = "response-property-dependent-schema-removed"
)

func ResponsePropertyDependentSchemasUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if info.SchemaDiff.DependentSchemasDiff != nil {
			depSchemasDiff := info.SchemaDiff.DependentSchemasDiff
			for _, name := range depSchemasDiff.Added {
				revisionSource := location.SchemaMapItemSource(operationsSources, info.OpInfo.RevisionOperation(), depSchemasDiff.Revision, name)
				result = append(result, info.NewChange(ResponseBodyDependentSchemaAddedId, []any{name, info.ResponseStatus}, "").
					WithSources(nil, revisionSource))
			}
			for _, name := range depSchemasDiff.Deleted {
				baseSource := location.SchemaMapItemSource(operationsSources, info.OpInfo.BaseOperation(), depSchemasDiff.Base, name)
				result = append(result, info.NewChange(ResponseBodyDependentSchemaRemovedId, []any{name, info.ResponseStatus}, "").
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
				result = append(result, p.NewChange(ResponsePropertyDependentSchemaAddedId, []any{name, propName, info.ResponseStatus}, "").
					WithSources(nil, revisionSource))
			}
			for _, name := range depSchemasDiff.Deleted {
				baseSource := location.SchemaMapItemSource(operationsSources, info.OpInfo.BaseOperation(), depSchemasDiff.Base, name)
				result = append(result, p.NewChange(ResponsePropertyDependentSchemaRemovedId, []any{name, propName, info.ResponseStatus}, "").
					WithSources(baseSource, nil))
			}
		})
	})

	return result
}
