package merge

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// pathKey returns the key under which mergedPaths matches path: the path
// itself, or, when path parameter names are ignored, the path without them.
func pathKey(path string, includePathParams bool) string {
	if includePathParams {
		return path
	}
	normalized, _, _ := NormalizeTemplatedPath(path)
	return normalized
}

func mergedPaths(specs []NamedSpec, includePathParams bool) (*openapi3.Paths, Operations, error) {
	pathItems, operations, err := mergePathItems(specs, false, func(path string) string { return pathKey(path, includePathParams) })
	if err != nil {
		return nil, nil, err
	}
	result := openapi3.NewPaths()
	for path, pathItem := range pathItems {
		result.Set(path, pathItem)
	}
	return result, operations, nil
}

// mergedWebhooks merges the webhooks of the specs by name, as mergedPaths merges paths.
func mergedWebhooks(specs []NamedSpec) (map[string]*openapi3.PathItem, Operations, error) {
	return mergePathItems(specs, true, func(name string) string { return name })
}

// mergePathItems merges the path items of the specs: those of their webhooks, or of their paths.
// Path items whose names have the same keyOf are merged into one, under the first name seen.
// An operation declared in more than one of them is taken from the one with the latest x-since-date.
// It also returns what the merge records about each operation of the merged path items.
func mergePathItems(specs []NamedSpec, webhook bool, keyOf func(string) string) (map[string]*openapi3.PathItem, Operations, error) {
	merge := newPathItemMerge(webhook, keyOf)
	for _, s := range specs {
		pathItems, err := declaredPathItems(s, webhook)
		if err != nil {
			return nil, nil, err
		}
		for _, declared := range pathItems {
			if err := merge.add(declared); err != nil {
				return nil, nil, err
			}
		}
	}
	return merge.pathItems, merge.relocate(), nil
}

// withoutShared returns the parameters of a path item that its operation
// has to hold itself: those that are not identical to one of the shared
// parameters. A parameter that is identical to a shared one is left out,
// since the operation takes it from the merged path item.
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

// pathParameterNames returns the name in the path to of each path parameter
// that the path from names differently. The two are the same path except for
// the names of their parameters.
func pathParameterNames(from, to string) map[string]string {
	if from == to {
		return nil
	}
	_, _, fromNames := NormalizeTemplatedPath(from)
	_, _, toNames := NormalizeTemplatedPath(to)
	names, _ := NamesByPosition(fromNames, toNames)
	maps.DeleteFunc(names, func(from, to string) bool { return from == to })
	return names
}

// renamePathParameters returns the parameters with each path parameter under
// its name in names, if it has one. It doesn't modify the parameters.
func renamePathParameters(parameters openapi3.Parameters, names map[string]string) openapi3.Parameters {
	if len(names) == 0 {
		return parameters
	}

	result := slices.Clone(parameters)
	for i, parameter := range result {
		if parameter == nil || parameter.Value == nil || parameter.Value.In != openapi3.ParameterInPath {
			continue
		}
		if name, ok := names[parameter.Value.Name]; ok {
			renamed := *parameter
			value := *parameter.Value
			value.Name = name
			renamed.Value = &value
			result[i] = &renamed
		}
	}
	return result
}

// copyPathItem returns a shallow copy of the path item.
// It copies the struct rather than listing the fields, so a field kin adds is
// carried over without a change here.
func copyPathItem(pathItem *openapi3.PathItem) *openapi3.PathItem {
	copied := *pathItem
	return &copied
}
