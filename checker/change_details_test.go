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
		{"deprecation/request-property-deprecation-check-all-of", checker.RequestPropertyDeprecatedWithSunsetId, "(tipo de media: <application/json>)"},
		{"item-schema/item-schema-does-not-report-the-body-schema", checker.RequestPropertyBecameRequiredId, "(esquema de ítem)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := caseDiff(t, casesDir+"/"+tc.name, caseOptions{}, nil)
			changes := checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, checker.INFO)
			change := requireChange(t, changes, tc.id)
			require.Contains(t, change.Text(es, marked), tc.want)
		})
	}
}

func TestIgnoreUnquotedMediaTypeDetail(t *testing.T) {
	d := caseDiff(t, casesDir+"/any-of/request-body-any-of-multi-media-type-details", caseOptions{}, nil)
	changes := checker.CheckBackwardCompatibility(allChecksConfig(), d)
	require.Len(t, changes, 2)
	line := "post /pets removed `#/components/schemas/cat` from the request body `anyof` list (media type: application/json)"
	l := checker.NewDefaultLocalizer()
	require.True(t, changes[0].MatchIgnore("/pets", line, l))
	require.False(t, changes[1].MatchIgnore("/pets", line, l))
}
