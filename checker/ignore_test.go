package checker_test

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

func TestIgnore(t *testing.T) {
	s1 := l(t, 1)
	s2 := l(t, 3)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibility(allChecksConfig(), d, osm)
	require.Equal(t, 8, len(errs))

	errs, err = checker.ProcessIgnoredBackwardCompatibilityErrors(checker.ERR, errs, "../data/ignore-err-example.txt", checker.NewDefaultLocalizer())
	require.NoError(t, err)
	require.Equal(t, 7, len(errs))
}

func TestIgnoreSubpath(t *testing.T) {
	s1 := l(t, 6)
	s2 := l(t, 7)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibility(allChecksConfig(), d, osm)
	require.Equal(t, 3, len(errs))

	errs, err = checker.ProcessIgnoredBackwardCompatibilityErrors(checker.ERR, errs, "../data/ignore-err-example-2.txt", checker.NewDefaultLocalizer())
	require.NoError(t, err)
	require.Equal(t, 0, len(errs))
}

func TestIgnoreOnlyIncludedSubpaths(t *testing.T) {
	s1 := l(t, 8)
	s2 := l(t, 7)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibility(allChecksConfig(), d, osm)
	require.Equal(t, 2, len(errs)) // detect new and newest were deleted

	errs, err = checker.ProcessIgnoredBackwardCompatibilityErrors(checker.ERR, errs, "../data/ignore-err-example-3.txt", checker.NewDefaultLocalizer())
	require.NoError(t, err)
	require.Equal(t, 1, len(errs))
	require.IsType(t, checker.ApiChange{}, errs[0])
	e0 := errs[0].(checker.ApiChange)
	require.Contains(t, e0.Path, "/resource/new") //see that new breaking change was kept even though it is a substring of newest
}

func TestIgnoreComponent(t *testing.T) {
	s1 := l(t, 1)
	s2 := l(t, 3)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	// api-schema-removed is informational, so walk the full changelog for it to
	// appear, then check the ignore file suppresses the two schema removals
	// (network-policies, rules) at INFO level.
	errs := checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, osm, checker.INFO)
	ignored, err := checker.ProcessIgnoredBackwardCompatibilityErrors(checker.INFO, errs, "../data/ignore-err-example.txt", checker.NewDefaultLocalizer())
	require.NoError(t, err)
	require.Equal(t, len(errs)-2, len(ignored))
}

// A line longer than the scanner's token limit makes the read fail after
// Scan returns; the failure must surface, not silently drop ignore lines.
func TestIgnore_ReadError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ignore.txt")
	require.NoError(t, os.WriteFile(path, bytes.Repeat([]byte("x"), bufio.MaxScanTokenSize+1), 0o644))

	errs, err := checker.ProcessIgnoredBackwardCompatibilityErrors(checker.ERR, checker.Changes{}, path, checker.NewDefaultLocalizer())
	require.Nil(t, errs)
	require.ErrorIs(t, err, bufio.ErrTooLong)
}

// A change inside a webhook has the path "webhook:<name>", which does not start
// with "/", so an ignore line naming it must still be matched.
func TestIgnoreWebhookChange(t *testing.T) {
	s1, err := open("../data/checker/webhook_operation_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/webhook_operation_revision.yaml")
	require.NoError(t, err)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	l := checker.NewDefaultLocalizer()

	var webhookErrs checker.Changes
	errs := checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, osm, checker.INFO)
	for _, e := range errs {
		if c, ok := e.(checker.ApiChange); ok && strings.HasPrefix(c.Path, "webhook:") {
			webhookErrs = append(webhookErrs, e)
		}
	}
	require.NotEmpty(t, webhookErrs)

	for _, e := range webhookErrs {
		c := e.(checker.ApiChange)
		short := c.Operation + " " + c.Path + " " + c.GetUncolorizedText(l)
		for name, line := range map[string]string{
			"short form": short,
			"as printed": "error at rev.yaml, in API " + short + " [" + c.Id + "].",
		} {
			t.Run(c.Id+"/"+name, func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "ignore.txt")
				require.NoError(t, os.WriteFile(path, []byte(line+"\n"), 0o644))

				remaining, err := checker.ProcessIgnoredBackwardCompatibilityErrors(c.GetLevel(), errs, path, l)
				require.NoError(t, err)
				require.Len(t, remaining, len(errs)-1)
			})
		}
	}
}
