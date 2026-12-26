package diffwalk

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/oasdiff/oasdiff/diff"
)

// WalkModifiedResponseSchemas mirrors WalkModifiedRequestBodySchemas for
// response bodies, setting ResponseStatus on the info it passes.
func WalkModifiedResponseSchemas(
	diffReport *diff.Comparison,
	config *model.Config,
	processor func(info MediaTypeInfo),
) {
	walkModifiedResponses(diffReport, config, func(o OpInfo, responseStatus string, responseDiff *diff.ResponseDiff) {
		if responseDiff.ContentDiff == nil {
			return
		}
		for mediaType, mediaTypeDiff := range responseDiff.ContentDiff.MediaTypeModified {
			walkMediaTypeSchemas(mediaTypeDiff, rules.DirectionResponse, MediaTypeInfo{
				OpInfo:           o,
				ResponseStatus:   responseStatus,
				MediaType:        mediaType,
				MediaTypeDetails: mediaTypeDetails(mediaType, responseContent(responseDiff.Base), responseContent(responseDiff.Revision)),
			}, processor)
		}
	})
}

// responseContent returns the media types of the response, or nil if there
// is no response.
func responseContent(response *openapi3.Response) openapi3.Content {
	if response == nil {
		return nil
	}
	return response.Content
}
