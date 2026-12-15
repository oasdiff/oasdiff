package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// WalkOperationsParameters invokes processor for every operation whose
// parameters changed, comparing the parameters each operation has, its own and
// its path item's, rather than each list where it is written.
func WalkOperationsParameters(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *model.Config, processor func(o OperationParams)) {
	if diffReport == nil || diffReport.ParametersContext == nil {
		return
	}
	for _, operation := range diffReport.ParametersContext.Operations {
		processor(OperationParams{
			OpInfo:              NewOpInfoFromDiff(config, operation.OperationPair, operationsSources, operation.Method, operation.Path, operation.Webhook),
			OperationParameters: operation,
		})
	}
}
