package merge

import (
	"bytes"
	"encoding/json"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// withoutShared returns the path level parameters that an operation has to
// hold itself: those that are not identical to one of the shared parameters.
// A parameter that is identical to a shared one is left out, since the
// operation takes it from the path level of the merged path item.
func withoutShared(parameters, shared openapi3.Parameters) openapi3.Parameters {
	return slices.DeleteFunc(slices.Clone(parameters), func(parameter *openapi3.ParameterRef) bool {
		return slices.ContainsFunc(shared, func(other *openapi3.ParameterRef) bool { return sameParameter(parameter, other) })
	})
}

// sameLocationAndName reports whether two parameters are the same parameter
// of an operation, whatever else they declare.
func sameLocationAndName(parameter1, parameter2 *openapi3.ParameterRef) bool {
	if parameter1 == nil || parameter2 == nil || parameter1.Value == nil || parameter2.Value == nil {
		return parameter1 == parameter2
	}
	return parameter1.Value.In == parameter2.Value.In && parameter1.Value.Name == parameter2.Value.Name
}

// sameParameter reports whether two parameters are declared alike.
//
// Two parameters that are not one object are compared as JSON: it leaves out
// the position of each value in the source, which the values hold at every
// level and which differs between two declarations that are alike.
func sameParameter(parameter1, parameter2 *openapi3.ParameterRef) bool {
	if parameter1 == nil || parameter2 == nil || parameter1.Value == nil || parameter2.Value == nil {
		return parameter1 == parameter2
	}
	if parameter1.Value == parameter2.Value {
		return true
	}
	json1, err1 := json.Marshal(parameter1.Value)
	json2, err2 := json.Marshal(parameter2.Value)
	return err1 == nil && err2 == nil && bytes.Equal(json1, json2)
}

// pathParameterNames maps each path parameter name in the path from to the
// name at the same position in the path to. For /org/{org}/pet/{id} and
// /org/{org}/pet/{petId} it returns {"org": "org", "id": "petId"}. It returns
// nil if the two paths are equal.
func pathParameterNames(from, to string) map[string]string {
	if from == to {
		return nil
	}
	_, _, fromNames := NormalizeTemplatedPath(from)
	_, _, toNames := NormalizeTemplatedPath(to)
	names, _ := NamesByPosition(fromNames, toNames)
	return names
}

// renamePathParameters returns the parameters with each path parameter under
// its name in names, if it has another one there. It doesn't modify the
// parameters.
func renamePathParameters(parameters openapi3.Parameters, names map[string]string) openapi3.Parameters {
	if len(names) == 0 {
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
