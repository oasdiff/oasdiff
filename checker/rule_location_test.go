package checker_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/checker/metaschema"
)

// rulePatterns returns the location patterns the rule claims, without the
// actions.
func rulePatterns(t *testing.T, rule checker.BackwardCompatibilityRule) []string {
	t.Helper()
	var patterns []string
	for _, location := range rule.Locations {
		claim, err := metaschema.ParseClaim(location)
		require.NoError(t, err, rule.Id)
		patterns = append(patterns, claim.Pattern)
	}
	return patterns
}

// A location is on one side of the wire and in one OpenAPI object, so every
// rule at a location must state the same direction and area.
func TestRulesAtALocationAgreeOnDirectionAndArea(t *testing.T) {
	type place struct {
		direction checker.Direction
		area      checker.Area
		id        string
	}
	first := map[string]place{}
	for _, rule := range checker.GetAllRules() {
		for _, pattern := range rulePatterns(t, rule) {
			seen, ok := first[pattern]
			if !ok {
				first[pattern] = place{rule.Direction, rule.Area, rule.Id}
				continue
			}
			require.Equal(t, seen.direction, rule.Direction, "%s and %s are both at %s", seen.id, rule.Id, pattern)
			require.Equal(t, seen.area, rule.Area, "%s and %s are both at %s", seen.id, rule.Id, pattern)
		}
	}
}

// A rule on a keyword of a schema is in the area of the object the schema
// belongs to: a parameter, a response header, or a request or response body.
func TestSchemaKeywordRuleArea(t *testing.T) {
	for _, rule := range checker.GetAllRules() {
		for _, pattern := range rulePatterns(t, rule) {
			var want checker.Area
			switch {
			case strings.Contains(pattern, ".parameters.*.schema."):
				want = checker.AreaParameters
			case strings.Contains(pattern, ".headers.*.schema."):
				want = checker.AreaHeaders
			case strings.Contains(pattern, ".content.*.schema."):
				want = checker.AreaSchema
			default:
				continue
			}
			require.Equal(t, want, rule.Area, "%s at %s", rule.Id, pattern)
		}
	}
}
