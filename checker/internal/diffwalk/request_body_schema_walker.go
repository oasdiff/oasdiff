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
	if diffReport == nil || diffReport.PathsDiff == nil {
		return
	}

	for path, pathItem := range diffReport.PathsDiff.Modified {
		if pathItem.OperationsDiff == nil {
			continue
		}
		for method, methodDiff := range pathItem.OperationsDiff.Modified {
			if methodDiff.RequestBodyDiff == nil ||
				methodDiff.RequestBodyDiff.ContentDiff == nil ||
				methodDiff.RequestBodyDiff.ContentDiff.MediaTypeModified == nil {
				continue
			}
			modifiedMediaTypes := methodDiff.RequestBodyDiff.ContentDiff.MediaTypeModified
			for mediaType, mediaTypeDiff := range modifiedMediaTypes {
				walkMediaTypeSchemas(mediaTypeDiff, MediaTypeInfo{
					direction:         rules.DirectionRequest,
					OperationPath:     path,
					Method:            method,
					MethodDiff:        methodDiff,
					MediaType:         mediaType,
					MediaTypeDetails:  formatMediaTypeDetails(mediaType, len(modifiedMediaTypes)),
					Config:            config,
					OperationsSources: operationsSources,
				}, processor)
			}
		}
	}
}
