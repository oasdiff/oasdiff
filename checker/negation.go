package checker

import (
	"github.com/oasdiff/oasdiff/checker/rules"
)

// NegatedCommentId explains a level that was reversed because the change is
// under `not`.
const NegatedCommentId = "negated-comment"

// reverseByNegation sets the level of a change under `not` to what the
// severity law derives from the reversed effect, which can be higher than the
// rule's level as well as lower. The flag stays on the change only if that
// changed the level, and GetComment then explains it.
func reverseByNegation(rule BackwardCompatibilityRule, apiChange ApiChange) ApiChange {
	if !apiChange.negated {
		return apiChange
	}
	reversed := rules.DeriveLevel(rule.Effect.Reversed(), rule.Direction, rule.Guards...)
	apiChange.negated = reversed != rule.DerivedLevel()
	if apiChange.negated {
		apiChange.Level = reversed
		// the check's own comment explains the verdict that was reversed
		apiChange.Comment = ""
	}
	return apiChange
}
