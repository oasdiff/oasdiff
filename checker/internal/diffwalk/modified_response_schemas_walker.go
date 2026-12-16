package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/oasdiff/oasdiff/diff"
)

// WalkModifiedResponseSchemas mirrors WalkModifiedRequestBodySchemas for
// response bodies, setting ResponseStatus on the info it passes.
func WalkModifiedResponseSchemas(
	diffReport *diff.Diff,
	operationsSources diff.OperationsSourcesMap,
	config *model.Config,
	processor func(info MediaTypeInfo),
) {
	walkModifiedResponses(diffReport, operationsSources, config, func(o OpInfo, responseStatus string, responseDiff *diff.ResponseDiff) {
		if responseDiff.ContentDiff == nil {
			return
		}
		modifiedMediaTypes := responseDiff.ContentDiff.MediaTypeModified
		for mediaType, mediaTypeDiff := range modifiedMediaTypes {
			walkMediaTypeSchemas(mediaTypeDiff, MediaTypeInfo{
				direction:        rules.DirectionResponse,
				OpInfo:           o,
				ResponseStatus:   responseStatus,
				MediaType:        mediaType,
				MediaTypeDetails: formatMediaTypeDetails(mediaType, len(modifiedMediaTypes)),
			}, processor)
		}
	})
}
