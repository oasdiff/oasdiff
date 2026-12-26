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

func RequestBodyMediaTypeChangedCheck(diffReport *diff.Comparison, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedOperations(diffReport, config, func(opInfo diffwalk.OpInfo, methodDiff *diff.MethodDiff) {
		if methodDiff.RequestBodyDiff == nil ||
			methodDiff.RequestBodyDiff.ContentDiff == nil ||
			methodDiff.RequestBodyDiff.ContentDiff.MediaTypeModified == nil {
			return
		}

		addedMediaTypes := methodDiff.RequestBodyDiff.ContentDiff.MediaTypeAdded
		for _, mediaType := range addedMediaTypes {
			revisionSource := location.RequestBodyMediaTypeSource(methodDiff.Revision, mediaType)
			result = append(result, opInfo.NewChange(
				RequestBodyMediaTypeAddedId,
				[]any{mediaType},
				"",
			).WithSources(nil, revisionSource))
		}

		removedMediaTypes := methodDiff.RequestBodyDiff.ContentDiff.MediaTypeDeleted
		for _, mediaType := range removedMediaTypes {
			baseSource := location.RequestBodyMediaTypeSource(methodDiff.Base, mediaType)
			result = append(result, opInfo.NewChange(
				RequestBodyMediaTypeRemovedId,
				[]any{mediaType},
				"",
			).WithSources(baseSource, nil))
		}
	})
	return result
}
