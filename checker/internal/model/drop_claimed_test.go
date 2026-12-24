package model

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker/internal/transition"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

var (
	// a rule whose changes the nullable wrapping explains
	valuesRule = &rules.Rule{Id: "enum-value-removed", Kind: rules.KindValues}
	// a rule that reports the nullable wrapping itself
	reporterRule = &rules.Rule{Id: "became-nullable", Kind: rules.KindType, Transitions: []string{transition.NullableWrapping}}
)

func nullableWrapping() *diff.SchemaDiff {
	return &diff.SchemaDiff{NullableWrappingDiff: &diff.NullableWrappingDiff{NullabilityAdded: true}}
}

// The claimed change goes, and the others pass through: the change of a rule
// that reports the transition, a change with no rule, and a change that is
// not in the paths section.
func TestDropClaimed(t *testing.T) {
	claimed := ApiChange{Id: valuesRule.Id, rule: valuesRule}.WithSchema(nil, nullableWrapping(), "")
	reporter := ApiChange{Id: reporterRule.Id, rule: reporterRule}.WithSchema(nil, nullableWrapping(), "")
	noRule := ApiChange{Id: "no-such-rule"}.WithSchema(nil, nullableWrapping(), "")
	component := ComponentChange{Id: "component-change"}

	result := Changes{claimed, reporter, noRule, component}.dropClaimed()

	require.Equal(t, Changes{reporter, noRule, component}, result)
}

// A change keeps the last node recorded for it, and is claimed from that
// node: a property's own diff replaces the body's it was first given.
func TestDropClaimed_LastSchemaRecorded(t *testing.T) {
	change := ApiChange{Id: valuesRule.Id, rule: valuesRule}

	require.Empty(t, Changes{change.WithSchema(nil, &diff.SchemaDiff{}, "").WithSchema(nil, nullableWrapping(), "")}.dropClaimed())
	require.Len(t, Changes{change.WithSchema(nil, nullableWrapping(), "").WithSchema(nil, nil, "")}.dropClaimed(), 1)
}
