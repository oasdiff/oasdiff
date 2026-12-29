package merge

import (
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

// copyPathItem returns a shallow copy of the path item.
// It copies the struct rather than listing the fields, so a field kin adds is
// carried over without a change here.
func copyPathItem(pathItem *openapi3.PathItem) *openapi3.PathItem {
	copied := *pathItem
	return &copied
}
