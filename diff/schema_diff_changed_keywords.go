package diff

import "reflect"

// changedKeywords returns the number of keywords that differ between the two
// schemas of the diff, counting each property that was added, removed or
// modified as one. It says how far apart two schemas are, to tell an edited
// schema from a different one.
func (diff *SchemaDiff) changedKeywords() int {
	if diff == nil {
		return 0
	}

	// the schema objects and their names are context rather than a change
	changes := *diff
	changes.Base, changes.Revision, changes.BaseComponent, changes.RevisionComponent = nil, nil, "", ""

	result := 0
	for _, field := range reflect.ValueOf(changes).Fields() {
		if !field.IsZero() {
			result++
		}
	}
	if properties := diff.PropertiesDiff; properties != nil {
		// counted once above, as a keyword
		result += len(properties.Added) + len(properties.Deleted) + len(properties.Modified) - 1
	}
	return result
}
