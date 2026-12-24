package diff

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/flatten/commonparams"
)

// declaration is where an operation is declared: the spec, and the path item
// in it.
type declaration struct {
	spec     namedSpec
	path     string // the path, or the name of the webhook
	pathItem *openapi3.PathItem
}

// specOf is the spec that each operation is declared in. It is keyed by
// operation, since the operations of one merged path item can come from
// different specs.
type specOf map[*openapi3.Operation]*openapi3.T

// adopt makes a merged path item hold each of its operations as it was
// declared, and returns the operations. host is the declaration that merged
// is a copy of.
//
// An operation taken from another path item was declared with that path
// item's parameters and under that path. It is replaced by a copy that
// carries those parameters, with its path parameters named as in the path of
// host, as a renamed path parameter is matched in a comparison of two paths.
// The parameters of host then move into its own operations, so that they
// don't apply to the operations taken from other path items.
func adopt(merged *openapi3.PathItem, host declaration, declaredIn map[*openapi3.Operation]declaration) []*openapi3.Operation {
	operations := merged.Operations()

	// whether a path item that merged takes an operation from, or host itself, has parameters
	pathItemParameters := false
	for _, operation := range operations {
		if declared := declaredIn[operation]; declared.pathItem != host.pathItem {
			pathItemParameters = pathItemParameters || len(declared.pathItem.Parameters) > 0 || len(host.pathItem.Parameters) > 0
		}
	}

	result := make([]*openapi3.Operation, 0, len(operations))
	for method, operation := range operations {
		declared := declaredIn[operation]
		parameters := operation.Parameters
		if pathItemParameters {
			parameters = commonparams.Merge(declared.pathItem.Parameters, parameters)
		}
		parameters = renamePathParameters(parameters, declared.path, host.path)
		if !slices.Equal(parameters, operation.Parameters) {
			adopted := *operation
			adopted.Parameters = parameters
			operation = &adopted
			merged.SetOperation(method, operation)
			declaredIn[operation] = declared
		}
		result = append(result, operation)
	}
	if pathItemParameters {
		merged.Parameters = nil
	}
	return result
}

// renamePathParameters returns the parameters with the path parameters of the
// path from named as those of the path to, which is the same path except for
// the names of its parameters. It doesn't modify the parameters.
func renamePathParameters(parameters openapi3.Parameters, from, to string) openapi3.Parameters {
	if from == to {
		return parameters
	}
	_, _, fromNames := normalizeTemplatedPath(from)
	_, _, toNames := normalizeTemplatedPath(to)
	names, ok := NewPathParamsMap(fromNames, toNames)
	if !ok {
		return parameters
	}

	result := slices.Clone(parameters)
	for i, parameter := range result {
		if parameter == nil || parameter.Value == nil || parameter.Value.In != openapi3.ParameterInPath {
			continue
		}
		if name, ok := names[parameter.Value.Name]; ok && name != parameter.Value.Name {
			renamed := *parameter
			value := *parameter.Value
			value.Name = name
			renamed.Value = &value
			result[i] = &renamed
		}
	}
	return result
}
