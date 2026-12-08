package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyConstAddedId       = "response-body-const-added"
	ResponseBodyConstRemovedId     = "response-body-const-removed"
	ResponseBodyConstChangedId     = "response-body-const-changed"
	ResponsePropertyConstAddedId   = "response-property-const-added"
	ResponsePropertyConstRemovedId = "response-property-const-removed"
	ResponsePropertyConstChangedId = "response-property-const-changed"
)

func ResponsePropertyConstChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	walkModifiedResponseSchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		if info.schemaDiff.ConstDiff != nil {
			constDiff := info.schemaDiff.ConstDiff
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.operationItem, info.schemaDiff, "const")

			if constDiff.From == nil {
				result = append(result, info.newChange(
					ResponseBodyConstAddedId,
					[]any{info.mediaType, constDiff.To, info.responseStatus},
					"",
				).withSources(nil, revisionSource))
			} else if constDiff.To == nil {
				result = append(result, info.newChange(
					ResponseBodyConstRemovedId,
					[]any{info.mediaType, constDiff.From, info.responseStatus},
					"",
				).withSources(baseSource, nil))
			} else {
				result = append(result, info.newChange(
					ResponseBodyConstChangedId,
					[]any{info.mediaType, constDiff.From, constDiff.To, info.responseStatus},
					"",
				).withSources(baseSource, revisionSource))
			}
		}

		info.walkProperties(func(p mediaTypePropertyInfo) {
			if p.propertyDiff == nil || p.propertyDiff.Revision == nil || p.propertyDiff.ConstDiff == nil {
				return
			}

			constDiff := p.propertyDiff.ConstDiff
			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.operationItem, p.propertyDiff, "const")

			if constDiff.From == nil {
				result = append(result, p.newChange(
					ResponsePropertyConstAddedId,
					[]any{p.Name, constDiff.To, info.responseStatus},
					"",
				).withSources(nil, propRevisionSource))
			} else if constDiff.To == nil {
				result = append(result, p.newChange(
					ResponsePropertyConstRemovedId,
					[]any{p.Name, constDiff.From, info.responseStatus},
					"",
				).withSources(propBaseSource, nil))
			} else {
				result = append(result, p.newChange(
					ResponsePropertyConstChangedId,
					[]any{p.Name, constDiff.From, constDiff.To, info.responseStatus},
					"",
				).withSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
