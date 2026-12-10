package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// OperationParams is what OperationsParameters hands its processor.
type OperationParams struct {
	OpInfo OpInfo
	diff.OperationParameters
}

// OperationsParameters invokes processor for every operation whose
// parameters changed, comparing the parameters each operation has, its own and
// its path item's, rather than each list where it is written.
func OperationsParameters(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *model.Config, processor func(o OperationParams)) {
	parametersContext := diffReport.ParametersContext
	if parametersContext == nil {
		return
	}
	for _, operation := range parametersContext.Operations {
		path := operation.Path
		if operation.Webhook {
			path = model.WebhookPathPrefix + path
		}
		processor(OperationParams{
			OpInfo:              NewOpInfoFromDiff(config, operation.OperationPair, operationsSources, operation.Method, path),
			OperationParameters: operation,
		})
	}
}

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
