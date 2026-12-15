package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	APITagRemovedId = "api-tag-removed"
	APITagAddedId   = "api-tag-added"
)

func APITagUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedOperations(diffReport, operationsSources, config, func(opInfo diffwalk.OpInfo, methodDiff *diff.MethodDiff) {
		if methodDiff.TagsDiff == nil {
			return
		}

		fieldBase, fieldRevision := location.OperationFieldSources(operationsSources, methodDiff, "tags")

		for _, tag := range methodDiff.TagsDiff.Deleted {
			result = append(result, opInfo.NewApiChangeFromBase(
				APITagRemovedId,
				[]any{tag},
				"",
			).WithSources(location.SequenceItemSource(operationsSources, methodDiff.Base, "tags", tag, fieldBase), nil))
		}

		for _, tag := range methodDiff.TagsDiff.Added {
			// with the operationId of the base, as api-tag-removed has
			result = append(result, opInfo.NewApiChangeFromBase(
				APITagAddedId,
				[]any{tag},
				"",
			).WithSources(nil, location.SequenceItemSource(operationsSources, methodDiff.Revision, "tags", tag, fieldRevision)))
		}
	})
	return result
}
