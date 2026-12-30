package diff

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/flatten/commonparams"
)

// comparedParameters holds the parameters that the diff of a pair of
// operations compares: each operation's own parameters, and one kind of path
// level parameter.
//
// When the operation of one side holds a path level parameter itself, since
// its path was merged into another, and the other side declares that
// parameter at the path level, the path level parameter is included. The two
// are then compared as one parameter, and not reported as added or deleted.
type comparedParameters struct {
	base     openapi3.Parameters // base operation parameters
	revision openapi3.Parameters // revision operation parameters
	names    PathParamsMap       // map of base path parameter names to revision names
}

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

	// Merge returns the parameters of the operation, followed by the path
	// level parameters that the operation does not override.
	result := parameters
	for _, ref := range commonparams.Merge(pathLevelParameters, parameters)[len(parameters):] {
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
