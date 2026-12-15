package checker_test

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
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

func TestIgnoreWebhookOperation(t *testing.T) {
	webhook := checker.ApiChange{
		Id:        "api-removed-without-deprecation",
		Level:     checker.ERR,
		Operation: "POST",
		Path:      "webhook:pet.updated",
	}
	similarWebhook := webhook
	similarWebhook.Path = "webhook:pet"
	otherMethod := webhook
	otherMethod.Operation = "GET"
	otherMessage := webhook
	otherMessage.Id = "api-removed-with-deprecation"
	warning := webhook
	warning.Level = checker.WARN
	endpoint := webhook
	endpoint.Operation = "GET"
	endpoint.Path = "/pets"
	changes := checker.Changes{webhook, similarWebhook, otherMethod, otherMessage, warning, endpoint}

	for _, tt := range []struct {
		name   string
		level  checker.Level
		line   string
		remain checker.Changes
	}{
		{
			name:   "short error line",
			level:  checker.ERR,
			line:   "POST WEBHOOK:Pet.Updated API removed without deprecation",
			remain: checker.Changes{similarWebhook, otherMethod, otherMessage, warning},
		},
		{
			name:   "printed warning line",
			level:  checker.WARN,
			line:   "warning at rev/api.yaml, in API POST webhook:pet.updated API removed without deprecation [api-removed-without-deprecation].",
			remain: checker.Changes{webhook, similarWebhook, otherMethod, otherMessage, endpoint},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "ignore.txt")
			lines := tt.line + "\nGET /pets API removed without deprecation\n"
			require.NoError(t, os.WriteFile(path, []byte(lines), 0o644))

			remaining, err := checker.ProcessIgnoredBackwardCompatibilityErrors(tt.level, changes, path, checker.NewDefaultLocalizer())
			require.NoError(t, err)
			require.Equal(t, tt.remain, remaining)
		})
	}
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
