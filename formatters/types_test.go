package formatters_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/formatters"
	"github.com/stretchr/testify/require"
)

func TestTypes(t *testing.T) {
	require.Equal(t, formatters.GetSupportedFormats(), []string{"yaml", "json", "text", "markup", "markdown", "singleline", "html", "githubactions", "junit", "sarif"})
}

func TestTemplateData_GetVersionTitle(t *testing.T) {
	for _, tc := range []struct {
		name, base, revision, title string
	}{
		{"different versions", "1.2.3", "1.3.0", "1.2.3 vs. 1.3.0"},
		{"same version", "1.2.3", "1.2.3", "1.2.3"},
		{"no base version", "", "2.0", "n/a vs. 2.0"},
		{"no revision version", "2.0", "", "2.0 vs. n/a"},
		{"no versions", "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.title, formatters.TemplateData{BaseVersion: tc.base, RevisionVersion: tc.revision}.GetVersionTitle())
		})
	}
}
