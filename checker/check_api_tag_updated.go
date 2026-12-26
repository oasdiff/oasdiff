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

func APITagUpdatedCheck(diffReport *diff.Comparison, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedOperations(diffReport, config, func(opInfo diffwalk.OpInfo, methodDiff *diff.MethodDiff) {
		if methodDiff.TagsDiff == nil {
			return
		}

		fieldBase, fieldRevision := location.OperationFieldSources(methodDiff, "tags")

		for _, tag := range methodDiff.TagsDiff.Deleted {
			result = append(result, opInfo.NewChange(
				APITagRemovedId,
				[]any{tag},
				"",
			).WithSources(location.SequenceItemSource(methodDiff.Base, "tags", tag, fieldBase), nil))
		}

		for _, tag := range methodDiff.TagsDiff.Added {
			result = append(result, opInfo.NewChange(
				APITagAddedId,
				[]any{tag},
				"",
			).WithSources(nil, location.SequenceItemSource(methodDiff.Revision, "tags", tag, fieldRevision)))
		}
	})
	return result
}
