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

		// a removed id is reported on the base operation, which has it
		op := opInfo.OnBase()
		id := APIOperationIdRemovedId
		args := []any{methodDiff.Base.OperationID, methodDiff.Revision.OperationID}
		if methodDiff.OperationIDDiff.From == nil || methodDiff.OperationIDDiff.From == "" {
			id = APIOperationIdAddId
			op = opInfo
			args = []any{methodDiff.Revision.OperationID}
			baseSource = nil
		} else {
			revisionSource = nil
		}

		result = append(result, op.NewApiChange(
			id,
			args,
			"",
		).WithSources(baseSource, revisionSource))
	})
	return result
}
