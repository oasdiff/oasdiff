package checker

import (
	"slices"

	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/extension"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestPropertyXExtensibleEnumValueRemovedId = "request-property-x-extensible-enum-value-removed"
)

func RequestPropertyXExtensibleEnumValueRemovedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.PropertyDiff.ExtensionsDiff == nil {
				return
			}
			if p.PropertyDiff.ExtensionsDiff.Modified == nil {
				return
			}
			if p.PropertyDiff.ExtensionsDiff.Modified[diff.XExtensibleEnumExtension] == nil {
				return
			}
			from, ok := p.PropertyDiff.Base.Extensions[diff.XExtensibleEnumExtension].([]any)
			if !ok {
				return
			}
			to, ok := p.PropertyDiff.Revision.Extensions[diff.XExtensibleEnumExtension].([]any)
			if !ok {
				return
			}

			fromSlice := make([]string, len(from))
			for i, item := range from {
				fromSlice[i] = extension.ValueText(item)
			}

			toSlice := make([]string, len(to))
			for i, item := range to {
				toSlice[i] = extension.ValueText(item)
			}

			deletedVals := make([]string, 0)
			for _, fromVal := range fromSlice {
				if !slices.Contains(toSlice, fromVal) {
					deletedVals = append(deletedVals, fromVal)
				}
			}

			for _, enumVal := range deletedVals {
				baseSource, revisionSource := location.SchemaDeletedItemSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, diff.XExtensibleEnumExtension, enumVal)
				result = append(result, p.NewChange(
					RequestPropertyXExtensibleEnumValueRemovedId,
					[]any{enumVal, p.FullName()},
					"",
				).WithSources(baseSource, revisionSource))
			}
		})
	})

	return result
}
