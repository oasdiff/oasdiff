package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/deprecation"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/stability"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	APIPathRemovedWithoutDeprecationId = "api-path-removed-without-deprecation"
	APIPathRemovedWithDeprecationId    = "api-path-removed-with-deprecation"
	APIPathSunsetParseId               = "api-path-sunset-parse"
	APIPathRemovedBeforeSunsetId       = "api-path-removed-before-sunset"
	APIRemovedWithoutDeprecationId     = "api-removed-without-deprecation"
	APIRemovedWithDeprecationId        = "api-removed-with-deprecation"
	APIRemovedBeforeSunsetId           = "api-removed-before-sunset"
	WebhookRemovedId                   = "webhook-removed"
	WebhookRemovedWithDeprecationId    = "webhook-removed-with-deprecation"
	WebhookRemovedBeforeSunsetId       = "webhook-removed-before-sunset"
)

// The ids that report a removed operation, by what was removed with it.
var (
	removedPathIds = deprecation.RemovalIds{
		Removed:         APIPathRemovedWithoutDeprecationId,
		WithDeprecation: APIPathRemovedWithDeprecationId,
		BeforeSunset:    APIPathRemovedBeforeSunsetId,
		SunsetParse:     APIPathSunsetParseId,
	}
	removedWebhookIds = deprecation.RemovalIds{
		Removed:         WebhookRemovedId,
		WithDeprecation: WebhookRemovedWithDeprecationId,
		BeforeSunset:    WebhookRemovedBeforeSunsetId,
		SunsetParse:     APIPathSunsetParseId,
	}
	removedOperationIds = deprecation.RemovalIds{
		Removed:         APIRemovedWithoutDeprecationId,
		WithDeprecation: APIRemovedWithDeprecationId,
		BeforeSunset:    APIRemovedBeforeSunsetId,
		SunsetParse:     APIPathSunsetParseId,
	}
)

// APIRemovedCheck reports each removed operation, following the deprecation
// process: an operation removed with its path, with its webhook, or from a
// path or a webhook that remains.
func APIRemovedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkRemovedOperations(diffReport, operationsSources, config, func(opInfo diffwalk.OpInfo, pathRemoved bool) {
		operation := opInfo.BaseOperation()
		if pathRemoved {
			stability, err := stability.Level(operation.Extensions)
			if err != nil || stability == StabilityAlpha || stability == StabilityDraft {
				return
			}
		}

		ids := removedOperationIds
		webhookRemoved := pathRemoved && opInfo.Webhook
		switch {
		case webhookRemoved:
			ids = removedWebhookIds
		case pathRemoved:
			ids = removedPathIds
		}

		id, args, ok := deprecation.Removal(operation.Deprecated, operation.Extensions, ids)
		if !ok {
			return
		}
		if webhookRemoved && id != APIPathSunsetParseId {
			// the messages for a removed webhook name it
			args = append([]any{opInfo.Path}, args...)
		}

		baseSource := location.NewSourceFromOrigin(operationsSources, operation, operation.Origin)
		result = append(result, opInfo.NewApiChange(id, args, "").WithSources(baseSource, location.NewEmptySource()))
	})
	return result
}
