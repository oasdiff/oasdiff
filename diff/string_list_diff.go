package diff

import "slices"

// StringsDiff describes the changes between a pair of lists of strings
type StringsDiff struct {
	Added   []string `json:"added,omitempty" yaml:"added,omitempty"`
	Deleted []string `json:"deleted,omitempty" yaml:"deleted,omitempty"`
}

func newStringsDiff() *StringsDiff {
	return &StringsDiff{
		Added:   []string{},
		Deleted: []string{},
	}
}

// Empty indicates whether a change was found in this element
func (stringsDiff *StringsDiff) Empty() bool {
	if stringsDiff == nil {
		return true
	}

	return len(stringsDiff.Added) == 0 &&
		len(stringsDiff.Deleted) == 0
}

// Reverse returns the diff with base and revision swapped (Added<->Deleted).
// A nil diff has no direction to reverse and is returned nil.
func (stringsDiff *StringsDiff) Reverse() *StringsDiff {
	if stringsDiff == nil {
		return nil
	}

	return &StringsDiff{
		Added:   stringsDiff.Deleted,
		Deleted: stringsDiff.Added,
	}
}

func getStringsDiff(strings1, strings2 []string) *StringsDiff {
	diff := getStringsDiffInternal(strings1, strings2)

	if diff.Empty() {
		return nil
	}

	return diff
}

func getStringsDiffInternal(strings1, strings2 []string) *StringsDiff {
	result := newStringsDiff()

	result.Added = stringsMissingFrom(strings2, strings1)
	result.Deleted = stringsMissingFrom(strings1, strings2)

	return result
}

// stringsMissingFrom returns the strings of list that are not in other,
// sorted, each once.
func stringsMissingFrom(list, other []string) []string {
	var result []string
	for _, s := range list {
		if !slices.Contains(other, s) {
			result = append(result, s)
		}
	}
	slices.Sort(result)
	return slices.Compact(result)
}
