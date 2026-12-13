package checker

import (
	"strings"

	"github.com/oasdiff/oasdiff/checker/internal/object"

	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyDependentRequiredAddedId       = "request-body-dependent-required-added"
	RequestBodyDependentRequiredRemovedId     = "request-body-dependent-required-removed"
	RequestBodyDependentRequiredChangedId     = "request-body-dependent-required-changed"
	RequestPropertyDependentRequiredAddedId   = "request-property-dependent-required-added"
	RequestPropertyDependentRequiredRemovedId = "request-property-dependent-required-removed"
	RequestPropertyDependentRequiredChangedId = "request-property-dependent-required-changed"
)

func RequestPropertyDependentRequiredChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if info.SchemaDiff.DependentRequiredDiff != nil {
			depReqDiff := info.SchemaDiff.DependentRequiredDiff
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "dependentRequired")
			for key, values := range depReqDiff.Added {
				result = append(result, info.NewChange(
					RequestBodyDependentRequiredAddedId,
					[]any{key, strings.Join(values, ", ")},
					"",
				).WithSources(nil, revisionSource))
			}
			for key, values := range depReqDiff.Deleted {
				result = append(result, info.NewChange(
					RequestBodyDependentRequiredRemovedId,
					[]any{key, strings.Join(values, ", ")},
					"",
				).WithSources(baseSource, nil))
			}
			for key, stringsDiff := range depReqDiff.Modified {
				result = append(result, info.NewChange(
					RequestBodyDependentRequiredChangedId,
					[]any{key, object.DependentRequiredChange(stringsDiff)},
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
					RequestPropertyDependentRequiredAddedId,
					[]any{propName, key, strings.Join(values, ", ")},
					"",
				).WithSources(nil, propRevisionSource))
			}
			for key, values := range depReqDiff.Deleted {
				result = append(result, p.NewChange(
					RequestPropertyDependentRequiredRemovedId,
					[]any{propName, key, strings.Join(values, ", ")},
					"",
				).WithSources(propBaseSource, nil))
			}
			for key, stringsDiff := range depReqDiff.Modified {
				result = append(result, p.NewChange(
					RequestPropertyDependentRequiredChangedId,
					[]any{propName, key, object.DependentRequiredChange(stringsDiff)},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
