package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterListOfTypesWidenedId  = "request-parameter-list-of-types-widened"
	RequestParameterListOfTypesNarrowedId = "request-parameter-list-of-types-narrowed"
)

func RequestParameterListOfTypesChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		param := p.ParamDiff.Revision
		if param == nil {
			return
		}

		result = append(result, checkParameterListOfTypesChange(p, param)...)
	})
	return result
}
