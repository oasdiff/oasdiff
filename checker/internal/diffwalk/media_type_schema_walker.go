package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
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
		info.referrers = schemawalk.LazyReferrers(info.SchemaDiff)
		processor(info)
	}

	if modifiedSchemaPresentBothSides(mediaTypeDiff.ItemSchemaDiff) {
		info.SchemaDiff = mediaTypeDiff.ItemSchemaDiff
		info.referrers = schemawalk.LazyReferrers(info.SchemaDiff)
		info.MediaTypeDetails = model.CombineDetails(mediaTypeDetails, itemSchemaDetail)
		processor(info)
	}
}

// formatMediaTypeDetails returns media type context for messages.
// Returns empty string if only one media type exists to keep messages concise.
func formatMediaTypeDetails(mediaType string, totalMediaTypes int) string {
	if totalMediaTypes <= 1 {
		return ""
	}
	return "(media type: " + mediaType + ")"
}
