package adjust

import "github.com/oasdiff/oasdiff/checker/rules"

// The comments that explain a level that was re-derived because another
// anyOf branch accepts the value.
const (
	RequestOpenUnionCommentId  = "request-open-union-comment"
	ResponseOpenUnionCommentId = "response-open-union-comment"
)

// OpenUnion judges a value added to or removed from an enum in an anyOf
// branch, where another branch accepts it: the union accepts the same values
// before and after.
type OpenUnion struct{}

func (OpenUnion) adjust(_ rules.Rule, j judgment) judgment {
	j.effect = rules.EffectNone
	return j
}

func (OpenUnion) commentId(rule rules.Rule) string {
	if rule.Direction == rules.DirectionRequest {
		return RequestOpenUnionCommentId
	}
	return ResponseOpenUnionCommentId
}

func (OpenUnion) precedence() precedence {
	return setsEffect
}
