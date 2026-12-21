package validate

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A duplicated value is reported once even when it repeats more than twice;
// distinct duplicates are all reported.
func TestDuplicateEnumValues(t *testing.T) {
	require.ElementsMatch(t, []string{"red", "green"},
		duplicateEnumValues([]any{"red", "green", "red", "blue", "green", "red"}))
	require.Empty(t, duplicateEnumValues([]any{"red", "green", "blue"}))
	// "1" (string) and 1 (number) are distinct, not a duplicate.
	require.Empty(t, duplicateEnumValues([]any{"1", 1}))
}
