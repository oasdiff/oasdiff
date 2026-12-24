package adjust

import "github.com/oasdiff/oasdiff/checker/rules"

// NegatedCommentId explains a level that was reversed because the change is
// under `not`.
const NegatedCommentId = "negated-comment"

// Negation judges a change under an odd number of `not` keywords by the
// reversed effect: a value is valid against `not` when it is invalid against
// the schema inside it. The level can come out higher than the rule's as well
// as lower.
type Negation struct{}

func (Negation) adjust(_ rules.Rule, j judgment) judgment {
	j.effect = j.effect.Reversed()
	return j
}

func (Negation) commentId(rules.Rule) string {
	return NegatedCommentId
}

func (Negation) precedence() precedence {
	return reversesEffect
}
