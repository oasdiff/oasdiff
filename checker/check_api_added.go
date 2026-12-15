package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	EndpointAddedId = "endpoint-added"
)

func APIAddedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkAddedOperations(diffReport, operationsSources, config, func(opInfo diffwalk.OpInfo) {
		result = append(result, opInfo.NewApiChange(
			EndpointAddedId,
			nil,
			"",
		).WithSources(
			location.NewEmptySource(),
			location.NewSourceFromOrigin(operationsSources, opInfo.RevisionOperation(), opInfo.RevisionOperation().Origin),
		))
	})
	return result
}
