package checker_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/stretchr/testify/require"
)

func TestChangeDetailsUseTheReportLanguageAndFormat(t *testing.T) {
	es := checker.NewLocalizer("es")
	marked := func(arg string) string { return "<" + arg + ">" }
	for _, tc := range []struct {
		name, id, want string
	}{
		{"deprecation/parameter-deprecated-message-includes-sunset-and-stability", checker.RequestParameterDeprecatedId, "(fecha de expiración: <9999-08-10>, estabilidad: <beta>)"},
		{"deprecation/request-property-deprecated-streamed-item-multi-media-type", checker.RequestPropertyDeprecatedId, "(estabilidad: <beta>) (tipo de media: <application/json-seq>) (esquema de ítem)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := caseDiff(t, casesDir+"/"+tc.name, caseOptions{}, nil)
			changes := checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, checker.INFO)
			change := requireChange(t, changes, tc.id)
			require.Contains(t, change.Text(es, marked), tc.want)
		})
	}
}

func TestIgnoreUnquotedDetails(t *testing.T) {
	d := caseDiff(t, casesDir+"/deprecation/request-property-deprecated-streamed-item-multi-media-type", caseOptions{}, nil)
	changes := checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, checker.INFO)
	require.Len(t, changes, 2)
	line := "post /events request property `source` deprecated (stability: beta) (media type: application/json-seq) (item schema)"
	l := checker.NewDefaultLocalizer()
	require.True(t, changes[0].MatchIgnore("/events", line, l))
	require.False(t, changes[1].MatchIgnore("/events", line, l))
	require.False(t, changes[0].MatchIgnore("/other", line, l))
}
