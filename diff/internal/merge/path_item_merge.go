package merge

import (
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/flatten/commonparams"
)

// pathItemMerge is a merge of path items in progress.
type pathItemMerge struct {
	webhook bool
	keyOf   func(string) string

	pathItems map[string]*openapi3.PathItem // the merged path items, each under the first of its names
	// The merged path items by key, to find the one that a declared path
	// item belongs to in one lookup. Finding it in pathItems would compute
	// the key of every name added so far, for each path item that is added.
	byKey map[string]*openapi3.PathItem
	// the first path item declared for each merged path item, which it is a copy of
	firstDeclared map[*openapi3.PathItem]declaredPathItem
	declaredIn    map[*openapi3.Operation]declaredPathItem // the path item that each operation is declared in
	// the parameters that each operation holds from the path item it is declared in
	fromPathItem map[*openapi3.Operation]openapi3.Parameters
}

func newPathItemMerge(webhook bool, keyOf func(string) string) *pathItemMerge {
	return &pathItemMerge{
		webhook:       webhook,
		keyOf:         keyOf,
		pathItems:     map[string]*openapi3.PathItem{},
		byKey:         map[string]*openapi3.PathItem{},
		firstDeclared: map[*openapi3.PathItem]declaredPathItem{},
		declaredIn:    map[*openapi3.Operation]declaredPathItem{},
		fromPathItem:  map[*openapi3.Operation]openapi3.Parameters{},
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
	merge.firstDeclared[merged] = declared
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
			later, err := merge.declaredLater(method, declared, operation, current)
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

// declaredLater reports whether an operation has a later x-since-date than
// otherOperation, a declaration of the same endpoint that the merge holds. Two declarations with the same
// date are an error, since neither can be chosen.
func (merge *pathItemMerge) declaredLater(method string, declared declaredPathItem, operation, otherOperation *openapi3.Operation) (bool, error) {
	other := merge.declaredIn[otherOperation]
	otherSince, err := other.sinceDate(method, otherOperation, merge.webhook)
	if err != nil {
		return false, err
	}
	since, err := declared.sinceDate(method, operation, merge.webhook)
	if err != nil {
		return false, err
	}
	if since == otherSince {
		return false, &DuplicateEndpointError{Method: method, Path1: other.path, Source1: other.spec.Name, Path2: declared.path, Source2: declared.spec.Name, Webhook: merge.webhook}
	}
	return since.After(otherSince), nil
}

// relocateParameters fixes the parameters of a merged path item and of its
// operations, and returns the operations.
//
// The problem: the merged path item is a copy of the first path item declared
// for the endpoint, so it holds that one's parameters. An operation that was
// added from another path item would get them, in place of the parameters of
// the path item it is declared in.
//
// What it does:
//   - The merged path item keeps the parameters that all the path items of
//     its operations declare, by location and name. A path parameter counts
//     as the same in two paths if it is at the same position.
//   - Each operation gets, as its own, the parameters of the path item it is
//     declared in that the merged path item does not hold as they are. They
//     keep the names they are declared with.
//
// For example, GET is declared under /pet/{id}, with the parameter id, and
// POST under /pet/{petId}, with petId and the header X-Trace. The merged path
// item, /pet/{id}, keeps id. POST gets petId and X-Trace.
func (merge *pathItemMerge) relocateParameters(merged *openapi3.PathItem) []*openapi3.Operation {
	operations := merged.Operations()
	shared := merge.sharedParameters(merged)

	result := make([]*openapi3.Operation, 0, len(operations))
	for method, operation := range operations {
		declared := merge.declaredIn[operation]
		if own := withoutShared(declared.pathItem.Parameters, shared); len(own) > 0 {
			relocated := *operation
			relocated.Parameters = commonparams.Merge(own, operation.Parameters)
			// Merge returns the parameters of the operation, followed by
			// those of own that the operation does not override.
			fromPathItem := relocated.Parameters[len(operation.Parameters):]
			operation = &relocated
			merged.SetOperation(method, operation)
			merge.declaredIn[operation] = declared
			merge.fromPathItem[operation] = fromPathItem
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
// name. Their path parameters are named as in the path of the first path
// item declared for the endpoint, which merged is a copy of.
func (merge *pathItemMerge) sharedParameters(merged *openapi3.PathItem) openapi3.Parameters {
	operations := merged.Operations()
	first := merge.firstDeclared[merged]

	// in the order of their methods, so that the result is the same on every run
	pathItems := []declaredPathItem{}
	for _, method := range slices.Sorted(maps.Keys(operations)) {
		declared := merge.declaredIn[operations[method]]
		if !slices.ContainsFunc(pathItems, func(other declaredPathItem) bool { return other.pathItem == declared.pathItem }) {
			pathItems = append(pathItems, declared)
		}
	}
	if len(pathItems) == 0 {
		return first.pathItem.Parameters
	}

	// The parameters are taken from first when one of its operations is left,
	// so that a path item with nothing to relocate is kept as it is.
	source := pathItems[0]
	if i := slices.IndexFunc(pathItems, func(other declaredPathItem) bool { return other.pathItem == first.pathItem }); i >= 0 {
		source = pathItems[i]
	}

	result := source.parametersNamedAs(first)
	for _, other := range pathItems {
		if other.pathItem == source.pathItem {
			continue
		}
		others := other.parametersNamedAs(first)
		result = slices.DeleteFunc(slices.Clone(result), func(parameter *openapi3.ParameterRef) bool {
			return !slices.ContainsFunc(others, func(other *openapi3.ParameterRef) bool { return sameLocationAndName(parameter, other) })
		})
	}
	return result
}

// relocate gives each operation of the merged path items the parameters of
// the path item it is declared in, and returns what the merge records about
// each operation.
func (merge *pathItemMerge) relocate() Operations {
	result := Operations{}
	for _, merged := range merge.pathItems {
		first := merge.firstDeclared[merged]
		for _, operation := range merge.relocateParameters(merged) {
			declared := merge.declaredIn[operation]
			result[operation] = Operation{
				Spec:             declared.spec.Spec,
				InheritsSecurity: operation.Security == nil,
				DeclaredNames:    pathParameterNames(first.path, declared.path),
				FromPathItem:     merge.fromPathItem[operation],
			}
		}
	}
	return result
}
