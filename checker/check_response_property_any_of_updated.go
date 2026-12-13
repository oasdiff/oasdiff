package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyAnyOfAddedId       = "response-body-any-of-added"
	ResponseBodyAnyOfRemovedId     = "response-body-any-of-removed"
	ResponsePropertyAnyOfAddedId   = "response-property-any-of-added"
	ResponsePropertyAnyOfRemovedId = "response-property-any-of-removed"
)

func ResponsePropertyAnyOfUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if info.SchemaDiff.AnyOfDiff != nil {
			if added := info.SchemaDiff.AnyOfDiff.Added; len(added) > 0 {
				baseSource, revisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "anyOf", -1, added[0].Index)
				result = append(result, info.NewChange(ResponseBodyAnyOfAddedId, []any{added.String(), info.ResponseStatus}, "").
					WithSources(baseSource, revisionSource))
			}
			if deleted := info.SchemaDiff.AnyOfDiff.Deleted; len(deleted) > 0 {
				baseSource, revisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "anyOf", deleted[0].Index, -1)
				result = append(result, info.NewChange(ResponseBodyAnyOfRemovedId, []any{deleted.String(), info.ResponseStatus}, "").
					WithSources(baseSource, revisionSource))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.PropertyDiff.AnyOfDiff == nil {
				return
			}
			propName := p.FullName()

			if added := p.PropertyDiff.AnyOfDiff.Added; len(added) > 0 {
				propBaseSource, propRevisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "anyOf", -1, added[0].Index)
				result = append(result, p.NewChange(ResponsePropertyAnyOfAddedId, []any{added.String(), propName, info.ResponseStatus}, "").
					WithSources(propBaseSource, propRevisionSource))
			}
			if deleted := p.PropertyDiff.AnyOfDiff.Deleted; len(deleted) > 0 {
				propBaseSource, propRevisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "anyOf", deleted[0].Index, -1)
				result = append(result, p.NewChange(ResponsePropertyAnyOfRemovedId, []any{deleted.String(), propName, info.ResponseStatus}, "").
					WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
