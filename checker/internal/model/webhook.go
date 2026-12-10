package model

// WebhookPathPrefix starts the path of a webhook's operation. The checks do
// not know that they run on a webhook: its operations reach them as paths
// whose name has this prefix.
const WebhookPathPrefix = "webhook:"
