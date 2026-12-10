package formatters_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/formatters"
	"github.com/oasdiff/oasdiff/load"
	"github.com/stretchr/testify/require"
)

// fingerprintOf is a small helper that runs a single change through NewChanges
// and returns the resulting fingerprint. The MockLocalizer keeps the rendered
// text constant so any drift the test catches is in the fingerprint logic
// itself, not the message catalogue.
func fingerprintOf(c checker.Change) string {
	return formatters.NewChanges(checker.Changes{c}, MockLocalizer)[0].Fingerprint
}

// Pin the current fingerprint format so a future change to the algorithm
// (e.g. switching hash, truncation length, or the order of inputs) becomes a
// loud test failure rather than a silent invalidation of every stored
// pr_changes row in oasdiff-service.
func TestNewChanges_FingerprintFormat(t *testing.T) {
	got := fingerprintOf(checker.ApiChange{
		Id:        "change_id",
		Level:     checker.ERR,
		Operation: "GET",
		Path:      "/users",
		Args:      []any{"name", 42},
	})
	require.Equal(t, "39d9aa2ed55d", got)
	require.Len(t, got, 12)
}

// Args go through fmt's %v verb, so different values must hash differently.
// This is the disambiguation property: two changes from the same rule on the
// same operation with different parameters must not collide.
func TestNewChanges_FingerprintDistinguishesArgs(t *testing.T) {
	a := fingerprintOf(checker.ApiChange{
		Id: "change_id", Level: checker.ERR, Operation: "GET", Path: "/u", Args: []any{"alpha"},
	})
	b := fingerprintOf(checker.ApiChange{
		Id: "change_id", Level: checker.ERR, Operation: "GET", Path: "/u", Args: []any{"beta"},
	})
	require.NotEqual(t, a, b)
}

// The whole point of the change: the fingerprint must not depend on the
// rendered text. This is the regression guard for the April 9 backticks
// incident — a copy edit to the localized message would silently invalidate
// every stored fingerprint under the old text-based algorithm.
//
// We compare two changes that produce the same args+id+op+path but render
// different text (different rule families with overlapping localization keys
// would differ on text alone). Using the same change but a different
// Localizer gives us a tighter, locale-only test.
func TestNewChanges_FingerprintIndependentOfLocale(t *testing.T) {
	change := checker.ApiChange{
		Id: "change_id", Level: checker.ERR, Operation: "POST", Path: "/x", Args: []any{"v1"},
	}
	english := formatters.NewChanges(checker.Changes{change}, MockLocalizer)[0]
	other := formatters.NewChanges(checker.Changes{change}, func(originalKey string, args ...any) string {
		return "completely different rendering: " + originalKey
	})[0]

	require.NotEqual(t, english.Text, other.Text, "test setup: locales must render differently")
	require.Equal(t, english.Fingerprint, other.Fingerprint,
		"fingerprint must not depend on rendered text — copy edits and locale switches would invalidate every stored pr_changes row in oasdiff-service")
}

// Two changes that differ only in BaseSource line/column must share a
// fingerprint so review state survives unrelated whitespace edits to the spec
// (the carry-forward use case in oasdiff-service/internal/pr_comment.go).
func TestNewChanges_FingerprintIndependentOfSourceLocation(t *testing.T) {
	a := fingerprintOf(checker.ApiChange{
		Id: "change_id", Level: checker.ERR, Operation: "GET", Path: "/u", Args: []any{"p"},
		CommonChange: checker.CommonChange{
			BaseSource: &checker.Source{File: "base.yaml", Line: 10, Column: 5},
		},
	})
	b := fingerprintOf(checker.ApiChange{
		Id: "change_id", Level: checker.ERR, Operation: "GET", Path: "/u", Args: []any{"p"},
		CommonChange: checker.CommonChange{
			BaseSource: &checker.Source{File: "base.yaml", Line: 99, Column: 5},
		},
	})
	require.Equal(t, a, b)
}

// A change with no args gets an empty arg segment, not a panic.
func TestNewChanges_FingerprintNoArgs(t *testing.T) {
	got := fingerprintOf(checker.ApiChange{
		Id: "change_id", Level: checker.ERR, Operation: "GET", Path: "/u",
	})
	require.Len(t, got, 12)
}

// sharedSchemaChange returns a change in a schema that two properties of a
// response reach: the fixture adds a property to it.
func sharedSchemaChange(t *testing.T) checker.ApiChange {
	t.Helper()
	base, err := load.NewSpecInfo(openapi3.NewLoader(), load.NewSource("../data/checker/shared_schema_base.yaml"))
	require.NoError(t, err)
	revision, err := load.NewSpecInfo(openapi3.NewLoader(), load.NewSource("../data/checker/shared_schema_revision.yaml"))
	require.NoError(t, err)
	d, sources, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), base, revision)
	require.NoError(t, err)

	config := checker.NewConfig(checker.BackwardCompatibilityChecks{checker.ResponseOptionalPropertyUpdatedCheck})
	changes := checker.CheckBackwardCompatibilityUntilLevel(config, d, sources, checker.INFO)
	require.Len(t, changes, 1)
	change := changes[0].(checker.ApiChange)
	require.NotNil(t, change.GetSharedSchema())
	return change
}

// withoutSharedSchema returns a change with the identity of the given one
// and no shared schema.
func withoutSharedSchema(change checker.ApiChange) checker.ApiChange {
	return checker.ApiChange{Id: change.Id, Level: change.Level, Operation: change.Operation, Path: change.Path, Args: change.Args}
}

// A consumer gets every property a shared-schema change is at as a field,
// without parsing the text.
func TestNewChanges_SharedSchema(t *testing.T) {
	change := sharedSchemaChange(t)

	changes := formatters.NewChanges(checker.Changes{change, withoutSharedSchema(change)}, MockLocalizer)

	require.Equal(t, &checker.SharedSchema{Name: "Shared", Properties: []string{"left/extra", "right/extra"}, Count: 2}, changes[0].SharedSchema)
	require.Nil(t, changes[1].SharedSchema)
}

// The shared schema is context for the reader, not part of the change's
// identity, so attaching it leaves stored approvals matching.
func TestNewChanges_SharedSchemaKeepsFingerprint(t *testing.T) {
	change := sharedSchemaChange(t)

	require.Equal(t, fingerprintOf(withoutSharedSchema(change)), fingerprintOf(change))
}
