package adjust

import "github.com/oasdiff/oasdiff/checker/rules"

// The comments that explain a level that was re-derived because the object
// allows no additional or unevaluated properties.
const (
	RequestAdditionalPropertiesFalseCommentId   = "request-additional-properties-false-comment"
	ResponseAdditionalPropertiesFalseCommentId  = "response-additional-properties-false-comment"
	RequestUnevaluatedPropertiesFalseCommentId  = "request-unevaluated-properties-false-comment"
	ResponseUnevaluatedPropertiesFalseCommentId = "response-unevaluated-properties-false-comment"
)

func adjustRejectsExtraProperty(rule rules.Rule, j judgment) judgment {
	if j.direction != rule.Direction {
		return j
	}
	switch rule.Direction {
	case rules.DirectionRequest:
		j.effect = rules.EffectNarrows
	case rules.DirectionResponse:
		j.effect = rules.EffectWidens
	}
	return j
}

// AdditionalPropertiesFalse judges a property removed from a request object,
// or added to a response object, where the object has additionalProperties:
// false and so does not take the property as an extra key. Which of the two
// it is follows from the side of the wire the rule is on.
//
// A request that still sends a removed property is rejected, which narrows
// what the request accepts. A response with an added property is rejected by
// a client that validates it, which widens what the response may contain. On
// an open object neither happens: the property is an extra key, accepted
// before and after.
//
// In a webhook, whose sides the Webhook adjustment has reversed, neither
// happens either: the API sends the request, so nobody sends the removed
// property, and it receives the responses, so it accepts the added one.
type AdditionalPropertiesFalse struct{}

func (AdditionalPropertiesFalse) adjust(rule rules.Rule, j judgment) judgment {
	return adjustRejectsExtraProperty(rule, j)
}

func (AdditionalPropertiesFalse) commentId(rule rules.Rule) string {
	if rule.Direction == rules.DirectionRequest {
		return RequestAdditionalPropertiesFalseCommentId
	}
	return ResponseAdditionalPropertiesFalseCommentId
}

func (AdditionalPropertiesFalse) precedence() precedence {
	return setsEffect
}

// UnevaluatedPropertiesFalse is AdditionalPropertiesFalse for an object closed
// by unevaluatedProperties: false, directly or through an enclosing schema's
// in-place applicators.
type UnevaluatedPropertiesFalse struct{}

func (UnevaluatedPropertiesFalse) adjust(rule rules.Rule, j judgment) judgment {
	return adjustRejectsExtraProperty(rule, j)
}

func (UnevaluatedPropertiesFalse) commentId(rule rules.Rule) string {
	if rule.Direction == rules.DirectionRequest {
		return RequestUnevaluatedPropertiesFalseCommentId
	}
	return ResponseUnevaluatedPropertiesFalseCommentId
}

func (UnevaluatedPropertiesFalse) precedence() precedence {
	return setsEffect
}
