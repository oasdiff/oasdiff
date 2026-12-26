package diff

import (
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

// pathKey returns the key under which mergedPaths matches path: the path
// itself, or, when path parameter names are ignored, the path without them.
func pathKey(path string, includePathParams bool) string {
	if includePathParams {
		return path
	}
	normalized, _, _ := normalizeTemplatedPath(path)
	return normalized
}

func mergedPaths(specs []namedSpec, includePathParams bool) (*openapi3.Paths, specOf, error) {
	pathItems, specOf, err := mergePathItems(specs, false, func(path string) string { return pathKey(path, includePathParams) })
	if err != nil {
		return nil, nil, err
	}
	result := openapi3.NewPaths()
	for path, pathItem := range pathItems {
		result.Set(path, pathItem)
	}
	return result, specOf, nil
}

// mergedWebhooks merges the webhooks of the specs by name, as mergedPaths merges paths.
func mergedWebhooks(specs []namedSpec) (map[string]*openapi3.PathItem, specOf, error) {
	return mergePathItems(specs, true, func(name string) string { return name })
}

// mergePathItems merges the path items of the specs: those of their webhooks, or of their paths.
// Path items whose names have the same keyOf are merged into one, under the first name seen.
// An operation declared in more than one of them is taken from the one with the latest x-since-date.
// It also returns the spec that each operation of the merged path items is declared in.
func mergePathItems(specs []namedSpec, webhook bool, keyOf func(string) string) (map[string]*openapi3.PathItem, specOf, error) {
	result := map[string]*openapi3.PathItem{}
	// Matching each name against result by its key would scan every name
	// added so far, which is quadratic in the number of names.
	byKey := map[string]*openapi3.PathItem{}
	// the path item that each merged path item is a copy of
	hosts := map[*openapi3.PathItem]declaredPathItem{}
	declaredIn := map[*openapi3.Operation]declaredPathItem{}
	for _, s := range specs {
		pathItems, err := declaredPathItems(s, webhook)
		if err != nil {
			return nil, nil, err
		}
		for _, declared := range pathItems {
			key := keyOf(declared.path)
			merged := byKey[key]
			if merged == nil {
				merged = copyPathItem(declared.pathItem)
				result[declared.path] = merged
				byKey[key] = merged
				hosts[merged] = declared
				for _, operation := range declared.pathItem.Operations() {
					declaredIn[operation] = declared
				}
				continue
			}
			if err := mergeOperations(merged, declared, declaredIn, webhook); err != nil {
				return nil, nil, err
			}
		}
	}

	specOf := specOf{}
	for _, merged := range result {
		for _, operation := range relocateOperations(merged, hosts[merged], declaredIn) {
			specOf[operation] = declaredIn[operation].spec.spec
		}
	}
	return result, specOf, nil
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

// mergeOperations adds the operations of a declared path item to a merged path item.
// An operation that merged already has is replaced if the declared one has a later x-since-date.
// declaredIn is updated with the operations that are added.
func mergeOperations(merged *openapi3.PathItem, declared declaredPathItem, declaredIn map[*openapi3.Operation]declaredPathItem, webhook bool) error {
	operations := declared.pathItem.Operations()
	for _, method := range slices.Sorted(maps.Keys(operations)) {
		operation := operations[method]
		if current := merged.GetOperation(method); current != nil {
			later, err := declaredLater(method, declared, operation, declaredIn[current], current, webhook)
			if err != nil {
				return err
			}
			if !later {
				continue
			}
		}
		merged.SetOperation(method, operation)
		declaredIn[operation] = declared
	}
	return nil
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
// item's parameters and under that path. It is replaced by a copy that
// carries those parameters, with its path parameters named as in the path of
// host, as a renamed path parameter is matched in a comparison of two paths.
// The parameters of host then move into its own operations, so that they
// don't apply to the operations taken from other path items.
func relocateOperations(merged *openapi3.PathItem, host declaredPathItem, declaredIn map[*openapi3.Operation]declaredPathItem) []*openapi3.Operation {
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
			relocated := *operation
			relocated.Parameters = parameters
			operation = &relocated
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

// copyPathItem returns a shallow copy of the path item.
// It copies the struct rather than listing the fields, so a field kin adds is
// carried over without a change here.
func copyPathItem(pathItem *openapi3.PathItem) *openapi3.PathItem {
	copied := *pathItem
	return &copied
}
