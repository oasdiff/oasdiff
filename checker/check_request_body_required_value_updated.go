package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyBecameOptionalId = "request-body-became-optional"
	RequestBodyBecameRequiredId = "request-body-became-required"
)

func RequestBodyRequiredUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedOperations(diffReport, operationsSources, config, func(opInfo diffwalk.OpInfo, methodDiff *diff.MethodDiff) {
		if methodDiff.RequestBodyDiff == nil {
			return
		}

		if methodDiff.RequestBodyDiff.RequiredDiff == nil {
			return
		}

		id := RequestBodyBecameOptionalId
		if methodDiff.RequestBodyDiff.RequiredDiff.To == true {
			id = RequestBodyBecameRequiredId
		}

		baseSource, revisionSource := location.RequestBodyFieldSources(operationsSources, methodDiff, "required")
		result = append(result, opInfo.NewApiChange(
			id,
			nil,
			"",
		).WithSources(baseSource, revisionSource))
	})
	return result
}
