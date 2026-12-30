package diff_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// caseDiff returns the diff of the two specs of a case.
func caseDiff(t *testing.T, name string) *diff.Diff {
	dir := "../data/cases/" + name + "/"
	base, err := openapi3.NewLoader().LoadFromFile(dir + "base.yaml")
	require.NoError(t, err)
	revision, err := openapi3.NewLoader().LoadFromFile(dir + "revision.yaml")
	require.NoError(t, err)
	result, err := diff.Get(diff.NewConfig(), base, revision)
	require.NoError(t, err)
	return result
}

// The revision declares the endpoint a second time, under another name of
// its path parameter, and that declaration is the one compared. The diff
// shows the other name as a change of the parameter.
func TestMerge_OperationDeclaredUnderAnotherNameOfItsPathParameter(t *testing.T) {
	parameters := caseDiff(t, "since-date/later-declaration-in-one-spec").PathsDiff.Modified["/a/{x}"].OperationsDiff.Modified["GET"].ParametersDiff
	require.Empty(t, parameters.Added)
	require.Empty(t, parameters.Deleted)
	require.Equal(t, &diff.ValueDiff{From: "x", To: "y"}, parameters.Modified["path"]["x"].NameDiff)
}

// The base declares GET and POST under one path. Each revision declares POST
// under a second path, which is the same endpoint and names the path
// parameter differently. The diff shows what the second path declares
// differently, under POST only: the other name is a change of the parameter.
func TestMerge_PathLevelParametersOfAnEndpointSplitOverTwoPaths(t *testing.T) {

	renamed := &diff.ValueDiff{From: "id", To: "petId"}

	t.Run("same parameters", func(t *testing.T) {
		pathDiff := caseDiff(t, "parameters/endpoint-split-over-two-paths").PathsDiff.Modified["/pet/{id}"]
		require.Nil(t, pathDiff.ParametersDiff)
		require.Len(t, pathDiff.OperationsDiff.Modified, 1)
		parameters := pathDiff.OperationsDiff.Modified["POST"].ParametersDiff
		require.Empty(t, parameters.Added)
		require.Empty(t, parameters.Deleted)
		require.Equal(t, renamed, parameters.Modified["path"]["id"].NameDiff)
		require.Nil(t, parameters.Modified["path"]["id"].SchemaDiff)
	})

	t.Run("a parameter that the first path lacks", func(t *testing.T) {
		pathDiff := caseDiff(t, "parameters/endpoint-split-over-two-paths-parameter-added").PathsDiff.Modified["/pet/{id}"]
		require.Nil(t, pathDiff.ParametersDiff)
		require.Len(t, pathDiff.OperationsDiff.Modified, 1)
		parameters := pathDiff.OperationsDiff.Modified["POST"].ParametersDiff
		require.Equal(t, diff.ParamNamesByLocation{"header": {"X-Trace"}}, parameters.Added)
		require.Empty(t, parameters.Deleted)
		require.Equal(t, renamed, parameters.Modified["path"]["id"].NameDiff)
	})

	t.Run("a parameter declared differently", func(t *testing.T) {
		pathDiff := caseDiff(t, "parameters/endpoint-split-over-two-paths-parameter-type-changed").PathsDiff.Modified["/pet/{id}"]
		require.Nil(t, pathDiff.ParametersDiff)
		require.Len(t, pathDiff.OperationsDiff.Modified, 1)
		parameters := pathDiff.OperationsDiff.Modified["POST"].ParametersDiff
		require.Empty(t, parameters.Added)
		require.Empty(t, parameters.Deleted)
		require.Equal(t, renamed, parameters.Modified["path"]["id"].NameDiff)
		require.NotNil(t, parameters.Modified["path"]["id"].SchemaDiff)
	})
}

// Both specs declare the endpoint under the same two paths, which name one
// path parameter differently and the other alike. Nothing changed.
func TestMerge_EndpointSplitOverTheSameTwoPathsOnBothSides(t *testing.T) {
	require.True(t, caseDiff(t, "parameters/endpoint-split-over-two-paths-on-both-sides").Empty())
}
