package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	WebhookAddedId    = "webhook-added"
	ComponentWebhooks = "webhooks"
)

func WebhookUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	if diffReport.WebhooksDiff == nil {
		return result
	}

	for _, addedWebhook := range diffReport.WebhooksDiff.Added {
		var revisionSource *Source
		if pathItem := diffReport.WebhooksDiff.Revision[addedWebhook]; pathItem != nil {
			revisionSource = location.SourceFromOrigin(pathItem.Origin)
		}
		result = append(result, ComponentChange{
			Id:        WebhookAddedId,
			Level:     config.LevelOf(WebhookAddedId),
			Args:      []any{addedWebhook},
			Component: ComponentWebhooks,
		}.WithSources(nil, revisionSource))
	}

	return result
}
