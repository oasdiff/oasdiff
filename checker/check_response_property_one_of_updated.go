package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyOneOfAddedId       = "response-body-one-of-added"
	ResponseBodyOneOfRemovedId     = "response-body-one-of-removed"
	ResponsePropertyOneOfAddedId   = "response-property-one-of-added"
	ResponsePropertyOneOfRemovedId = "response-property-one-of-removed"
)

func ResponsePropertyOneOfUpdated(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {

		if info.SchemaDiff.OneOfDiff != nil {
			if added := info.SchemaDiff.OneOfDiff.Added; len(added) > 0 {
				baseSource, revisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "oneOf", -1, added[0].Index)
				result = append(result, info.NewChange(ResponseBodyOneOfAddedId, []any{added.String(), info.ResponseStatus}, "").
					WithSources(baseSource, revisionSource))
			}
			if deleted := info.SchemaDiff.OneOfDiff.Deleted; len(deleted) > 0 {
				baseSource, revisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "oneOf", deleted[0].Index, -1)
				result = append(result, info.NewChange(ResponseBodyOneOfRemovedId, []any{deleted.String(), info.ResponseStatus}, "").
					WithSources(baseSource, revisionSource))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.PropertyDiff.OneOfDiff == nil {
				return
			}
			propName := p.FullName()

			if added := p.PropertyDiff.OneOfDiff.Added; len(added) > 0 {
				propBaseSource, propRevisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "oneOf", -1, added[0].Index)
				result = append(result, p.NewChange(ResponsePropertyOneOfAddedId, []any{added.String(), propName, info.ResponseStatus}, "").
					WithSources(propBaseSource, propRevisionSource))
			}
			if deleted := p.PropertyDiff.OneOfDiff.Deleted; len(deleted) > 0 {
				propBaseSource, propRevisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "oneOf", deleted[0].Index, -1)
				result = append(result, p.NewChange(ResponsePropertyOneOfRemovedId, []any{deleted.String(), propName, info.ResponseStatus}, "").
					WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
