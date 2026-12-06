package checker

// NegatedCommentId explains a level that was reversed because the change is
// under `not`.
const NegatedCommentId = "negated-comment"

// negationAdjustment judges a change under an odd number of `not` keywords
// by the reversed effect: a value is valid against `not` when it is invalid
// against the schema inside it. The level can come out higher than the
// rule's as well as lower.
type negationAdjustment struct{}

func (negationAdjustment) adjust(_ BackwardCompatibilityRule, j judgment) judgment {
	j.effect = j.effect.Reversed()
	return j
}

func (negationAdjustment) commentId() string {
	return NegatedCommentId
}

func (negationAdjustment) precedence() adjustmentPrecedence {
	return adjustsEffect
}
