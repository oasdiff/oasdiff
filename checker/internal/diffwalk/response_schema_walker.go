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
	if diffReport == nil || diffReport.PathsDiff == nil {
		return
	}

	for path, pathItem := range diffReport.PathsDiff.Modified {
		if pathItem.OperationsDiff == nil {
			continue
		}
		for method, methodDiff := range pathItem.OperationsDiff.Modified {
			if methodDiff.ResponsesDiff == nil || methodDiff.ResponsesDiff.Modified == nil {
				continue
			}
			for responseStatus, responseDiff := range methodDiff.ResponsesDiff.Modified {
				if responseDiff.ContentDiff == nil || responseDiff.ContentDiff.MediaTypeModified == nil {
					continue
				}
				modifiedMediaTypes := responseDiff.ContentDiff.MediaTypeModified
				for mediaType, mediaTypeDiff := range modifiedMediaTypes {
					walkMediaTypeSchemas(mediaTypeDiff, MediaTypeInfo{
						direction:         rules.DirectionResponse,
						OperationPath:     path,
						Method:            method,
						ResponseStatus:    responseStatus,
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
}
