package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterPropertyEnumValueAddedId   = "request-parameter-property-enum-value-added"
	RequestParameterPropertyEnumValueRemovedId = "request-parameter-property-enum-value-removed"
)

func RequestParameterPropertyEnumValueUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil {
			return
		}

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
