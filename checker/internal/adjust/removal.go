package adjust

import "github.com/oasdiff/oasdiff/checker/rules"

// The comments on an element removed from a webhook's request.
const (
	RemovedRequiredCommentId = "removed-required-comment"
	RemovedOptionalCommentId = "removed-optional-comment"
)

// Removal is a property or a parameter that was removed from a request, and
// whether the base required it.
//
// Where the API receives the request, the effect of the removal is unknown
// either way: the server cannot tell whether clients still send the element.
// In a webhook the API sends the request and the consumer reads it. A
// consumer may rely on a required element, so removing one widens what it
// receives, and it could not rely on an optional one, so removing that has
// no effect.
type Removal struct {
	Required bool
}

func (r Removal) adjust(rule rules.Rule, j judgment) judgment {
	if !removesRequestElement(rule, j) || j.direction != rules.DirectionResponse {
		return j
	}
	if r.Required {
		j.effect = rules.EffectWidens
	} else {
		j.effect = rules.EffectNone
	}
	return j
}

// removesRequestElement reports whether the rule removes an element of a
// request, with an effect the request side cannot tell.
func removesRequestElement(rule rules.Rule, j judgment) bool {
	return rule.Kind == rules.KindExistence && rule.Direction == rules.DirectionRequest && j.effect == rules.EffectUnknown
}

func (r Removal) commentId(rules.Rule) string {
	if r.Required {
		return RemovedRequiredCommentId
	}
	return RemovedOptionalCommentId
}

func (Removal) precedence() precedence {
	return setsEffect
}

// ConditionalRemoval leaves a webhook request removal at its original
// warning and raises an otherwise optional response removal to a warning.
// The consumer can rely on the property in some variants of the object.
type ConditionalRemoval struct{}

func (ConditionalRemoval) adjust(rule rules.Rule, j judgment) judgment {
	if rule.Kind == rules.KindExistence && j.direction == rules.DirectionResponse && j.effect == rules.EffectNone {
		j.effect = rules.EffectUnknown
	}
	return j
}
func (ConditionalRemoval) commentId(rules.Rule) string { return "removed-conditional-comment" }
func (ConditionalRemoval) precedence() precedence      { return setsEffect }
