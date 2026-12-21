package utils

// StringSet is a set of string values
type StringSet map[string]struct{}

// StringSetFromSlice creates a StringSet from a string slice
func StringSetFromSlice(list []string) StringSet {
	result := make(StringSet, len(list))
	for _, s := range list {
		result[s] = struct{}{}
	}
	return result
}

func (stringSet StringSet) Add(s string) {
	stringSet[s] = struct{}{}
}

func (stringSet StringSet) Contains(s string) bool {
	_, ok := stringSet[s]
	return ok
}
