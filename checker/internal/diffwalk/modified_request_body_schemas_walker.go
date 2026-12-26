package diffwalk

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/oasdiff/oasdiff/diff"
)

// WalkModifiedRequestBodySchemas invokes processor for each modified
// request-body media type.
func WalkModifiedRequestBodySchemas(
	diffReport *diff.Comparison,
	config *model.Config,
	processor func(info MediaTypeInfo),
) {
	WalkModifiedOperations(diffReport, config, func(o OpInfo, methodDiff *diff.MethodDiff) {
		if methodDiff.RequestBodyDiff == nil || methodDiff.RequestBodyDiff.ContentDiff == nil {
			return
		}
		base, revision := requestBodyContent(methodDiff.Base), requestBodyContent(methodDiff.Revision)
		for mediaType, mediaTypeDiff := range methodDiff.RequestBodyDiff.ContentDiff.MediaTypeModified {
			walkMediaTypeSchemas(mediaTypeDiff, rules.DirectionRequest, MediaTypeInfo{
				OpInfo:           o,
				MediaType:        mediaType,
				MediaTypeDetails: mediaTypeDetails(mediaType, base, revision),
			}, processor)
		}
	})
}

// requestBodyContent returns the media types of the operation's request body,
// or nil if it has none.
func requestBodyContent(operation *openapi3.Operation) openapi3.Content {
	if operation == nil || operation.RequestBody == nil || operation.RequestBody.Value == nil {
		return nil
	}
	return operation.RequestBody.Value.Content
}
