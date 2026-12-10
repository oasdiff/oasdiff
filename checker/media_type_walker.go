package checker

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
func walkMediaTypeSchemas(mediaTypeDiff *diff.MediaTypeDiff, info mediaTypeInfo, processor func(info mediaTypeInfo)) {
	mediaTypeDetails := info.mediaTypeDetails

	if modifiedSchemaPresentBothSides(mediaTypeDiff.SchemaDiff) {
		info.schemaDiff = mediaTypeDiff.SchemaDiff
		processor(info)
	}

	if modifiedSchemaPresentBothSides(mediaTypeDiff.ItemSchemaDiff) {
		info.schemaDiff = mediaTypeDiff.ItemSchemaDiff
		info.mediaTypeDetails = model.CombineDetails(mediaTypeDetails, itemSchemaDetail)
		processor(info)
	}
}

// walkModifiedRequestBodySchemas invokes processor for each modified
// request-body media type.
func walkModifiedRequestBodySchemas(
	diffReport *diff.Diff,
	operationsSources diff.OperationsSourcesMap,
	config *Config,
	processor func(info mediaTypeInfo),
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
				walkMediaTypeSchemas(mediaTypeDiff, mediaTypeInfo{
					path:              path,
					method:            method,
					methodDiff:        methodDiff,
					mediaType:         mediaType,
					mediaTypeDetails:  formatMediaTypeDetails(mediaType, len(modifiedMediaTypes)),
					config:            config,
					operationsSources: operationsSources,
				}, processor)
			}
		}
	}
}

// walkModifiedResponseSchemas mirrors walkModifiedRequestBodySchemas for
// response bodies, setting responseStatus on the info it passes.
func walkModifiedResponseSchemas(
	diffReport *diff.Diff,
	operationsSources diff.OperationsSourcesMap,
	config *Config,
	processor func(info mediaTypeInfo),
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
					walkMediaTypeSchemas(mediaTypeDiff, mediaTypeInfo{
						path:              path,
						method:            method,
						responseStatus:    responseStatus,
						methodDiff:        methodDiff,
						mediaType:         mediaType,
						mediaTypeDetails:  formatMediaTypeDetails(mediaType, len(modifiedMediaTypes)),
						config:            config,
						operationsSources: operationsSources,
					}, processor)
				}
			}
		}
	}
}
