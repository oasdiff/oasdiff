package diff

import (
	"cmp"

	"github.com/oasdiff/oasdiff/diff/internal/merge"
)

// PathParamsMap handles path param renaming
// for example:
// person/{personName} -> /person/{name}
// in such cases, PathParamsMap stores the param mapping:
// personName -> name
type PathParamsMap map[string]string

func NewPathParamsMap(pathParams1, pathParams2 []string) (PathParamsMap, bool) {
	return merge.NamesByPosition(pathParams1, pathParams2)
}

func (pathParamsMap PathParamsMap) find(pathParam1, pathParam2 string) bool {
	if len(pathParamsMap) == 0 {
		return pathParam1 == pathParam2
	}
	return pathParamsMap[pathParam1] == pathParam2
}

// withDeclaredNames returns the map for a pair of operations that are
// declared under other names than those of their paths. base and revision
// hold the declared name of each path parameter that an operation names
// differently, by its name in pathParamsMap.
func (pathParamsMap PathParamsMap) withDeclaredNames(base, revision PathParamsMap) PathParamsMap {
	if len(base) == 0 && len(revision) == 0 {
		return pathParamsMap
	}
	names := pathParamsMap
	if len(names) == 0 {
		// the two paths name their parameters alike
		names = PathParamsMap{}
		for name := range base {
			names[name] = name
		}
		for name := range revision {
			names[name] = name
		}
	}
	result := make(PathParamsMap, len(names))
	for name1, name2 := range names {
		result[cmp.Or(base[name1], name1)] = cmp.Or(revision[name2], name2)
	}
	return result
}

// inverse returns the map in the other direction: the names of the base, by
// those of the revision.
func (pathParamsMap PathParamsMap) inverse() PathParamsMap {
	result := make(PathParamsMap, len(pathParamsMap))
	for name1, name2 := range pathParamsMap {
		result[name2] = name1
	}
	return result
}
