package checker

import (
	"fmt"

	"github.com/oasdiff/oasdiff/checker/internal/location"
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
	walkModifiedParameters(diffReport, operationsSources, config, func(p paramInfo) {
		if p.paramDiff.SchemaDiff == nil {
			return
		}

		result = append(result, checkParameterEnumDiff(
			p.opInfo,
			p.newChange,
			p.paramDiff.SchemaDiff,
			RequestParameterEnumValueRemovedId,
			RequestParameterEnumValueAddedId,
			true,
			func(enumVal any) []any { return []any{enumVal, p.location, p.name} },
		)...)

		p.walkProperties(func(prop paramPropertyInfo) {
			result = append(result, checkParameterEnumDiff(
				p.opInfo,
				prop.newChange,
				prop.propertyDiff,
				RequestParameterPropertyEnumValueRemovedId,
				RequestParameterPropertyEnumValueAddedId,
				false, // no became-enum rule covers query, path or cookie parameter properties
				func(enumVal any) []any {
					return []any{enumVal, prop.fullName(), p.location, p.name}
				},
			)...)
		})
	})
	return result
}

func checkParameterEnumDiff(
	opInfo opInfo,
	newChange func(id string, args []any, comment string) ApiChange,
	schemaDiff *diff.SchemaDiff,
	removedId, addedId string,
	becameEnumReported bool,
	makeArgs func(enumVal any) []any,
) Changes {
	result := make(Changes, 0)
	enumDiff := schemaDiff.EnumDiff
	if enumDiff == nil {
		return result
	}

	for _, enumVal := range deletedEnumValues(schemaDiff) {
		baseSource, revisionSource := location.SchemaDeletedItemSources(opInfo.operationsSources, opInfo.operations, schemaDiff, "enum", fmt.Sprintf("%v", enumVal))
		result = append(result, newChange(
			removedId,
			makeArgs(enumVal),
			"",
		).WithSources(baseSource, revisionSource))
	}

	added := enumDiff.Added
	if becameEnumReported {
		added = addedEnumValues(schemaDiff)
	}
	for _, enumVal := range added {
		baseSource, revisionSource := location.SchemaAddedItemSources(opInfo.operationsSources, opInfo.operations, schemaDiff, "enum", fmt.Sprintf("%v", enumVal))
		result = append(result, newChange(
			addedId,
			makeArgs(enumVal),
			"",
		).WithSources(baseSource, revisionSource))
	}

	return result
}
