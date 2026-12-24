package formatters_test

import (
	"github.com/oasdiff/oasdiff/diff"
	"strings"
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/formatters"
	"github.com/stretchr/testify/require"
)

var yamlFormatter = formatters.YAMLFormatter{
	Localizer: MockLocalizer,
}

func TestYamlLookup(t *testing.T) {
	f, err := formatters.Lookup(string(formatters.FormatYAML), formatters.DefaultFormatterOpts())
	require.NoError(t, err)
	require.IsType(t, formatters.YAMLFormatter{}, f)
}

func TestYamlFormatter_RenderChangelog(t *testing.T) {
	testChanges := checker.Changes{
		checker.ComponentChange{
			Id:    "change_id",
			Level: checker.ERR,
		},
	}

	out, err := yamlFormatter.RenderChangelog(testChanges, formatters.NewRenderOpts())
	require.NoError(t, err)
	require.Equal(t, "- id: change_id\n  text: This is a breaking change.\n  level: 3\n  section: components\n  fingerprint: f8cd9af6b117\n", string(out))
}

func TestYamlFormatter_RenderChangelogWithWrapInObject(t *testing.T) {
	testChanges := checker.Changes{
		checker.ComponentChange{
			Id:    "change_id",
			Level: checker.ERR,
		},
	}

	out, err := yamlFormatter.RenderChangelog(testChanges, formatters.RenderOpts{WrapInObject: true})
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(string(out), "changes:"))
}

func TestYamlFormatter_RenderChecks(t *testing.T) {
	checks := formatters.Checks{
		{
			Id:          "change_id",
			Level:       "info",
			Direction:   "request",
			Area:        "schema",
			Kind:        "existence",
			Actions:     []string{"remove"},
			Effect:      "narrows",
			Description: "This is a breaking change.",
			Mitigation:  "Fix it.",
		},
	}

	out, err := yamlFormatter.RenderChecks(checks, formatters.NewRenderOpts())
	require.NoError(t, err)
	require.Equal(t, "- id: change_id\n  level: info\n  direction: request\n  area: schema\n  kind: existence\n  actions:\n    - remove\n  effect: narrows\n  description: This is a breaking change.\n  mitigation: Fix it.\n", string(out))
}

// An empty (nil) diff renders as the empty YAML mapping, for parity with
// the JSON formatter, rather than empty bytes.
func TestYamlFormatter_RenderDiff(t *testing.T) {
	out, err := yamlFormatter.RenderDiff(nil, formatters.NewRenderOpts())
	require.NoError(t, err)
	require.Equal(t, "{}", string(out))
}

// A diff without changes renders as a nil one does.
func TestYamlFormatter_RenderDiff_Empty(t *testing.T) {
	out, err := yamlFormatter.RenderDiff(&diff.Diff{SecurityContext: &diff.SecurityContext{}}, formatters.NewRenderOpts())
	require.NoError(t, err)
	require.Equal(t, "{}", string(out))
}

// A nil pointer-shaped value renders as the empty mapping, for parity with
// the JSON formatter, rather than empty bytes.
func TestYamlFormatter_RenderFlatten(t *testing.T) {
	out, err := yamlFormatter.RenderFlatten(nil, formatters.NewRenderOpts())
	require.NoError(t, err)
	require.Equal(t, "{}", string(out))
}

// A nil slice-shaped value renders as the empty sequence, not empty bytes.
func TestYamlFormatter_RenderValidate_Nil(t *testing.T) {
	out, err := yamlFormatter.RenderValidate(nil, formatters.NewRenderOpts())
	require.NoError(t, err)
	require.Equal(t, "[]", string(out))
}

func TestYamlFormatter_RenderSummary(t *testing.T) {
	out, err := yamlFormatter.RenderSummary(nil, formatters.NewRenderOpts())
	require.NoError(t, err)
	require.Equal(t, string(out), "diff: false\n")
}

func TestYamlFormatter_RenderChangelog_WithSources(t *testing.T) {
	testChanges := checker.Changes{
		checker.ApiChange{
			Id:        "change_id", // Use ID that MockLocalizer recognizes
			Level:     checker.ERR,
			Operation: "POST",
			Path:      "/api/test", // Need this to avoid nil pointer dereference
			CommonChange: checker.CommonChange{
				BaseSource:     &checker.Source{File: "base.yaml", Line: 10, Column: 5},
				RevisionSource: &checker.Source{File: "revision.yaml", Line: 12, Column: 7},
			},
		},
	}

	out, err := yamlFormatter.RenderChangelog(testChanges, formatters.NewRenderOpts())
	require.NoError(t, err)

	expected := `- id: change_id
  text: This is a breaking change.
  level: 3
  operation: POST
  path: /api/test
  section: paths
  baseSource:
    file: base.yaml
    line: 10
    column: 5
  revisionSource:
    file: revision.yaml
    line: 12
    column: 7
  fingerprint: f5b4600674e9
`
	require.Equal(t, expected, string(out))
}
