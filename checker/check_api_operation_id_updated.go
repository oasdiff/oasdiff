package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	APIOperationIdRemovedId = "api-operation-id-removed"
	APIOperationIdAddId     = "api-operation-id-added"
)

func APIOperationIdUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedOperations(diffReport, operationsSources, config, func(opInfo diffwalk.OpInfo, methodDiff *diff.MethodDiff) {
		if methodDiff.OperationIDDiff == nil {
			return
		}

		baseSource, revisionSource := location.OperationFieldSources(operationsSources, methodDiff, "operationId")

		if methodDiff.OperationIDDiff.From == nil || methodDiff.OperationIDDiff.From == "" {
			result = append(result, opInfo.NewApiChange(
				APIOperationIdAddId,
				[]any{methodDiff.Revision.OperationID},
				"",
			).WithSources(nil, revisionSource))
			return
		}

		// the change carries the operationId that was removed, which only the
		// base operation has
		result = append(result, opInfo.NewApiChangeFromBase(
			APIOperationIdRemovedId,
			[]any{methodDiff.Base.OperationID, methodDiff.Revision.OperationID},
			"",
		).WithSources(baseSource, nil))
	})
	return result
}
