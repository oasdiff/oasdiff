package checker

import (
	"slices"

	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/extension"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterXExtensibleEnumValueRemovedId = "request-parameter-x-extensible-enum-value-removed"
)

func RequestParameterXExtensibleEnumValueRemovedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil {
			return
		}
		if p.ParamDiff.SchemaDiff.ExtensionsDiff == nil {
			return
		}
		if p.ParamDiff.SchemaDiff.ExtensionsDiff.Modified == nil {
			return
		}
		if p.ParamDiff.SchemaDiff.ExtensionsDiff.Modified[diff.XExtensibleEnumExtension] == nil {
			return
		}
		from, ok := p.ParamDiff.SchemaDiff.Base.Extensions[diff.XExtensibleEnumExtension].([]any)
		if !ok {
			return
		}
		to, ok := p.ParamDiff.SchemaDiff.Revision.Extensions[diff.XExtensibleEnumExtension].([]any)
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
			baseSource, revisionSource := location.SchemaDeletedItemSources(operationsSources, p.OpInfo.Operations, p.ParamDiff.SchemaDiff, diff.XExtensibleEnumExtension, enumVal)
			result = append(result, p.NewChange(
				RequestParameterXExtensibleEnumValueRemovedId,
				[]any{enumVal, p.Location, p.ParamName},
				"",
			).WithSources(baseSource, revisionSource))
		}
	})
	return result
}
