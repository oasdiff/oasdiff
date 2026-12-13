package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyAllOfAddedId                     = "response-body-all-of-added"
	ResponseBodyAllOfRemovedId                   = "response-body-all-of-removed"
	ResponsePropertyAllOfAddedId                 = "response-property-all-of-added"
	ResponsePropertyAllOfRemovedId               = "response-property-all-of-removed"
	ResponseBodyAllOfAddedAnnotationOnlyId       = "response-body-all-of-added-annotation-only"
	ResponseBodyAllOfRemovedAnnotationOnlyId     = "response-body-all-of-removed-annotation-only"
	ResponsePropertyAllOfAddedAnnotationOnlyId   = "response-property-all-of-added-annotation-only"
	ResponsePropertyAllOfRemovedAnnotationOnlyId = "response-property-all-of-removed-annotation-only"
)

func ResponsePropertyAllOfUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if info.SchemaDiff.AllOfDiff != nil {
			added, annotationOnlyAdded := values.SplitAnnotationOnly(info.SchemaDiff.AllOfDiff.Added, info.SchemaDiff.Revision.AllOf)
			if len(added) > 0 {
				baseSource, revisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "allOf", -1, added[0].Index)
				result = append(result, info.NewChange(ResponseBodyAllOfAddedId, []any{added.String(), info.ResponseStatus}, "").
					WithSources(baseSource, revisionSource))
			}
			if len(annotationOnlyAdded) > 0 {
				baseSource, revisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "allOf", -1, annotationOnlyAdded[0].Index)
				result = append(result, info.NewChange(ResponseBodyAllOfAddedAnnotationOnlyId, []any{annotationOnlyAdded.String(), info.ResponseStatus}, "").
					WithSources(baseSource, revisionSource))
			}

			deleted, annotationOnlyDeleted := values.SplitAnnotationOnly(info.SchemaDiff.AllOfDiff.Deleted, info.SchemaDiff.Base.AllOf)
			if len(deleted) > 0 {
				baseSource, revisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "allOf", deleted[0].Index, -1)
				result = append(result, info.NewChange(ResponseBodyAllOfRemovedId, []any{deleted.String(), info.ResponseStatus}, "").
					WithSources(baseSource, revisionSource))
			}
			if len(annotationOnlyDeleted) > 0 {
				baseSource, revisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "allOf", annotationOnlyDeleted[0].Index, -1)
				result = append(result, info.NewChange(ResponseBodyAllOfRemovedAnnotationOnlyId, []any{annotationOnlyDeleted.String(), info.ResponseStatus}, "").
					WithSources(baseSource, revisionSource))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.PropertyDiff.AllOfDiff == nil {
				return
			}
			propName := p.FullName()

			added, annotationOnlyAdded := values.SplitAnnotationOnly(p.PropertyDiff.AllOfDiff.Added, p.PropertyDiff.Revision.AllOf)
			if len(added) > 0 {
				propBaseSource, propRevisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "allOf", -1, added[0].Index)
				result = append(result, p.NewChange(ResponsePropertyAllOfAddedId, []any{added.String(), propName, info.ResponseStatus}, "").
					WithSources(propBaseSource, propRevisionSource))
			}
			if len(annotationOnlyAdded) > 0 {
				propBaseSource, propRevisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "allOf", -1, annotationOnlyAdded[0].Index)
				result = append(result, p.NewChange(ResponsePropertyAllOfAddedAnnotationOnlyId, []any{annotationOnlyAdded.String(), propName, info.ResponseStatus}, "").
					WithSources(propBaseSource, propRevisionSource))
			}

			deleted, annotationOnlyDeleted := values.SplitAnnotationOnly(p.PropertyDiff.AllOfDiff.Deleted, p.PropertyDiff.Base.AllOf)
			if len(deleted) > 0 {
				propBaseSource, propRevisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "allOf", deleted[0].Index, -1)
				result = append(result, p.NewChange(ResponsePropertyAllOfRemovedId, []any{deleted.String(), propName, info.ResponseStatus}, "").
					WithSources(propBaseSource, propRevisionSource))
			}
			if len(annotationOnlyDeleted) > 0 {
				propBaseSource, propRevisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "allOf", annotationOnlyDeleted[0].Index, -1)
				result = append(result, p.NewChange(ResponsePropertyAllOfRemovedAnnotationOnlyId, []any{annotationOnlyDeleted.String(), propName, info.ResponseStatus}, "").
					WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
