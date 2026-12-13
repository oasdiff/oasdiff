package object

import (
	"strings"

	"github.com/oasdiff/oasdiff/diff"
)

// DependentRequiredChange returns a human-readable description
// of the changes to a dependentRequired entry's value list.
func DependentRequiredChange(stringsDiff *diff.StringsDiff) string {
	parts := make([]string, 0, 2)
	if len(stringsDiff.Added) > 0 {
		parts = append(parts, strings.Join(stringsDiff.Added, ", ")+" added")
	}
	if len(stringsDiff.Deleted) > 0 {
		parts = append(parts, strings.Join(stringsDiff.Deleted, ", ")+" removed")
	}
	return strings.Join(parts, ", ")
}
