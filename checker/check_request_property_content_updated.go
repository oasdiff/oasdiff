package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyContentSchemaAddedId      = "request-body-content-schema-added"
	RequestBodyContentSchemaRemovedId    = "request-body-content-schema-removed"
	RequestBodyContentMediaTypeChangedId = "request-body-content-media-type-changed"
	RequestBodyContentEncodingChangedId  = "request-body-content-encoding-changed"

	RequestPropertyContentSchemaAddedId      = "request-property-content-schema-added"
	RequestPropertyContentSchemaRemovedId    = "request-property-content-schema-removed"
	RequestPropertyContentMediaTypeChangedId = "request-property-content-media-type-changed"
	RequestPropertyContentEncodingChangedId  = "request-property-content-encoding-changed"
)

func RequestPropertyContentUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		result = append(result, bodySingleSchemaKeywordChanges(info, DirectionRequest, contentSchemaKeyword)...)

		if info.SchemaDiff.ContentMediaTypeDiff != nil {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "contentMediaType")
			d := info.SchemaDiff.ContentMediaTypeDiff
			result = append(result, info.NewChange(RequestBodyContentMediaTypeChangedId, []any{d.From, d.To}, "").
				WithSources(baseSource, revisionSource))
		}

		if info.SchemaDiff.ContentEncodingDiff != nil {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "contentEncoding")
			d := info.SchemaDiff.ContentEncodingDiff
			result = append(result, info.NewChange(RequestBodyContentEncodingChangedId, []any{d.From, d.To}, "").
				WithSources(baseSource, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			propName := p.FullName()

			result = append(result, propertySingleSchemaKeywordChanges(p, DirectionRequest, contentSchemaKeyword)...)

			if p.PropertyDiff.ContentMediaTypeDiff != nil {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "contentMediaType")
				d := p.PropertyDiff.ContentMediaTypeDiff
				result = append(result, p.NewChange(RequestPropertyContentMediaTypeChangedId, []any{propName, d.From, d.To}, "").
					WithSources(propBaseSource, propRevisionSource))
			}

			if p.PropertyDiff.ContentEncodingDiff != nil {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "contentEncoding")
				d := p.PropertyDiff.ContentEncodingDiff
				result = append(result, p.NewChange(RequestPropertyContentEncodingChangedId, []any{propName, d.From, d.To}, "").
					WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
