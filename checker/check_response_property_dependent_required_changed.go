package checker

import (
	"strings"

	"github.com/oasdiff/oasdiff/checker/internal/object"

	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyDependentRequiredAddedId       = "response-body-dependent-required-added"
	ResponseBodyDependentRequiredRemovedId     = "response-body-dependent-required-removed"
	ResponseBodyDependentRequiredChangedId     = "response-body-dependent-required-changed"
	ResponsePropertyDependentRequiredAddedId   = "response-property-dependent-required-added"
	ResponsePropertyDependentRequiredRemovedId = "response-property-dependent-required-removed"
	ResponsePropertyDependentRequiredChangedId = "response-property-dependent-required-changed"
)

func ResponsePropertyDependentRequiredChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if info.SchemaDiff.DependentRequiredDiff != nil {
			depReqDiff := info.SchemaDiff.DependentRequiredDiff
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "dependentRequired")
			for key, values := range depReqDiff.Added {
				result = append(result, info.NewChange(
					ResponseBodyDependentRequiredAddedId,
					[]any{info.ResponseStatus, key, strings.Join(values, ", ")},
					"",
				).WithSources(nil, revisionSource))
			}
			for key, values := range depReqDiff.Deleted {
				result = append(result, info.NewChange(
					ResponseBodyDependentRequiredRemovedId,
					[]any{info.ResponseStatus, key, strings.Join(values, ", ")},
					"",
				).WithSources(baseSource, nil))
			}
			for key, stringsDiff := range depReqDiff.Modified {
				result = append(result, info.NewChange(
					ResponseBodyDependentRequiredChangedId,
					[]any{key, info.ResponseStatus, object.DependentRequiredChange(stringsDiff)},
					"",
				).WithSources(baseSource, revisionSource))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.PropertyDiff.DependentRequiredDiff == nil {
				return
			}
			depReqDiff := p.PropertyDiff.DependentRequiredDiff
			propName := p.FullName()
			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "dependentRequired")
			for key, values := range depReqDiff.Added {
				result = append(result, p.NewChange(
					ResponsePropertyDependentRequiredAddedId,
					[]any{propName, info.ResponseStatus, key, strings.Join(values, ", ")},
					"",
				).WithSources(nil, propRevisionSource))
			}
			for key, values := range depReqDiff.Deleted {
				result = append(result, p.NewChange(
					ResponsePropertyDependentRequiredRemovedId,
					[]any{propName, info.ResponseStatus, key, strings.Join(values, ", ")},
					"",
				).WithSources(propBaseSource, nil))
			}
			for key, stringsDiff := range depReqDiff.Modified {
				result = append(result, p.NewChange(
					ResponsePropertyDependentRequiredChangedId,
					[]any{propName, key, info.ResponseStatus, object.DependentRequiredChange(stringsDiff)},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
