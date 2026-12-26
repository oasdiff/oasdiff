package diff_test

import (
	"fmt"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// The base declares GET and POST under one path. Each revision declares POST
// under a second path, which is the same endpoint. The diff shows what the
// second path declares differently, and nothing for the split itself.
func TestMerge_PathItemParametersOfAnEndpointSplitOverTwoPaths(t *testing.T) {
	const idParameter = `{name: id, in: path, required: true, schema: {type: string}}`
	spec := func(paths string) *openapi3.T {
		result, err := openapi3.NewLoader().LoadFromData(fmt.Appendf(nil, "openapi: 3.0.3\ninfo: {title: test, version: '1'}\npaths:\n%s", paths))
		require.NoError(t, err)
		return result
	}
	operations := func(names ...string) string {
		result := ""
		for _, name := range names {
			result += "    " + name + ":\n      responses: {'200': {description: ok}}\n"
		}
		return result
	}
	base := spec("  /pet/{id}:\n    parameters: [" + idParameter + "]\n" + operations("get", "post"))
	split := func(secondPathParameters string) *openapi3.T {
		return spec("  /pet/{id}:\n    parameters: [" + idParameter + "]\n" + operations("get") +
			"  /pet/{petId}:\n    parameters: [" + secondPathParameters + "]\n" + operations("post"))
	}

	t.Run("same parameters", func(t *testing.T) {
		d, err := diff.Get(diff.NewConfig(), base, split(`{name: petId, in: path, required: true, schema: {type: string}}`))
		require.NoError(t, err)
		require.Nil(t, d)
	})

	t.Run("a parameter that the first path lacks", func(t *testing.T) {
		d, err := diff.Get(diff.NewConfig(), base, split(`{name: petId, in: path, required: true, schema: {type: string}}, {name: X-Trace, in: header, schema: {type: string}}`))
		require.NoError(t, err)

		pathDiff := d.PathsDiff.Modified["/pet/{id}"]
		require.Nil(t, pathDiff.ParametersDiff)
		require.Len(t, pathDiff.OperationsDiff.Modified, 1)
		require.Equal(t, []string{"X-Trace"}, pathDiff.OperationsDiff.Modified["POST"].ParametersDiff.Added["header"])
		require.NotContains(t, pathDiff.OperationsDiff.Modified["POST"].ParametersDiff.Added, "path")
	})

	t.Run("a parameter declared differently", func(t *testing.T) {
		d, err := diff.Get(diff.NewConfig(), base, split(`{name: petId, in: path, required: true, schema: {type: integer}}`))
		require.NoError(t, err)

		pathDiff := d.PathsDiff.Modified["/pet/{id}"]
		require.Nil(t, pathDiff.ParametersDiff)
		require.Len(t, pathDiff.OperationsDiff.Modified, 1)
		require.Equal(t, []string{"id"}, pathDiff.OperationsDiff.Modified["POST"].ParametersDiff.Added["path"])
	})
}
