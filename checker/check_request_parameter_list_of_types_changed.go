package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterListOfTypesWidenedId          = "request-parameter-list-of-types-widened"
	RequestParameterListOfTypesNarrowedId         = "request-parameter-list-of-types-narrowed"
	RequestParameterPropertyListOfTypesWidenedId  = "request-parameter-property-list-of-types-widened"
	RequestParameterPropertyListOfTypesNarrowedId = "request-parameter-property-list-of-types-narrowed"
)

func RequestParameterListOfTypesChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		param := p.ParamDiff.Revision
		if param == nil {
			return
		}

		// Check parameter schema
		changes := checkParameterListOfTypesChange(
			p,
			param,
		)
		result = append(result, changes...)

		// Check parameter properties
		if p.ParamDiff.SchemaDiff != nil {
			p.WalkProperties(func(prop diffwalk.ParamPropertyInfo) {
				changes := checkParameterPropertyListOfTypesChange(
					prop,
					param,
				)
				result = append(result, changes...)
			})
		}
	})
	return result
}
