package diffwalk

import (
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

// walkMediaTypeSchemas invokes processor for each of a media type's changed
// schemas: the body schema, then the OpenAPI 3.2 itemSchema. Checks built on
// the walkers cover streamed items without knowing about them, which is what
// keeps the two in step as checks are added.
func walkMediaTypeSchemas(mediaTypeDiff *diff.MediaTypeDiff, info MediaTypeInfo, processor func(info MediaTypeInfo)) {
	if modifiedSchemaPresentBothSides(mediaTypeDiff.SchemaDiff) {
		info.SchemaDiff = mediaTypeDiff.SchemaDiff
		info.referrers = schemawalk.LazyReferrers(info.SchemaDiff)
		processor(info)
	}

	if modifiedSchemaPresentBothSides(mediaTypeDiff.ItemSchemaDiff) {
		info.SchemaDiff = mediaTypeDiff.ItemSchemaDiff
		info.referrers = schemawalk.LazyReferrers(info.SchemaDiff)
		info.itemSchema = true
		processor(info)
	}
}
