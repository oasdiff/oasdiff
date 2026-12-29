package diff

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/flatten/commonparams"
)

// comparedParameters is the parameters of a pair of operations that their
// diff compares: those that each operation declares itself.
//
// An operation that is merged under another path item can hold a parameter
// from the path item it is declared in. If the other side declares that
// parameter in its path item, and not in the operation, that one is compared
// with it. A parameter that an endpoint declares in the path item on one side
// and in a second path item of the endpoint on the other is then a change of
// the parameter, and not a parameter added to the operation.
type comparedParameters struct {
	base, revision openapi3.Parameters
	names          PathParamsMap // the names of the path parameters of the base, by those of the revision
}

func getComparedParameters(state *state, pathItemPair *pathItemPair, operation1, operation2 *openapi3.Operation) (comparedParameters, error) {
	base, revision := state.baseOperations[operation1], state.revisionOperations[operation2]
	names := pathItemPair.PathParamsMap.withDeclaredNames(base.DeclaredNames, revision.DeclaredNames)

	parameters1, err := withPathItemParameters(operation1.Parameters, pathItemPair.PathItem1.Parameters, revision.FromPathItem,
		func(parameter, other *openapi3.Parameter) (bool, error) { return equalParams(parameter, other, names) })
	if err != nil {
		return comparedParameters{}, err
	}
	parameters2, err := withPathItemParameters(operation2.Parameters, pathItemPair.PathItem2.Parameters, base.FromPathItem,
		func(parameter, other *openapi3.Parameter) (bool, error) { return equalParams(other, parameter, names) })
	if err != nil {
		return comparedParameters{}, err
	}
	return comparedParameters{base: parameters1, revision: parameters2, names: names}, nil
}

// withPathItemParameters returns the parameters of an operation, followed by
// each parameter that it takes from its path item and that is the same
// parameter as one that the operation of the other side holds from its path
// item.
func withPathItemParameters(parameters, pathItemParameters, otherFromPathItem openapi3.Parameters, same func(parameter, other *openapi3.Parameter) (bool, error)) (openapi3.Parameters, error) {
	if len(otherFromPathItem) == 0 {
		return parameters, nil
	}

	// Merge returns the parameters of the operation, followed by those of
	// the path item that the operation does not override.
	result := parameters
	for _, ref := range commonparams.Merge(pathItemParameters, parameters)[len(parameters):] {
		parameter, err := derefParam(ref)
		if err != nil {
			return nil, err
		}
		for _, otherRef := range otherFromPathItem {
			other, err := derefParam(otherRef)
			if err != nil {
				return nil, err
			}
			isSame, err := same(parameter, other)
			if err != nil {
				return nil, err
			}
			if isSame {
				// a copy, so that the parameters of the operation are not modified
				result = append(result[:len(result):len(result)], ref)
				break
			}
		}
	}
	return result, nil
}
