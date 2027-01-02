package fingerprint_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oasdiff/oasdiff/internal/fingerprint"
)

// A fingerprint is stored by the tools that match items across runs, so the
// value for given inputs does not change.
func TestOf_ValuesAreFixed(t *testing.T) {
	require.Equal(t, "e700a32ebe5f", fingerprint.Of("request-property-removed", "GET", "/pets", []any{"name"}))
	require.Equal(t, "1ff27f448617", fingerprint.Of("duplicate-enum-value", "", "components", nil))
}

func TestOf_MapArgIsOrderIndependent(t *testing.T) {
	require.Equal(t, "40d37e34e358", fingerprint.Of("x", "POST", "/a", []any{map[string]int{"b": 2, "a": 1}, 3}))
	require.Equal(t, "40d37e34e358", fingerprint.Of("x", "POST", "/a", []any{map[string]int{"a": 1, "b": 2}, 3}))
}

func TestOf_EachInputCounts(t *testing.T) {
	base := fingerprint.Of("id", "GET", "/a", []any{"x"})
	require.Len(t, base, fingerprint.Length)
	require.NotEqual(t, base, fingerprint.Of("other", "GET", "/a", []any{"x"}))
	require.NotEqual(t, base, fingerprint.Of("id", "POST", "/a", []any{"x"}))
	require.NotEqual(t, base, fingerprint.Of("id", "GET", "/b", []any{"x"}))
	require.NotEqual(t, base, fingerprint.Of("id", "GET", "/a", []any{"y"}))
}
