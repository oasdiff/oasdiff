package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyMediaTypeAddedId   = "request-body-media-type-added"
	RequestBodyMediaTypeRemovedId = "request-body-media-type-removed"
)

func RequestBodyMediaTypeChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	if diffReport.PathsDiff == nil {
		return result
	}
	for path, pathItem := range diffReport.PathsDiff.Modified {
		if pathItem.OperationsDiff == nil {
			continue
		}
		for operation, methodDiff := range pathItem.OperationsDiff.Modified {
			if methodDiff.RequestBodyDiff == nil ||
				methodDiff.RequestBodyDiff.ContentDiff == nil ||
				methodDiff.RequestBodyDiff.ContentDiff.MediaTypeModified == nil {
				continue
			}

			opInfo := diffwalk.NewOpInfoFromDiff(config, methodDiff, operationsSources, operation, path)

			addedMediaTypes := methodDiff.RequestBodyDiff.ContentDiff.MediaTypeAdded
			for _, mediaType := range addedMediaTypes {
				revisionSource := location.RequestBodyMediaTypeSource(operationsSources, methodDiff.Revision, mediaType)
				result = append(result, opInfo.NewApiChange(
					RequestBodyMediaTypeAddedId,
					[]any{mediaType},
					"",
				).WithSources(nil, revisionSource))
			}

			removedMediaTypes := methodDiff.RequestBodyDiff.ContentDiff.MediaTypeDeleted
			for _, mediaType := range removedMediaTypes {
				baseSource := location.RequestBodyMediaTypeSource(operationsSources, methodDiff.Base, mediaType)
				result = append(result, opInfo.NewApiChange(
					RequestBodyMediaTypeRemovedId,
					[]any{mediaType},
					"",
				).WithSources(baseSource, nil))
			}
		}
	}
	return result
}
