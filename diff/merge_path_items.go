package diff

import (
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
		specItems := s.spec.Paths.Map()
		if webhook {
			specItems = s.spec.Webhooks
		}
		// sorted, so a duplicate is reported the same way on every run
		for _, path := range slices.Sorted(maps.Keys(specItems)) {
			pathItem := specItems[path]
			if pathItem == nil {
				return nil, nil, errPathItemNil
			}
			declared := declaredPathItem{spec: s, path: path, pathItem: pathItem}

			key := keyOf(path)
			p := byKey[key]
			if p == nil {
				p = copyPathItem(pathItem)
				result[path] = p
				byKey[key] = p
				hosts[p] = declared
				for _, opItem := range pathItem.Operations() {
					declaredIn[opItem] = declared
				}
				continue
			}

			operations := pathItem.Operations()
			for _, op := range slices.Sorted(maps.Keys(operations)) {
				opItem := operations[op]
				oldOperation := p.GetOperation(op)
				if oldOperation == nil {
					p.SetOperation(op, opItem)
					declaredIn[opItem] = declared
					continue
				}

				old := declaredIn[oldOperation]
				oldSince, err := sinceDateFrom(*old.pathItem, *oldOperation)
				if err != nil {
					return nil, nil, invalidSinceDateError(old.spec.name, op, getPathPrefix(webhook)+old.path, err)
				}
				newSince, err := sinceDateFrom(*pathItem, *opItem)
				if err != nil {
					return nil, nil, invalidSinceDateError(s.name, op, getPathPrefix(webhook)+path, err)
				}
				if newSince.After(oldSince) {
					p.SetOperation(op, opItem)
					declaredIn[opItem] = declared
				}

				if newSince == oldSince {
					return nil, nil, &DuplicateEndpointError{Method: op, Path1: old.path, Source1: old.spec.name, Path2: path, Source2: s.name, Webhook: webhook}
				}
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
