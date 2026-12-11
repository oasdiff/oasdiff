package bound_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

func TestIncreasedAndDecreased(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		from, to             any
		increased, decreased bool
	}{
		{"uint up", uint64(1), uint64(2), true, false},
		{"uint down", uint64(2), uint64(1), false, true},
		{"float up", 1.5, 2.5, true, false},
		{"float down", 2.5, 1.5, false, true},
		{"equal", uint64(1), uint64(1), false, false},
		{"mixed kinds", uint64(1), 2.5, false, false},
		{"set from nothing", nil, 2.5, false, false},
	} {
		d := &diff.ValueDiff{From: tc.from, To: tc.to}
		require.Equal(t, tc.increased, bound.Increased(d), tc.name)
		require.Equal(t, tc.decreased, bound.Decreased(d), tc.name)
	}
}

func TestUintSetAndUnset(t *testing.T) {
	set := &diff.ValueDiff{From: uint64(0), To: uint64(3)}
	unset := &diff.ValueDiff{From: uint64(3), To: uint64(0)}
	changed := &diff.ValueDiff{From: uint64(3), To: uint64(5)}

	require.True(t, bound.UintSet(set))
	require.False(t, bound.UintUnset(set))
	require.True(t, bound.UintUnset(unset))
	require.False(t, bound.UintSet(unset))
	require.False(t, bound.UintSet(changed))
	require.False(t, bound.UintUnset(changed))
	require.False(t, bound.UintSet(nil))
	require.False(t, bound.UintUnset(nil))
}
