package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/oasdiff/oasdiff/diff"
)

// WalkModifiedRequestBodySchemas invokes processor for each modified
// request-body media type.
func WalkModifiedRequestBodySchemas(
	diffReport *diff.Diff,
	operationsSources diff.OperationsSourcesMap,
	config *model.Config,
	processor func(info MediaTypeInfo),
) {
	WalkModifiedOperations(diffReport, operationsSources, config, func(o OpInfo, methodDiff *diff.MethodDiff) {
		if methodDiff.RequestBodyDiff == nil || methodDiff.RequestBodyDiff.ContentDiff == nil {
			return
		}
		modifiedMediaTypes := methodDiff.RequestBodyDiff.ContentDiff.MediaTypeModified
		for mediaType, mediaTypeDiff := range modifiedMediaTypes {
			walkMediaTypeSchemas(mediaTypeDiff, MediaTypeInfo{
				direction:        rules.DirectionRequest,
				OpInfo:           o,
				MediaType:        mediaType,
				MediaTypeDetails: formatMediaTypeDetails(mediaType, len(modifiedMediaTypes)),
			}, processor)
		}
	})
}
