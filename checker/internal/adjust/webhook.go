package adjust

import "github.com/oasdiff/oasdiff/checker/rules"

// WebhookCommentId explains a level that was re-derived because the change
// is in a webhook.
const WebhookCommentId = "webhook-comment"

// Webhook judges a change in a webhook on the other side of the wire. A
// webhook reverses the roles of an operation: the API provider sends the
// request and the subscriber's endpoint receives it and sends the response.
// So a webhook's request is judged the way a response is, and its responses
// the way a request is (#1160).
//
// A rule on neither side is unchanged. The readOnly and writeOnly transitions
// are left as they are: those keywords are relative to the API, which owns
// the data, not to the HTTP message (OpenAPI 3.1.1, "Validating readOnly and
// writeOnly"), so swapping the sides alone would get several of them wrong.
//
// Removing an element of a request has an unknown effect on the request
// side: the server cannot tell whether clients still send it. In a webhook
// the subscriber reads the request and may rely on an element it was sent,
// so removing one widens what it receives. The checks add GuardOptional to
// the removal of an element that was optional, which no subscriber could rely
// on.
type Webhook struct{}

func (Webhook) adjust(rule rules.Rule, j judgment) judgment {
	if rule.Kind == rules.KindMutability {
		return j
	}
	if removesRequestElement(rule, j) {
		j.effect = rules.EffectWidens
	}
	j.direction = j.direction.Reversed()
	return j
}

// removesRequestElement reports whether the rule removes an element of a
// request, with an effect the request side cannot tell.
func removesRequestElement(rule rules.Rule, j judgment) bool {
	return rule.Kind == rules.KindExistence && j.direction == rules.DirectionRequest && j.effect == rules.EffectUnknown
}

func (Webhook) commentId(rules.Rule) string {
	return WebhookCommentId
}

func (Webhook) precedence() precedence {
	return adjustsDirection
}
