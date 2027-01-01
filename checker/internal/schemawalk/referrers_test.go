package schemawalk_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

func allOf(branches ...*diff.SchemaDiff) *diff.SchemaDiff {
	result := &diff.SchemaDiff{AllOfDiff: &diff.SubschemasDiff{}}
	for _, branch := range branches {
		result.AllOfDiff.Modified = append(result.AllOfDiff.Modified, &diff.ModifiedSubschema{Diff: branch})
	}
	return result
}

// A schema that is referenced as it is describes its own object.
func TestReferrers_ObjectsOfASchemaReferencedAsItIs(t *testing.T) {
	shared := &diff.SchemaDiff{}
	referrers := schemawalk.NewReferrers(properties(map[string]*diff.SchemaDiff{"a": shared, "b": shared}))

	require.Equal(t, []*diff.SchemaDiff{shared}, referrers.Objects(shared))
}

// A schema that two schemas list in their allOf is a part of both objects.
func TestReferrers_ObjectsOfAnAllOfBranch(t *testing.T) {
	address := &diff.SchemaDiff{}
	billing, shipping := allOf(address), allOf(address)
	referrers := schemawalk.NewReferrers(properties(map[string]*diff.SchemaDiff{"billing": billing, "shipping": shipping}))

	require.Equal(t, []*diff.SchemaDiff{billing, shipping}, referrers.Objects(address))
}

// The walk goes below a shared schema once, so a branch of a branch is
// reached through one reference only. Its objects still include those of the
// other referrers to the branch that lists it.
func TestReferrers_ObjectsOfABranchOfASharedBranch(t *testing.T) {
	inner := &diff.SchemaDiff{}
	middle := allOf(inner)
	first, second := allOf(middle), allOf(middle)
	referrers := schemawalk.NewReferrers(properties(map[string]*diff.SchemaDiff{"first": first, "second": second}))

	require.Equal(t, []*diff.SchemaDiff{first, second}, referrers.Objects(inner))
}

// A schema referenced as it is and as an allOf branch is a part of its own
// object and of the one that lists it.
func TestReferrers_ObjectsOfASchemaUsedBothWays(t *testing.T) {
	address := &diff.SchemaDiff{}
	extended := allOf(address)
	referrers := schemawalk.NewReferrers(properties(map[string]*diff.SchemaDiff{"a": address, "b": extended}))

	require.Equal(t, []*diff.SchemaDiff{address, extended}, referrers.Objects(address))
}

// Each reference to a schema has the schema that holds it.
func TestReferrers_Parents(t *testing.T) {
	shared := &diff.SchemaDiff{}
	root := properties(map[string]*diff.SchemaDiff{"a": shared, "b": shared})
	referrers := schemawalk.NewReferrers(root)

	require.Equal(t, []*diff.SchemaDiff{root, root}, referrers.Parents(shared))
	require.Equal(t, []*diff.SchemaDiff{nil}, referrers.Parents(root))
}

// The function builds the referrers on the first call and returns the same
// ones after it.
func TestLazyReferrers(t *testing.T) {
	shared := &diff.SchemaDiff{}
	root := properties(map[string]*diff.SchemaDiff{"a": shared, "b": shared})
	referrers := schemawalk.LazyReferrers(root)

	require.Equal(t, []*diff.SchemaDiff{root, root}, referrers().Parents(shared))

	// a reference added after the first call is not picked up
	root.PropertiesDiff.Modified["c"] = shared
	require.Equal(t, []*diff.SchemaDiff{root, root}, referrers().Parents(shared))
}

// Enclosing walks upward through in-place applicators (allOf, oneOf, etc.)
// across every reference to a schema, and stops at properties or not.
func TestReferrers_Enclosing(t *testing.T) {
	nested := &diff.SchemaDiff{}
	branch := properties(map[string]*diff.SchemaDiff{"nested": nested})
	oneOfWrapper := &diff.SchemaDiff{OneOfDiff: &diff.SubschemasDiff{Modified: diff.ModifiedSubschemas{{Diff: branch}}}}
	allOfWrapper := allOf(oneOfWrapper)
	negated := &diff.SchemaDiff{NotDiff: branch}
	root := properties(map[string]*diff.SchemaDiff{"a": allOfWrapper, "b": negated})
	referrers := schemawalk.NewReferrers(root)

	require.Equal(t, []*diff.SchemaDiff{branch, oneOfWrapper, allOfWrapper}, referrers.Enclosing(branch))
	require.Equal(t, []*diff.SchemaDiff{nested}, referrers.Enclosing(nested))
}
