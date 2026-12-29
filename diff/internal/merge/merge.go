// Package merge merges the specs of one side of a comparison into one set of
// paths and one of webhooks, in which each endpoint appears once.
package merge

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/flatten/commonparams"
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

// declaredLater reports whether an operation has a later x-since-date than
// another declaration of the same endpoint. Two declarations with the same
// date are an error, since neither can be chosen.
func declaredLater(method string, declared declaredPathItem, operation *openapi3.Operation, other declaredPathItem, otherOperation *openapi3.Operation, webhook bool) (bool, error) {
	otherSince, err := other.sinceDate(method, otherOperation, webhook)
	if err != nil {
		return false, err
	}
	since, err := declared.sinceDate(method, operation, webhook)
	if err != nil {
		return false, err
	}
	if since == otherSince {
		return false, &DuplicateEndpointError{Method: method, Path1: other.path, Source1: other.spec.Name, Path2: declared.path, Source2: declared.spec.Name, Webhook: webhook}
	}
	return since.After(otherSince), nil
}

// relocateOperations makes a merged path item hold each of its operations as
// it was declared, and returns the operations. host is the path item that
// merged is a copy of.
//
// An operation taken from another path item was declared with that path
// item's parameters. A parameter that every path item of the operations
// declares, by location and name, stays in the merged path item. A path
// parameter has the same name in two paths if it is at the same position. An
// operation whose path item declares a parameter differently, or declares one
// that does not stay, holds that parameter itself. The parameter keeps the
// name it is declared with, so that a path parameter with another name in the
// path of the operation is a difference of the operation.
func relocateOperations(merged *openapi3.PathItem, host declaredPathItem, declaredIn map[*openapi3.Operation]declaredPathItem) []*openapi3.Operation {
	operations := merged.Operations()
	shared := sharedParameters(operations, host, declaredIn)

	result := make([]*openapi3.Operation, 0, len(operations))
	for method, operation := range operations {
		declared := declaredIn[operation]
		if own := withoutShared(declared.pathItem.Parameters, shared); len(own) > 0 {
			relocated := *operation
			relocated.Parameters = commonparams.Merge(own, operation.Parameters)
			operation = &relocated
			merged.SetOperation(method, operation)
			declaredIn[operation] = declared
		}
		result = append(result, operation)
	}
	if !slices.Equal(shared, merged.Parameters) {
		merged.Parameters = shared
	}
	return result
}

// sharedParameters returns the parameters that stay in the merged path item:
// those that every path item of the operations declares, by location and
// name. Their path parameters are named as in the path of host.
func sharedParameters(operations map[string]*openapi3.Operation, host declaredPathItem, declaredIn map[*openapi3.Operation]declaredPathItem) openapi3.Parameters {
	// in the order of their methods, so that the result is the same on every run
	pathItems := []declaredPathItem{}
	for _, method := range slices.Sorted(maps.Keys(operations)) {
		declared := declaredIn[operations[method]]
		if !slices.ContainsFunc(pathItems, func(other declaredPathItem) bool { return other.pathItem == declared.pathItem }) {
			pathItems = append(pathItems, declared)
		}
	}
	if len(pathItems) == 0 {
		return host.pathItem.Parameters
	}

	// The parameters are those of host when one of its operations is left, so
	// that a path item with nothing to relocate is kept as it is.
	first := pathItems[0]
	if i := slices.IndexFunc(pathItems, func(other declaredPathItem) bool { return other.pathItem == host.pathItem }); i >= 0 {
		first = pathItems[i]
	}

	result := first.parametersNamedAs(host)
	for _, other := range pathItems {
		if other.pathItem == first.pathItem {
			continue
		}
		others := other.parametersNamedAs(host)
		result = slices.DeleteFunc(slices.Clone(result), func(parameter *openapi3.ParameterRef) bool {
			return !slices.ContainsFunc(others, func(other *openapi3.ParameterRef) bool { return sameLocationAndName(parameter, other) })
		})
	}
	return result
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

// sameParameter reports whether two parameters are declared alike. Their
// position in the source is not part of the comparison.
func sameParameter(parameter1, parameter2 *openapi3.ParameterRef) bool {
	if parameter1 == nil || parameter2 == nil || parameter1.Value == nil || parameter2.Value == nil {
		return parameter1 == parameter2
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
