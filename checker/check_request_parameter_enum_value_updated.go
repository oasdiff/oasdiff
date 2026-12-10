package checker

import (
	"fmt"

	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterEnumValueAddedId           = "request-parameter-enum-value-added"
	RequestParameterEnumValueRemovedId         = "request-parameter-enum-value-removed"
	RequestParameterPropertyEnumValueAddedId   = "request-parameter-property-enum-value-added"
	RequestParameterPropertyEnumValueRemovedId = "request-parameter-property-enum-value-removed"
)

func RequestParameterEnumValueUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil {
			return
		}

		result = append(result, checkParameterEnumDiff(
			p.OpInfo,
			p.NewChange,
			p.ParamDiff.SchemaDiff,
			RequestParameterEnumValueRemovedId,
			RequestParameterEnumValueAddedId,
			func(enumVal any) []any { return []any{enumVal, p.Location, p.ParamName} },
		)...)

		p.WalkProperties(func(prop diffwalk.ParamPropertyInfo) {
			result = append(result, checkParameterEnumDiff(
				p.OpInfo,
				prop.NewChange,
				prop.PropertyDiff,
				RequestParameterPropertyEnumValueRemovedId,
				RequestParameterPropertyEnumValueAddedId,
				func(enumVal any) []any {
					return []any{enumVal, prop.FullName(), p.Location, p.ParamName}
				},
			)...)
		})
	})
	return result
}

func checkParameterEnumDiff(
	opInfo diffwalk.OpInfo,
	newChange diffwalk.NewChangeFunc,
	schemaDiff *diff.SchemaDiff,
	removedId, addedId string,
	makeArgs func(enumVal any) []any,
) Changes {
	result := make(Changes, 0)
	enumDiff := schemaDiff.EnumDiff
	if enumDiff == nil {
		return result
	}

	for _, enumVal := range values.DeletedEnumValues(schemaDiff) {
		baseSource, revisionSource := location.SchemaDeletedItemSources(opInfo.OperationsSources, opInfo.Operations, schemaDiff, "enum", fmt.Sprintf("%v", enumVal))
		result = append(result, newChange(
			removedId,
			makeArgs(enumVal),
			"",
		).WithSources(baseSource, revisionSource))
	}

	for _, enumVal := range values.AddedEnumValues(schemaDiff) {
		baseSource, revisionSource := location.SchemaAddedItemSources(opInfo.OperationsSources, opInfo.Operations, schemaDiff, "enum", fmt.Sprintf("%v", enumVal))
		result = append(result, newChange(
			addedId,
			makeArgs(enumVal),
			"",
		).WithSources(baseSource, revisionSource))
	}

	return result
}
