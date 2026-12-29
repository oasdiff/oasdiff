package merge

import (
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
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
}

func newPathItemMerge(webhook bool, keyOf func(string) string) *pathItemMerge {
	return &pathItemMerge{
		webhook:       webhook,
		keyOf:         keyOf,
		pathItems:     map[string]*openapi3.PathItem{},
		byKey:         map[string]*openapi3.PathItem{},
		firstDeclared: map[*openapi3.PathItem]declaredPathItem{},
		declaredIn:    map[*openapi3.Operation]declaredPathItem{},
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
func (merge *pathItemMerge) relocate() Operations {
	result := Operations{}
	for _, merged := range merge.pathItems {
		first := merge.firstDeclared[merged]
		for _, operation := range relocateOperations(merged, first, merge.declaredIn) {
			declared := merge.declaredIn[operation]
			result[operation] = Operation{
				Spec:             declared.spec.Spec,
				InheritsSecurity: operation.Security == nil,
				DeclaredNames:    pathParameterNames(first.path, declared.path),
			}
		}
	}
	return result
}
