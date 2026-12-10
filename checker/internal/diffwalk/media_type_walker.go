package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// modifiedSchemaPresentBothSides reports whether a schema changed on both
// sides. The checks built on these walkers dereference Base and Revision
// unconditionally, so a one-sided schema would panic; those cases are
// MediaTypeSchemaExistenceCheck's to report.
func modifiedSchemaPresentBothSides(d *diff.SchemaDiff) bool {
	return d != nil && d.Base != nil && d.Revision != nil
}

// itemSchemaDetail marks a change under a media type's itemSchema (OpenAPI 3.2,
// one item of a streamed body). Unconditional, unlike the media-type detail:
// these are the body-schema checks, whose messages talk about the body, so
// without it a streamed item reads as the body itself.
const itemSchemaDetail = "(item schema)"

// walkMediaTypeSchemas invokes processor for each of a media type's changed
// schemas: the body schema, then the OpenAPI 3.2 itemSchema. Checks built on
// the walkers cover streamed items without knowing about them, which is what
// keeps the two in step as checks are added.
func walkMediaTypeSchemas(mediaTypeDiff *diff.MediaTypeDiff, info MediaTypeInfo, processor func(info MediaTypeInfo)) {
	mediaTypeDetails := info.MediaTypeDetails

	if modifiedSchemaPresentBothSides(mediaTypeDiff.SchemaDiff) {
		info.SchemaDiff = mediaTypeDiff.SchemaDiff
		processor(info)
	}

	if modifiedSchemaPresentBothSides(mediaTypeDiff.ItemSchemaDiff) {
		info.SchemaDiff = mediaTypeDiff.ItemSchemaDiff
		info.MediaTypeDetails = model.CombineDetails(mediaTypeDetails, itemSchemaDetail)
		processor(info)
	}
}

// ModifiedRequestBodySchemas invokes processor for each modified
// request-body media type.
func ModifiedRequestBodySchemas(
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

// ModifiedResponseSchemas mirrors ModifiedRequestBodySchemas for
// response bodies, setting ResponseStatus on the info it passes.
func ModifiedResponseSchemas(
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
