package diff_test

import (
	"io/fs"
	"path/filepath"
	"slices"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// sameSpecNotEmpty lists the specs under data whose diff with themselves is
// not empty, each with the reason.
var sameSpecNotEmpty = map[string]string{
	"../data/validate/cases/paths/duplicate-parameter/spec.yaml": "an operation declares a parameter twice, which is invalid, and the two are not matched with each other",
}

// A spec has no diff with itself. This holds for every spec under data,
// whatever it was written to test.
func TestDiff_SpecComparedWithItselfIsEmpty(t *testing.T) {
	load := func(file string) *openapi3.T {
		loader := openapi3.NewLoader()
		loader.IsExternalRefsAllowed = true
		spec, err := loader.LoadFromFile(file)
		if err != nil {
			return nil
		}
		return spec
	}

	compared := 0
	err := filepath.WalkDir("../data", func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		if !slices.Contains([]string{".yaml", ".yml", ".json"}, filepath.Ext(file)) || entry.Name() == "case.yaml" {
			return nil
		}
		base, revision := load(file), load(file)
		if base == nil || revision == nil || base.Paths == nil {
			return nil // not a spec that loads on its own
		}

		result, err := diff.Get(diff.NewConfig(), base, revision)
		if err != nil {
			return nil // not a spec that can be compared, such as one with a duplicate endpoint
		}
		compared++
		if reason, ok := sameSpecNotEmpty[filepath.ToSlash(file)]; ok {
			require.False(t, result.Empty(), "%s is listed as not empty (%s), and is empty", file, reason)
			return nil
		}
		require.True(t, result.Empty(), "the diff of %s with itself is not empty", file)
		return nil
	})
	require.NoError(t, err)
	require.Greater(t, compared, 1000)
}
