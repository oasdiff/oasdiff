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
	if diffReport.PathsDiff == nil {
		return result
	}
	for path, pathItem := range diffReport.PathsDiff.Modified {
		if pathItem.OperationsDiff == nil {
			continue
		}
		for operation, methodDiff := range pathItem.OperationsDiff.Modified {
			if methodDiff.ResponsesDiff == nil {
				continue
			}
			if methodDiff.ResponsesDiff.Modified == nil {
				continue
			}
			opInfo := diffwalk.NewOpInfoFromDiff(config, methodDiff, operationsSources, operation, path)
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
		}
	}
	return result
}
