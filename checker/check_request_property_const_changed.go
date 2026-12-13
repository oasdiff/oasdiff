package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyConstAddedId       = "request-body-const-added"
	RequestBodyConstRemovedId     = "request-body-const-removed"
	RequestBodyConstChangedId     = "request-body-const-changed"
	RequestPropertyConstAddedId   = "request-property-const-added"
	RequestPropertyConstRemovedId = "request-property-const-removed"
	RequestPropertyConstChangedId = "request-property-const-changed"
)

func RequestPropertyConstChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if info.SchemaDiff.ConstDiff != nil {
			constDiff := info.SchemaDiff.ConstDiff
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "const")

			if constDiff.From == nil {
				result = append(result, info.NewChange(
					RequestBodyConstAddedId,
					[]any{info.MediaType, constDiff.To},
					"",
				).WithSources(nil, revisionSource))
			} else if constDiff.To == nil {
				result = append(result, info.NewChange(
					RequestBodyConstRemovedId,
					[]any{info.MediaType, constDiff.From},
					"",
				).WithSources(baseSource, nil))
			} else {
				result = append(result, info.NewChange(
					RequestBodyConstChangedId,
					[]any{info.MediaType, constDiff.From, constDiff.To},
					"",
				).WithSources(baseSource, revisionSource))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.PropertyDiff == nil || p.PropertyDiff.ConstDiff == nil {
				return
			}

			constDiff := p.PropertyDiff.ConstDiff
			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "const")

			if constDiff.From == nil {
				result = append(result, p.NewChange(
					RequestPropertyConstAddedId,
					[]any{p.Name, constDiff.To},
					"",
				).WithSources(nil, propRevisionSource))
			} else if constDiff.To == nil {
				result = append(result, p.NewChange(
					RequestPropertyConstRemovedId,
					[]any{p.Name, constDiff.From},
					"",
				).WithSources(propBaseSource, nil))
			} else {
				result = append(result, p.NewChange(
					RequestPropertyConstChangedId,
					[]any{p.Name, constDiff.From, constDiff.To},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
