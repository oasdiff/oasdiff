package adjust

import "github.com/oasdiff/oasdiff/checker/rules"

// OpenUnionCommentId explains a level that was re-derived because another
// anyOf branch already accepted the value.
const OpenUnionCommentId = "open-union-comment"

// OpenUnion judges a value added to an enum in an anyOf branch, where another
// branch of the base already accepted it: the union accepts the same values
// before and after.
type OpenUnion struct{}

func (OpenUnion) adjust(_ rules.Rule, j judgment) judgment {
	j.effect = rules.EffectNone
	return j
}

func (OpenUnion) commentId(rules.Rule) string {
	return OpenUnionCommentId
}

func (OpenUnion) precedence() precedence {
	return setsEffect
}
