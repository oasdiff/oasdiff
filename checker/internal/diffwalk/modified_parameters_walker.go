package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// WalkModifiedParameters invokes processor for every modified parameter of
// every operation whose parameters changed.
func WalkModifiedParameters(diffReport *diff.Comparison, config *model.Config, processor func(p ParamInfo)) {
	WalkOperationsParameters(diffReport, config, func(o OperationParams) {
		for location, params := range o.ParametersDiff.Modified {
			for name, paramDiff := range params {
				processor(newParamInfo(o.OpInfo, location, name, paramDiff))
			}
		}
	})
}
