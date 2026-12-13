package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyAllOfAddedId                     = "request-body-all-of-added"
	RequestBodyAllOfRemovedId                   = "request-body-all-of-removed"
	RequestPropertyAllOfAddedId                 = "request-property-all-of-added"
	RequestPropertyAllOfRemovedId               = "request-property-all-of-removed"
	RequestBodyAllOfAddedAnnotationOnlyId       = "request-body-all-of-added-annotation-only"
	RequestBodyAllOfRemovedAnnotationOnlyId     = "request-body-all-of-removed-annotation-only"
	RequestPropertyAllOfAddedAnnotationOnlyId   = "request-property-all-of-added-annotation-only"
	RequestPropertyAllOfRemovedAnnotationOnlyId = "request-property-all-of-removed-annotation-only"
)

func RequestPropertyAllOfUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if info.SchemaDiff.AllOfDiff != nil {
			added, annotationOnlyAdded := values.SplitAnnotationOnly(info.SchemaDiff.AllOfDiff.Added, info.SchemaDiff.Revision.AllOf)
			if len(added) > 0 {
				baseSource, revisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "allOf", -1, added[0].Index)
				result = append(result, info.NewChange(RequestBodyAllOfAddedId, []any{added.String()}, "").
					WithSources(baseSource, revisionSource))
			}
			if len(annotationOnlyAdded) > 0 {
				baseSource, revisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "allOf", -1, annotationOnlyAdded[0].Index)
				result = append(result, info.NewChange(RequestBodyAllOfAddedAnnotationOnlyId, []any{annotationOnlyAdded.String()}, "").
					WithSources(baseSource, revisionSource))
			}

			deleted, annotationOnlyDeleted := values.SplitAnnotationOnly(info.SchemaDiff.AllOfDiff.Deleted, info.SchemaDiff.Base.AllOf)
			if len(deleted) > 0 {
				baseSource, revisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "allOf", deleted[0].Index, -1)
				result = append(result, info.NewChange(RequestBodyAllOfRemovedId, []any{deleted.String()}, "").
					WithSources(baseSource, revisionSource))
			}
			if len(annotationOnlyDeleted) > 0 {
				baseSource, revisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "allOf", annotationOnlyDeleted[0].Index, -1)
				result = append(result, info.NewChange(RequestBodyAllOfRemovedAnnotationOnlyId, []any{annotationOnlyDeleted.String()}, "").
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
				result = append(result, p.NewChange(RequestPropertyAllOfAddedId, []any{added.String(), propName}, "").
					WithSources(propBaseSource, propRevisionSource))
			}
			if len(annotationOnlyAdded) > 0 {
				propBaseSource, propRevisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "allOf", -1, annotationOnlyAdded[0].Index)
				result = append(result, p.NewChange(RequestPropertyAllOfAddedAnnotationOnlyId, []any{annotationOnlyAdded.String(), propName}, "").
					WithSources(propBaseSource, propRevisionSource))
			}

			deleted, annotationOnlyDeleted := values.SplitAnnotationOnly(p.PropertyDiff.AllOfDiff.Deleted, p.PropertyDiff.Base.AllOf)
			if len(deleted) > 0 {
				propBaseSource, propRevisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "allOf", deleted[0].Index, -1)
				result = append(result, p.NewChange(RequestPropertyAllOfRemovedId, []any{deleted.String(), propName}, "").
					WithSources(propBaseSource, propRevisionSource))
			}
			if len(annotationOnlyDeleted) > 0 {
				propBaseSource, propRevisionSource := location.SubschemaSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "allOf", annotationOnlyDeleted[0].Index, -1)
				result = append(result, p.NewChange(RequestPropertyAllOfRemovedAnnotationOnlyId, []any{annotationOnlyDeleted.String(), propName}, "").
					WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
