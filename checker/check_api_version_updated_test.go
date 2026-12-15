package checker_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

const versionSpec = "../data/checker/request_property_became_required_base.yaml"

// versionChanges compares a pair of specs that differ only in info.version.
// Each spec gets its own loader, as the loader holds the state of one decode.
func versionChanges(t *testing.T, baseVersion, revisionVersion string, newLoaders ...func() *openapi3.Loader) checker.Changes {
	t.Helper()

	newLoader := openapi3.NewLoader
	if len(newLoaders) > 0 {
		newLoader = newLoaders[0]
	}

	s1, err := open(versionSpec, newLoader())
	require.NoError(t, err)
	s2, err := open(versionSpec, newLoader())
	require.NoError(t, err)

	s1.Spec.Info.Version = baseVersion
	s2.Spec.Info.Version = revisionVersion

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)

	return checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, osm, checker.INFO)
}

// Any change to info.version is reported, whether or not anything breaking
// came with it, and whatever the versioning scheme is.
func TestAPIVersionChanged(t *testing.T) {
	for _, versions := range [][2]string{
		{"1.0.0", "2.0.0"},
		{"1.0.0", "1.0.1"},
		{"2.0.0", "1.0.0"},
		{"2026-01-01", "2026-06-01"},
		{"v1", "v2"},
	} {
		changes := versionChanges(t, versions[0], versions[1])
		change := requireChange(t, changes, checker.APIVersionChangedId)
		require.Equal(t, checker.INFO, change.GetLevel())
		require.Equal(t, "info", change.GetSection())
		require.Equal(t, []any{versions[0], versions[1]}, change.GetArgs())
		require.Equal(t,
			"the API version changed from `"+versions[0]+"` to `"+versions[1]+"`",
			change.GetUncolorizedText(checker.NewDefaultLocalizer()))
	}
}
