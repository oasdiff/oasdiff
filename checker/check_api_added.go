package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	EndpointAddedId = "endpoint-added"
	WebhookAddedId  = "webhook-added"
)

// APIAddedCheck reports each added operation: one added with its path, with
// its webhook, or to a path or a webhook that was there.
func APIAddedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkAddedOperations(diffReport, operationsSources, config, func(opInfo diffwalk.OpInfo, withPathItem bool) {
		id, args := EndpointAddedId, []any(nil)
		if withPathItem && opInfo.Webhook {
			// the message for an added webhook names it
			id, args = WebhookAddedId, []any{opInfo.Path}
		}

		operation := opInfo.RevisionOperation()
		result = append(result, opInfo.NewApiChange(id, args, "").WithSources(
			location.NewEmptySource(),
			location.NewSourceFromOrigin(operationsSources, operation, operation.Origin),
		))
	})
	return result
}
