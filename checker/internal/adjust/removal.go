package adjust

import "github.com/oasdiff/oasdiff/checker/rules"

// The comments on an element removed from a webhook's request.
const (
	RemovedRequiredCommentId = "removed-required-comment"
	RemovedOptionalCommentId = "removed-optional-comment"
)

// Removal records how the base required a removed property or parameter.
type Removal uint8

const (
	OptionalRemoval Removal = iota
	ConditionalRemoval
	RequiredRemoval
)

// NewRemoval is for elements with a boolean required flag.
func NewRemoval(required bool) Removal {
	if required {
		return RequiredRemoval
	}
	return OptionalRemoval
}

func (r Removal) adjust(rule rules.Rule, j judgment) judgment {
	if rule.Kind != rules.KindExistence || j.direction != rules.DirectionResponse {
		return j
	}
	// A consumer may rely on a property in a particular variant. We cannot
	// tell whether that variant occurs, so the effect remains unknown for
	// webhook requests and becomes unknown for optional response properties.
	if r == ConditionalRemoval {
		if j.effect == rules.EffectNone {
			j.effect = rules.EffectUnknown
		}
		return j
	}
	// In a webhook the API sends the request. A consumer can rely on a
	// required element, but cannot rely on an optional one.
	if rule.Direction == rules.DirectionRequest && j.effect == rules.EffectUnknown {
		if r == RequiredRemoval {
			j.effect = rules.EffectWidens
		} else {
			j.effect = rules.EffectNone
		}
	}
	return j
}

func (r Removal) commentId(rules.Rule) string {
	switch r {
	case RequiredRemoval:
		return RemovedRequiredCommentId
	case ConditionalRemoval:
		return "removed-conditional-comment"
	default:
		return RemovedOptionalCommentId
	}
}

func (Removal) precedence() precedence { return setsEffect }
