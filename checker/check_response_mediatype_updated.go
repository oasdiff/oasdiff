package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseMediaTypeRemovedId = "response-media-type-removed"
	ResponseMediaTypeAddedId   = "response-media-type-added"
)

func ResponseMediaTypeUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedOperations(diffReport, operationsSources, config, func(opInfo diffwalk.OpInfo, methodDiff *diff.MethodDiff) {
		if methodDiff.ResponsesDiff == nil {
			return
		}
		if methodDiff.ResponsesDiff.Modified == nil {
			return
		}
		for responseStatus, responsesDiff := range methodDiff.ResponsesDiff.Modified {
			if responsesDiff.ContentDiff == nil {
				continue
			}
			for _, mediaType := range responsesDiff.ContentDiff.MediaTypeDeleted {
				baseSource := location.MediaTypeSource(operationsSources, methodDiff.Base, responsesDiff.Base, mediaType)
				result = append(result, opInfo.NewApiChange(
					ResponseMediaTypeRemovedId,
					[]any{mediaType, responseStatus},
					"",
				).WithSources(baseSource, nil))
			}
			for _, mediaType := range responsesDiff.ContentDiff.MediaTypeAdded {
				revisionSource := location.MediaTypeSource(operationsSources, methodDiff.Revision, responsesDiff.Revision, mediaType)
				result = append(result, opInfo.NewApiChange(
					ResponseMediaTypeAddedId,
					[]any{mediaType, responseStatus},
					"",
				).WithSources(nil, revisionSource))
			}
		}
	})
	return result
}
