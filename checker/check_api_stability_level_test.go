package checker_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// -------------------------------------------------------
// Endpoint-level stability change tests
// -------------------------------------------------------

// an x-stability-level value is reported quoted, so that a value which is empty
// or space-padded is visible, and the valid levels come from the constants
func TestStabilityLevel_InvalidValueIsQuoted(t *testing.T) {
	for _, test := range []struct {
		value any
		want  string
	}{
		{value: "ga", want: `"ga"`},
		{value: "", want: `""`},
		{value: " beta", want: `" beta"`},
		{value: 1, want: "1"},
	} {
		s1, err := open(stabilityFile("base-endpoint-stable.yaml"))
		require.NoError(t, err)
		s2, err := open(stabilityFile("base-endpoint-stable.yaml"))
		require.NoError(t, err)
		s2.Spec.Paths.Value("/test").Get.Extensions[diff.XStabilityLevelExtension] = test.value

		d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
		require.NoError(t, err)
		errs := checker.CheckBackwardCompatibility(allChecksConfig(), d, osm)
		change := requireChange(t, errs, checker.APIInvalidStabilityLevelId)
		require.Contains(t, change.GetUncolorizedText(checker.NewDefaultLocalizer()), "stability level `"+test.want+"` is not one of")
	}
}

var stabilityFile = dataFileFn("stability")
