package diff

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/diff/internal/merge"
	"github.com/oasdiff/oasdiff/flatten/commonparams"
)

// ParametersContext holds the parameters of each operation as a request
// carries them, for the checks. It differs from the parameters in PathsDiff,
// which are compared as written, in two ways:
//   - the parameters of a path item are merged into each of its operations, so
//     moving a parameter between a path item and its operations is no change
//   - header parameters are matched by name ignoring case, so renaming a header
//     in case only is no change
type ParametersContext struct {
	// Operations holds the operations present in both specs whose parameters
	// changed: those of paths, then those of webhooks.
	Operations []OperationParameters
}

// OperationParameters holds the parameters of one operation in both specs, and
// their diff. The parameters are the operation's own and those of its path
// item that it doesn't override. Header parameters are matched by name
// ignoring case, in the override and in the diff, since HTTP header names are
// case-insensitive.
type OperationParameters struct {
	OperationPair
	BaseParameters     openapi3.Parameters
	RevisionParameters openapi3.Parameters
	ParametersDiff     *ParametersDiffByLocation
}

// Without returns a copy of the context that leaves out the operations remove
// reports. The receiver is not modified.
func (parametersContext *ParametersContext) Without(remove func(OperationPair) bool) *ParametersContext {
	if parametersContext == nil {
		return nil
	}
	result := *parametersContext
	result.Operations = slices.DeleteFunc(slices.Clone(parametersContext.Operations), func(operation OperationParameters) bool {
		return remove(operation.OperationPair)
	})
	return &result
}

func getParametersContext(config *Config, state *state, paths, webhooks pathItemPairs, base, revision *merge.Specs) (*ParametersContext, error) {
	operations, err := getOperationsParameters(config, state, paths, false, base, revision)
	if err != nil {
		return nil, err
	}
	webhookOperations, err := getOperationsParameters(config, state, webhooks, true, base, revision)
	if err != nil {
		return nil, err
	}
	return &ParametersContext{Operations: append(operations, webhookOperations...)}, nil
}

func getOperationsParameters(config *Config, state *state, pathItemPairs pathItemPairs, webhook bool, base, revision *merge.Specs) ([]OperationParameters, error) {
	result := []OperationParameters{}
	for _, pair := range getOperationPairs(pathItemPairs, webhook, base, revision) {
		pathItemPair := pathItemPairs[pair.Path]
		params1 := commonparams.MergeIgnoringHeaderCase(pathItemPair.PathItem1.Parameters, base.CarriedParameters(pair.Base))
		params2 := commonparams.MergeIgnoringHeaderCase(pathItemPair.PathItem2.Parameters, revision.CarriedParameters(pair.Revision))
		paramsDiff, err := getParametersDiffByLocation(config, state, params1, params2, pathItemPair.PathParamsMap, headerNamesIgnoringCase)
		if err != nil {
			return nil, err
		}
		if paramsDiff.Empty() {
			continue
		}
		result = append(result, OperationParameters{
			OperationPair:      pair,
			BaseParameters:     params1,
			RevisionParameters: params2,
			ParametersDiff:     paramsDiff,
		})
	}
	return result, nil
}
