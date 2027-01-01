package merge

import (
	"cmp"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// PathParameterNames maps the names of the path parameters of one path to
// their names in another path of the same endpoint. For /org/{org}/pet/{id}
// and /org/{org}/pet/{petId} it is {"org": "org", "id": "petId"}: it holds
// every path parameter, also one that the two paths name alike.
//
// An empty map is of two paths that are the same.
//
// The two paths can be those of an endpoint in the base and in the revision,
// or two paths that one spec declares an endpoint under. Which two, and in
// which direction, is stated where a value is held.
type PathParameterNames map[string]string

// NewPathParameterNames maps each name in names1 to the name at the same
// position in names2. It reports false if the two do not hold the same number
// of names.
func NewPathParameterNames(names1, names2 []string) (PathParameterNames, bool) {
	if len(names1) != len(names2) {
		return nil, false
	}
	result := make(PathParameterNames, len(names1))
	for i, name := range names1 {
		result[name] = names2[i]
	}
	return result, true
}

// pathParameterNamesOf returns the names of the path from, mapped to those of
// the path to.
func pathParameterNamesOf(from, to string) PathParameterNames {
	if from == to {
		return nil
	}
	_, _, fromNames := NormalizeTemplatedPath(from)
	_, _, toNames := NormalizeTemplatedPath(to)
	names, _ := NewPathParameterNames(fromNames, toNames)
	return names
}

// Match reports whether name1 and name2 are names of the same path parameter:
// name1 in the first path and name2 in the second.
func (names PathParameterNames) Match(name1, name2 string) bool {
	if len(names) == 0 {
		return name1 == name2
	}
	return names[name1] == name2
}

// Inverse returns the map in the other direction: the names in the first
// path, by those in the second.
func (names PathParameterNames) Inverse() PathParameterNames {
	result := make(PathParameterNames, len(names))
	for name1, name2 := range names {
		result[name2] = name1
	}
	return result
}

// WithDeclaredNames returns the map for a pair of operations that are
// declared under other paths than the two of this map: the names that the
// base operation declares, mapped to those that the revision operation
// declares. base and revision are the DeclaredNames of the two operations.
func (names PathParameterNames) WithDeclaredNames(base, revision PathParameterNames) PathParameterNames {
	if len(base) == 0 && len(revision) == 0 {
		return names
	}
	if len(names) == 0 {
		// the two paths name their parameters alike
		names = PathParameterNames{}
		for name := range base {
			names[name] = name
		}
		for name := range revision {
			names[name] = name
		}
	}
	result := make(PathParameterNames, len(names))
	for name1, name2 := range names {
		result[cmp.Or(base[name1], name1)] = cmp.Or(revision[name2], name2)
	}
	return result
}

// apply returns a copy of the parameters with their path parameters under
// the names in the second path. A parameter that the map does not hold is
// returned as it is. The given list is not modified.
func (names PathParameterNames) apply(parameters openapi3.Parameters) openapi3.Parameters {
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
