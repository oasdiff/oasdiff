package model

// WebhookPathPrefix starts the path that a change in a webhook is printed
// with, where a change in a path has the path.
const WebhookPathPrefix = "webhook:"

// WebhookPath returns the path that a change in the webhook is printed with.
func WebhookPath(name string) string {
	return WebhookPathPrefix + name
}
