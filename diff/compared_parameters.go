package diff

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/flatten/commonparams"
)

// comparedParameters holds the parameters of two operations to compare. It
// exists for one edge case, in which they are not the operations' own
// parameters. The case arises when:
//   - one side declares the endpoint under two paths, such as /pet/{id} and
//     /pet/{petId}, so that one path is merged into the other
//   - an operation of the path that was merged holds a path level parameter
//     itself, since the merge put it there
//   - the other side declares that parameter at the path level
//
// The path level parameter is then included, so that the two are compared as
// one parameter, and not reported as added or deleted.
type comparedParameters struct {
	base     openapi3.Parameters // base operation parameters
	revision openapi3.Parameters // revision operation parameters
	// the mapping from base path parameter names to revision names, to
	// compare two operations that name a path parameter differently
	names PathParamsMap
}

// getComparedParameters returns the parameters of the two operations, each
// with the path level parameters that the other operation holds itself, so
// that the operations are compared as if they were declared under one path.
func getComparedParameters(state *state, pathItemPair *pathItemPair, operation1, operation2 *openapi3.Operation) (comparedParameters, error) {
	base, revision := state.baseOperations[operation1], state.revisionOperations[operation2]
	names := pathItemPair.PathParamsMap.withDeclaredNames(base.DeclaredNames, revision.DeclaredNames)

	parameters1, err := withPathLevelParameters(operation1.Parameters, pathItemPair.PathItem1.Parameters, revision.FromPathLevel, names)
	if err != nil {
		return comparedParameters{}, err
	}
	parameters2, err := withPathLevelParameters(operation2.Parameters, pathItemPair.PathItem2.Parameters, base.FromPathLevel, names.inverse())
	if err != nil {
		return comparedParameters{}, err
	}
	return comparedParameters{base: parameters1, revision: parameters2, names: names}, nil
}

// withPathLevelParameters returns the parameters of an operation, followed by
// each path level parameter that it takes and that is the same parameter as
// one that the operation of the other side holds from the path level. names
// holds the names of the path parameters of the other side, by those of this
// side.
func withPathLevelParameters(parameters, pathLevelParameters, otherFromPathLevel openapi3.Parameters, names PathParamsMap) (openapi3.Parameters, error) {
	if len(otherFromPathLevel) == 0 {
		return parameters, nil
	}

	result := parameters
	for _, ref := range commonparams.Inherited(pathLevelParameters, parameters) {
		parameter, err := derefParam(ref)
		if err != nil {
			return nil, err
		}
		other, err := findParam(parameter, otherFromPathLevel, names, headerNamesAsWritten)
		if err != nil {
			return nil, err
		}
		if other != nil {
			// a copy, so that the parameters of the operation are not modified
			result = append(slices.Clip(result), ref)
		}
	}
	return result, nil
}
