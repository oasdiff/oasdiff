package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// ModifiedParameters invokes processor for every modified parameter of
// every operation whose parameters changed.
func ModifiedParameters(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *model.Config, processor func(p ParamInfo)) {
	OperationsParameters(diffReport, operationsSources, config, func(o OperationParams) {
		for location, params := range o.ParametersDiff.Modified {
			for name, paramDiff := range params {
				processor(ParamInfo{
					OpInfo:    o.OpInfo,
					Location:  location,
					ParamName: name,
					ParamDiff: paramDiff,
				})
			}
		}
	})
}
