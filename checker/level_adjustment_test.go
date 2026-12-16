package checker_test

import (
	"strings"
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

func guardChanges(t *testing.T, config *checker.Config) checker.Changes {
	t.Helper()
	return changesBetween(t, config, "../data/checker/read_only_guard_base.yaml", "../data/checker/read_only_guard_revision.yaml")
}

func changesBetween(t *testing.T, config *checker.Config, base, revision string) checker.Changes {
	t.Helper()
	s1, err := open(base)
	require.NoError(t, err)
	s2, err := open(revision)
	require.NoError(t, err)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)

	return checker.CheckBackwardCompatibilityUntilLevel(config, d, osm, checker.INFO)
}

// findChangeByText returns the first change with the given id whose rendered
// text contains substr, distinguishing changes that share an id.
func findChangeByText(t *testing.T, changes checker.Changes, id, substr string) checker.Change {
	t.Helper()
	for _, c := range changes {
		if c.GetId() == id && strings.Contains(c.GetUncolorizedText(checker.NewDefaultLocalizer()), substr) {
			return c
		}
	}
	t.Fatalf("no change with id %q and text containing %q", id, substr)
	return nil
}

// An explicit --severity-levels entry claims the whole id: the guard neither
// lowers the overridden level nor attaches its comment, mirroring
// capByDisclaimers.
func TestGuard_OverriddenLevelWins(t *testing.T) {
	changes := guardChanges(t, allChecksConfig(checker.WithSeverityLevels(map[string]checker.Level{
		checker.RequestPropertyPatternAddedId: checker.WARN,
	})))

	readOnly := findChangeByText(t, changes, checker.RequestPropertyPatternAddedId, "`id`")
	require.Equal(t, checker.WARN, readOnly.GetLevel())
	require.NotContains(t, readOnly.GetComment(checker.NewDefaultLocalizer()), "read-only")
}

const negatedComment = "under `not`"

// A level set with --severity-levels is kept under `not` too.
func TestNegatedOverriddenLevelWins(t *testing.T) {
	changes := changesBetween(t, allChecksConfig(checker.WithSeverityLevels(map[string]checker.Level{
		checker.RequestPropertyMinLengthIncreasedId: checker.WARN,
	})), "../data/checker/negated_base.yaml", "../data/checker/negated_revision.yaml")

	negated := findChangeByText(t, changes, checker.RequestPropertyMinLengthIncreasedId, "`excluded/not`")
	require.Equal(t, checker.WARN, negated.GetLevel())
	require.NotContains(t, negated.GetComment(checker.NewDefaultLocalizer()), negatedComment)
}

// A read-only property of a parameter never appears in a request, like a
// read-only property of a request body.
func TestGuard_ReadOnlyParameterProperty(t *testing.T) {
	changes := sharedSchemaChanges(t, "request_parameter_read_only_property", checker.RequestParameterPropertyEnumValueUpdatedCheck)

	levels := map[string]checker.Level{}
	for _, change := range changes {
		require.Equal(t, checker.RequestParameterPropertyEnumValueRemovedId, change.GetId())
		levels[change.(checker.ApiChange).Args[1].(string)] = change.GetLevel()
		if change.GetLevel() == checker.INFO {
			require.Contains(t, change.GetComment(checker.NewLocalizer("en")), "read-only")
		}
	}
	require.Equal(t, map[string]checker.Level{"id": checker.INFO, "status": checker.ERR}, levels)
}

func TestGuard_ReadOnlyRequestHeaderProperty(t *testing.T) {
	changes := sharedSchemaChanges(t, "request_parameter_read_only_property", checker.RequestHeaderPropertyBecameRequiredCheck)

	require.Len(t, changes, 1)
	require.Equal(t, checker.RequestHeaderPropertyBecameRequiredId, changes[0].GetId())
	require.Equal(t, checker.INFO, changes[0].GetLevel())
	require.Contains(t, changes[0].GetComment(checker.NewLocalizer("en")), "read-only")
}

// changesByFirstArg indexes changes by their first argument, the name of the
// property a property change is about.
func changesByFirstArg(changes checker.Changes) map[string]checker.Change {
	result := map[string]checker.Change{}
	for _, change := range changes {
		result[change.(checker.ApiChange).Args[0].(string)] = change
	}
	return result
}

// A level set with --severity-levels is kept.
func TestAdditionalPropertiesFalse_OverriddenLevelWins(t *testing.T) {
	config := allChecksConfig(checker.WithSeverityLevels(map[string]checker.Level{checker.ResponseOptionalPropertyAddedId: checker.WARN}))
	changes := changesByFirstArg(changesBetween(t, config, "../data/checker/closed_object_base.yaml", "../data/checker/closed_object_revision.yaml"))

	require.Equal(t, checker.WARN, changes["closed/y"].GetLevel())
	require.Empty(t, changes["closed/y"].GetComment(checker.NewDefaultLocalizer()))
}

// A level set with --severity-levels is kept and gets no uncompilable-pattern comment.
func TestAdditionalPropertiesFalseUncompilablePattern_OverriddenLevelWins(t *testing.T) {
	config := allChecksConfig(checker.WithSeverityLevels(map[string]checker.Level{
		checker.RequestPropertyRemovedId:        checker.ERR,
		checker.ResponseOptionalPropertyAddedId: checker.WARN,
	}))
	changes := changesBetween(t, config,
		"../data/cases/level-adjustment/additional-properties-false-uncompilable-pattern/base.yaml",
		"../data/cases/level-adjustment/additional-properties-false-uncompilable-pattern/revision.yaml",
	)

	req := findChangeByText(t, changes, checker.RequestPropertyRemovedId, "`b`")
	require.Equal(t, checker.ERR, req.GetLevel())
	require.Empty(t, req.GetComment(checker.NewDefaultLocalizer()))

	resp := findChangeByText(t, changes, checker.ResponseOptionalPropertyAddedId, "`b`")
	require.Equal(t, checker.WARN, resp.GetLevel())
	require.Empty(t, resp.GetComment(checker.NewDefaultLocalizer()))
}
