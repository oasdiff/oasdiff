package adjust

import "github.com/oasdiff/oasdiff/checker/rules"

// The comments that explain a level that was re-derived because the object
// allows no additional properties.
const (
	RequestAdditionalPropertiesFalseCommentId  = "request-additional-properties-false-comment"
	ResponseAdditionalPropertiesFalseCommentId = "response-additional-properties-false-comment"
)

// AdditionalPropertiesFalse judges a property removed from a request object,
// or added to a response object, where the object has additionalProperties:
// false and so does not take the property as an extra key. Its value is the
// side of the wire.
//
// A request that still sends a removed property is rejected, which narrows
// what the request accepts. A response with an added property is rejected by
// a client that validates it, which widens what the response may contain. On
// an open object neither happens: the property is an extra key, accepted
// before and after.
type AdditionalPropertiesFalse rules.Direction

func (a AdditionalPropertiesFalse) adjust(_ rules.Rule, j judgment) judgment {
	switch rules.Direction(a) {
	case rules.DirectionRequest:
		j.effect = rules.EffectNarrows
	case rules.DirectionResponse:
		j.effect = rules.EffectWidens
	}
	return j
}

func (a AdditionalPropertiesFalse) commentId() string {
	if rules.Direction(a) == rules.DirectionRequest {
		return RequestAdditionalPropertiesFalseCommentId
	}
	return ResponseAdditionalPropertiesFalseCommentId
}

func (AdditionalPropertiesFalse) precedence() precedence {
	return adjustsEffect
}
