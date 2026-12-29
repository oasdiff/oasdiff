package diff

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"

	"cloud.google.com/go/civil"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/flatten/commonparams"
)

// declaredPathItem is a path item as it is declared: in a spec, under a path.
type declaredPathItem struct {
	spec     namedSpec
	path     string // the path, or the name of the webhook
	pathItem *openapi3.PathItem
}

// sinceDate returns the x-since-date of an operation of the path item.
func (declared declaredPathItem) sinceDate(method string, operation *openapi3.Operation, webhook bool) (civil.Date, error) {
	since, err := sinceDateFrom(*declared.pathItem, *operation)
	if err != nil {
		return since, invalidSinceDateError(declared.spec.name, method, getPathPrefix(webhook)+declared.path, err)
	}
	return since, nil
}

// parametersNamedAs returns the parameters of the path item, with its path
// parameters named as in the path of other.
func (declared declaredPathItem) parametersNamedAs(other declaredPathItem) openapi3.Parameters {
	return renamePathParameters(declared.pathItem.Parameters, pathParameterNames(declared.path, other.path))
}

// pathKey returns the key under which mergedPaths matches path: the path
// itself, or, when path parameter names are ignored, the path without them.
func pathKey(path string, includePathParams bool) string {
	if includePathParams {
		return path
	}
	normalized, _, _ := normalizeTemplatedPath(path)
	return normalized
}

func mergedPaths(specs []namedSpec, includePathParams bool) (*openapi3.Paths, mergedOperations, error) {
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
func mergedWebhooks(specs []namedSpec) (map[string]*openapi3.PathItem, mergedOperations, error) {
	return mergePathItems(specs, true, func(name string) string { return name })
}

// mergePathItems merges the path items of the specs: those of their webhooks, or of their paths.
// Path items whose names have the same keyOf are merged into one, under the first name seen.
// An operation declared in more than one of them is taken from the one with the latest x-since-date.
// It also returns what the merge records about each operation of the merged path items.
func mergePathItems(specs []namedSpec, webhook bool, keyOf func(string) string) (map[string]*openapi3.PathItem, mergedOperations, error) {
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

// pathItemMerge is a merge of path items in progress.
type pathItemMerge struct {
	webhook bool
	keyOf   func(string) string

	pathItems map[string]*openapi3.PathItem // the merged path items, each under the first of its names
	// Matching each name against pathItems by its key would scan every name
	// added so far, which is quadratic in the number of names.
	byKey      map[string]*openapi3.PathItem
	hosts      map[*openapi3.PathItem]declaredPathItem  // the path item that each merged path item is a copy of
	declaredIn map[*openapi3.Operation]declaredPathItem // the path item that each operation is declared in
}

func newPathItemMerge(webhook bool, keyOf func(string) string) *pathItemMerge {
	return &pathItemMerge{
		webhook:    webhook,
		keyOf:      keyOf,
		pathItems:  map[string]*openapi3.PathItem{},
		byKey:      map[string]*openapi3.PathItem{},
		hosts:      map[*openapi3.PathItem]declaredPathItem{},
		declaredIn: map[*openapi3.Operation]declaredPathItem{},
	}
}

// add adds a declared path item to the merge: as a merged path item of its
// own, or, if one has the same key, as operations of that one.
func (merge *pathItemMerge) add(declared declaredPathItem) error {
	key := merge.keyOf(declared.path)
	merged := merge.byKey[key]
	if merged != nil {
		return merge.addOperations(merged, declared)
	}

	merged = copyPathItem(declared.pathItem)
	merge.pathItems[declared.path] = merged
	merge.byKey[key] = merged
	merge.hosts[merged] = declared
	for _, operation := range declared.pathItem.Operations() {
		merge.declaredIn[operation] = declared
	}
	return nil
}

// addOperations adds the operations of a declared path item to a merged path item.
// An operation that merged already has is replaced if the declared one has a later x-since-date.
func (merge *pathItemMerge) addOperations(merged *openapi3.PathItem, declared declaredPathItem) error {
	operations := declared.pathItem.Operations()
	for _, method := range slices.Sorted(maps.Keys(operations)) {
		operation := operations[method]
		if current := merged.GetOperation(method); current != nil {
			later, err := declaredLater(method, declared, operation, merge.declaredIn[current], current, merge.webhook)
			if err != nil {
				return err
			}
			if !later {
				continue
			}
		}
		merged.SetOperation(method, operation)
		merge.declaredIn[operation] = declared
	}
	return nil
}

// relocate makes each merged path item hold its operations as they were
// declared, and returns what the merge records about each operation.
func (merge *pathItemMerge) relocate() mergedOperations {
	result := mergedOperations{}
	for _, merged := range merge.pathItems {
		host := merge.hosts[merged]
		for _, operation := range relocateOperations(merged, host, merge.declaredIn) {
			declared := merge.declaredIn[operation]
			result[operation] = mergedOperation{
				spec:             declared.spec.spec,
				inheritsSecurity: operation.Security == nil,
				declaredNames:    pathParameterNames(host.path, declared.path),
			}
		}
	}
	return result
}

// declaredPathItems returns the path items of the spec: those of its webhooks, or of its paths.
// They are sorted by name, so a duplicate is reported the same way on every run.
func declaredPathItems(s namedSpec, webhook bool) ([]declaredPathItem, error) {
	pathItems := s.spec.Paths.Map()
	if webhook {
		pathItems = s.spec.Webhooks
	}
	result := make([]declaredPathItem, 0, len(pathItems))
	for _, path := range slices.Sorted(maps.Keys(pathItems)) {
		pathItem := pathItems[path]
		if pathItem == nil {
			return nil, errPathItemNil
		}
		result = append(result, declaredPathItem{spec: s, path: path, pathItem: pathItem})
	}
	return result, nil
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
		return false, &DuplicateEndpointError{Method: method, Path1: other.path, Source1: other.spec.name, Path2: declared.path, Source2: declared.spec.name, Webhook: webhook}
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
func pathParameterNames(from, to string) PathParamsMap {
	if from == to {
		return nil
	}
	_, _, fromNames := normalizeTemplatedPath(from)
	_, _, toNames := normalizeTemplatedPath(to)
	names, _ := NewPathParamsMap(fromNames, toNames)
	maps.DeleteFunc(names, func(from, to string) bool { return from == to })
	return names
}

// renamePathParameters returns the parameters with each path parameter under
// its name in names, if it has one. It doesn't modify the parameters.
func renamePathParameters(parameters openapi3.Parameters, names PathParamsMap) openapi3.Parameters {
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
