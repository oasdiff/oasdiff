// Package testcases runs tests that are written as data: a directory per
// case, holding the specs of the case and a case.yaml with what oasdiff
// reports for them.
package testcases

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

// caseFile is the file of a case that holds its description and the expected
// result.
const caseFile = "case.yaml"

// Run runs test as a subtest for every case under root, named after the
// directory of the case. The cases are the directories two levels down,
// <group>/<case>, that hold the file spec. They are found by their spec, so
// that a case with no case.yaml fails and is not passed over.
func Run(t *testing.T, root, spec string, test func(t *testing.T, dir string)) {
	t.Helper()

	specs, err := filepath.Glob(filepath.Join(root, "*", "*", spec))
	require.NoError(t, err)
	require.NotEmpty(t, specs, "no cases found under %s", root)

	for _, file := range specs {
		dir := filepath.Dir(file)
		name, err := filepath.Rel(root, dir)
		require.NoError(t, err)
		t.Run(filepath.ToSlash(name), func(t *testing.T) { test(t, dir) })
	}
}

// Updating reports whether the run writes the expected results instead of
// checking them.
func Updating() bool {
	return os.Getenv("UPDATE_CASES") != ""
}

// Read returns the case.yaml of the case in dir. A field that T does not have
// is an error.
func Read[T any](t *testing.T, dir string) T {
	t.Helper()

	file := filepath.Join(dir, caseFile)
	data, err := os.ReadFile(file)
	require.NoError(t, err)

	var result T
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	require.NoError(t, decoder.Decode(&result), file)
	return result
}

// Write writes c as the case.yaml of the case in dir.
func Write(t *testing.T, dir string, c any) {
	t.Helper()

	data, err := yaml.Marshal(c)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, caseFile), data, 0o644))
}
