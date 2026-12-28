package diff_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// The base declares GET and POST under one path. Each revision declares POST
// under a second path, which is the same endpoint. The diff shows what the
// second path declares differently, and nothing for the split itself.
func TestMerge_PathItemParametersOfAnEndpointSplitOverTwoPaths(t *testing.T) {
	caseDiff := func(t *testing.T, name string) *diff.Diff {
		dir := "../data/cases/parameters/" + name + "/"
		base, err := openapi3.NewLoader().LoadFromFile(dir + "base.yaml")
		require.NoError(t, err)
		revision, err := openapi3.NewLoader().LoadFromFile(dir + "revision.yaml")
		require.NoError(t, err)
		result, err := diff.Get(diff.NewConfig(), base, revision)
		require.NoError(t, err)
		return result
	}

	t.Run("same parameters", func(t *testing.T) {
		require.Nil(t, caseDiff(t, "endpoint-split-over-two-paths"))
	})

	t.Run("a parameter that the first path lacks", func(t *testing.T) {
		pathDiff := caseDiff(t, "endpoint-split-over-two-paths-parameter-added").PathsDiff.Modified["/pet/{id}"]
		require.Nil(t, pathDiff.ParametersDiff)
		require.Len(t, pathDiff.OperationsDiff.Modified, 1)
		require.Equal(t, []string{"X-Trace"}, pathDiff.OperationsDiff.Modified["POST"].ParametersDiff.Added["header"])
		require.NotContains(t, pathDiff.OperationsDiff.Modified["POST"].ParametersDiff.Added, "path")
	})

	t.Run("a parameter declared differently", func(t *testing.T) {
		pathDiff := caseDiff(t, "endpoint-split-over-two-paths-parameter-type-changed").PathsDiff.Modified["/pet/{id}"]
		require.Nil(t, pathDiff.ParametersDiff)
		require.Len(t, pathDiff.OperationsDiff.Modified, 1)
		require.Equal(t, []string{"id"}, pathDiff.OperationsDiff.Modified["POST"].ParametersDiff.Added["path"])
	})
}
