package checker

// WebhookCommentId explains a level that was re-derived because the change
// is in a webhook.
const WebhookCommentId = "webhook-comment"

// webhookAdjustment judges a change in a webhook on the other side of the
// wire. A webhook reverses the roles of an operation: the API provider sends
// the request and the subscriber's endpoint receives it and sends the
// response. So a webhook's request is judged the way a response is, and its
// responses the way a request is (#1160).
//
// A rule on neither side is unchanged. The readOnly and writeOnly transitions
// are left as they are: those keywords are relative to the API, which owns
// the data, not to the HTTP message (OpenAPI 3.1.1, "Validating readOnly and
// writeOnly"), so swapping the sides alone would get several of them wrong.
type webhookAdjustment struct{}

func (webhookAdjustment) adjust(rule BackwardCompatibilityRule, j judgment) judgment {
	if rule.Kind == KindMutability {
		return j
	}
	j.direction = j.direction.Reversed()
	return j
}

func (webhookAdjustment) commentId() string {
	return WebhookCommentId
}

func (webhookAdjustment) precedence() adjustmentPrecedence {
	return adjustsDirection
}
