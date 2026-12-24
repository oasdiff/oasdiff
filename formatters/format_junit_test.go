package formatters_test

import (
	"encoding/xml"
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/formatters"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var jUnitFormatter = formatters.JUnitFormatter{
	Localizer: MockLocalizer,
}

func TestJUnitLineLookup(t *testing.T) {
	f, err := formatters.Lookup(string(formatters.FormatJUnit), formatters.DefaultFormatterOpts())
	require.NoError(t, err)
	require.IsType(t, formatters.JUnitFormatter{}, f)
}

func TestJUnitFormatter_RenderChangelog_Success(t *testing.T) {
	testChanges := checker.Changes{}

	// check output
	output, err := jUnitFormatter.RenderChangelog(testChanges, formatters.NewRenderOpts())
	assert.NoError(t, err)
	expectedOutput := `<?xml version="1.0" encoding="UTF-8"?>
<testsuites>
  <testsuite package="com.oasdiff" time="0" tests="0" errors="0" failures="0" name="OASDiff">
    <testcase name="no breaking changes detected" classname="OASDiff" time="0"></testcase>
  </testsuite>
</testsuites>`
	assert.Equal(t, expectedOutput, string(output))
}

// The text of a change quotes the specs, so it can hold characters that are
// markup in XML, and a NUL, which XML can't hold at all.
func TestJUnitFormatter_RenderChangelog_EscapesText(t *testing.T) {
	f, err := formatters.Lookup(string(formatters.FormatJUnit), formatters.DefaultFormatterOpts())
	require.NoError(t, err)

	render := func(pattern string) string {
		output, err := f.RenderChangelog(checker.Changes{
			checker.ApiChange{
				Id:    checker.RequestPropertyPatternAddedId,
				Level: checker.WARN,
				Args:  []any{pattern, "name"},
			},
		}, formatters.NewRenderOpts())
		require.NoError(t, err)

		var suites struct {
			Text string `xml:"testsuite>testcase>failure"`
		}
		require.NoError(t, xml.Unmarshal(output, &suites))
		return suites.Text
	}

	require.Equal(t, "added the pattern `^[^<>&]+$` to the request property `name`", render("^[^<>&]+$"))
	require.Equal(t, "added the pattern `^[^\uFFFD]+$` to the request property `name`", render("^[^\x00]+$"))
}

func TestJUnitFormatter_NotImplemented(t *testing.T) {

	var err error
	_, err = jUnitFormatter.RenderDiff(nil, formatters.NewRenderOpts())
	assert.Error(t, err)

	_, err = jUnitFormatter.RenderSummary(nil, formatters.NewRenderOpts())
	assert.Error(t, err)

	_, err = jUnitFormatter.RenderChecks(nil, formatters.NewRenderOpts())
	assert.Error(t, err)

	_, err = jUnitFormatter.RenderFlatten(nil, formatters.NewRenderOpts())
	assert.Error(t, err)
}
