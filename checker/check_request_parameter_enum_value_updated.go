package checker

import (
	"fmt"

	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterEnumValueAddedId   = "request-parameter-enum-value-added"
	RequestParameterEnumValueRemovedId = "request-parameter-enum-value-removed"
)

func RequestParameterEnumValueUpdatedCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil {
			return
		}

		result = append(result, checkParameterEnumDiff(
			p.OpInfo,
			p,
			p.ParamDiff.SchemaDiff,
			RequestParameterEnumValueRemovedId,
			RequestParameterEnumValueAddedId,
			func(enumVal any) []any { return []any{enumVal, p.Location, p.ParamName} },
		)...)
	})
	return result
}

// enumOwner is a parameter, or a property of one, whose enum changed.
type enumOwner interface {
	NewChange(id string, args []any, comment string) model.ApiChange
	AddedEnumValueAdjustments(value any) adjust.List
	RemovedEnumValueAdjustments(value any) adjust.List
}

func checkParameterEnumDiff(
	opInfo diffwalk.OpInfo,
	owner enumOwner,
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
		baseSource, revisionSource := location.SchemaDeletedItemSources(opInfo, schemaDiff, "enum", fmt.Sprintf("%v", enumVal))
		result = append(result, owner.NewChange(
			removedId,
			makeArgs(enumVal),
			"",
		).WithSources(baseSource, revisionSource).WithAdjustments(owner.RemovedEnumValueAdjustments(enumVal)))
	}

	for _, enumVal := range values.AddedEnumValues(schemaDiff) {
		baseSource, revisionSource := location.SchemaAddedItemSources(opInfo, schemaDiff, "enum", fmt.Sprintf("%v", enumVal))
		result = append(result, owner.NewChange(
			addedId,
			makeArgs(enumVal),
			"",
		).WithSources(baseSource, revisionSource).WithAdjustments(owner.AddedEnumValueAdjustments(enumVal)))
	}

	return result
}
