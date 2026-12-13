package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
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

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if info.SchemaDiff.ConstDiff != nil {
			constDiff := info.SchemaDiff.ConstDiff
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "const")

			if constDiff.From == nil {
				result = append(result, info.NewChange(
					ResponseBodyConstAddedId,
					[]any{info.MediaType, constDiff.To, info.ResponseStatus},
					"",
				).WithSources(nil, revisionSource))
			} else if constDiff.To == nil {
				result = append(result, info.NewChange(
					ResponseBodyConstRemovedId,
					[]any{info.MediaType, constDiff.From, info.ResponseStatus},
					"",
				).WithSources(baseSource, nil))
			} else {
				result = append(result, info.NewChange(
					ResponseBodyConstChangedId,
					[]any{info.MediaType, constDiff.From, constDiff.To, info.ResponseStatus},
					"",
				).WithSources(baseSource, revisionSource))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.PropertyDiff == nil || p.PropertyDiff.Revision == nil || p.PropertyDiff.ConstDiff == nil {
				return
			}

			constDiff := p.PropertyDiff.ConstDiff
			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "const")

			if constDiff.From == nil {
				result = append(result, p.NewChange(
					ResponsePropertyConstAddedId,
					[]any{p.Name, constDiff.To, info.ResponseStatus},
					"",
				).WithSources(nil, propRevisionSource))
			} else if constDiff.To == nil {
				result = append(result, p.NewChange(
					ResponsePropertyConstRemovedId,
					[]any{p.Name, constDiff.From, info.ResponseStatus},
					"",
				).WithSources(propBaseSource, nil))
			} else {
				result = append(result, p.NewChange(
					ResponsePropertyConstChangedId,
					[]any{p.Name, constDiff.From, constDiff.To, info.ResponseStatus},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
