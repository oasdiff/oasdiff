package utils_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/utils"
	"github.com/stretchr/testify/require"
)

func TestStringSetFromSlice(t *testing.T) {
	s := utils.StringSetFromSlice([]string{"a", "b", "c"})
	require.True(t, s.Contains("a"))
	require.True(t, s.Contains("b"))
	require.True(t, s.Contains("c"))
	require.False(t, s.Contains("d"))
	require.Equal(t, 3, len(s))
}

func TestStringSetFromSlice_Empty(t *testing.T) {
	require.Empty(t, utils.StringSetFromSlice([]string{}))
}

func TestStringSetFromSlice_Duplicates(t *testing.T) {
	s := utils.StringSetFromSlice([]string{"a", "a", "b"})
	require.Equal(t, 2, len(s))
}

func TestStringSet_Add(t *testing.T) {
	s := utils.StringSet{}
	s.Add("x")
	require.True(t, s.Contains("x"))
	require.False(t, s.Contains("y"))
}
