package adjust

import "github.com/oasdiff/oasdiff/checker/rules"

// The comments that explain a level that was re-derived (or kept at its
// ordinary value because a patternProperties pattern could not be compiled)
// on an object with additionalProperties: false.
const (
	RequestAdditionalPropertiesFalseCommentId                     = "request-additional-properties-false-comment"
	ResponseAdditionalPropertiesFalseCommentId                    = "response-additional-properties-false-comment"
	RequestAdditionalPropertiesFalseUncompilablePatternCommentId  = "request-additional-properties-false-uncompilable-pattern-comment"
	ResponseAdditionalPropertiesFalseUncompilablePatternCommentId = "response-additional-properties-false-uncompilable-pattern-comment"
)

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
//
// When UncompilablePattern is set, no compilable patternProperties pattern
// matched the property name, but at least one pattern could not be compiled by
// Go's regular expression engine. That pattern may still admit the property,
// so the level stays at its ordinary value and a comment explains why.
type AdditionalPropertiesFalse struct {
	UncompilablePattern bool
}

func (a AdditionalPropertiesFalse) adjust(rule rules.Rule, j judgment) judgment {
	if a.UncompilablePattern {
		return j
	}
	return a.applyClosedObject(rule, j)
}

func (AdditionalPropertiesFalse) applyClosedObject(rule rules.Rule, j judgment) judgment {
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

func (a AdditionalPropertiesFalse) noteCommentId(rule rules.Rule, j judgment) string {
	if !a.UncompilablePattern {
		return ""
	}
	if a.applyClosedObject(rule, j).level() == j.level() {
		return ""
	}
	return a.commentId(rule)
}

func (a AdditionalPropertiesFalse) commentId(rule rules.Rule) string {
	if a.UncompilablePattern {
		if rule.Direction == rules.DirectionRequest {
			return RequestAdditionalPropertiesFalseUncompilablePatternCommentId
		}
		return ResponseAdditionalPropertiesFalseUncompilablePatternCommentId
	}
	if rule.Direction == rules.DirectionRequest {
		return RequestAdditionalPropertiesFalseCommentId
	}
	return ResponseAdditionalPropertiesFalseCommentId
}

func (AdditionalPropertiesFalse) precedence() precedence {
	return setsEffect
}
