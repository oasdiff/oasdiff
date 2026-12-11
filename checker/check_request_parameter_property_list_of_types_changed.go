package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterPropertyListOfTypesWidenedId  = "request-parameter-property-list-of-types-widened"
	RequestParameterPropertyListOfTypesNarrowedId = "request-parameter-property-list-of-types-narrowed"
)

func RequestParameterPropertyListOfTypesChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		param := p.ParamDiff.Revision
		if param == nil || p.ParamDiff.SchemaDiff == nil {
			return
		}

		p.WalkProperties(func(prop diffwalk.ParamPropertyInfo) {
			result = append(result, checkParameterPropertyListOfTypesChange(prop, param)...)
		})
	})
	return result
}
