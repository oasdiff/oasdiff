package merge

import "strings"

/*
NormalizeTemplatedPath converts a path to its normalized form, without parameter names

For example:
/person/{personName} -> /person/{}

Return values:
1. The normalized path
2. Number of params
3. List of param names

This implementation is based on Paths.normalizeTemplatedPath in openapi3
*/
func NormalizeTemplatedPath(path string) (string, uint, []string) {
	if strings.IndexByte(path, '{') < 0 {
		return path, 0, nil
	}

	var buffTpl strings.Builder
	buffTpl.Grow(len(path))

	var (
		cc         rune
		count      uint
		isVariable bool
		vars       = []string{}
		buffVar    strings.Builder
	)
	for i, c := range path {
		if isVariable {
			if c == '}' {
				// End path variable
				isVariable = false

				vars = append(vars, buffVar.String())
				buffVar = strings.Builder{}

				// First append possible '*' before this character
				// The character '}' will be appended
				if i > 0 && cc == '*' {
					buffTpl.WriteRune(cc)
				}
			} else {
				buffVar.WriteRune(c)
				continue
			}

		} else if c == '{' {
			// Begin path variable
			isVariable = true

			// The character '{' will be appended
			count++
		}

		// Append the character
		buffTpl.WriteRune(c)
		cc = c
	}
	return buffTpl.String(), count, vars
}

// NamesByPosition returns the name in names2 of each name in names1, by its
// position. It reports false if the two do not hold the same number of names.
func NamesByPosition(names1, names2 []string) (map[string]string, bool) {
	if len(names1) != len(names2) {
		return nil, false
	}
	result := make(map[string]string, len(names1))
	for i, name := range names1 {
		result[name] = names2[i]
	}
	return result, true
}

// pathParameterNames maps each path parameter name in the path from to the
// name at the same position in the path to. For /org/{org}/pet/{id} and
// /org/{org}/pet/{petId} it returns {"org": "org", "id": "petId"}. It returns
// nil if the two paths are equal.
func pathParameterNames(from, to string) map[string]string {
	if from == to {
		return nil
	}
	_, _, fromNames := NormalizeTemplatedPath(from)
	_, _, toNames := NormalizeTemplatedPath(to)
	names, _ := NamesByPosition(fromNames, toNames)
	return names
}
