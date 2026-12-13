package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyContentSchemaAddedId      = "response-body-content-schema-added"
	ResponseBodyContentSchemaRemovedId    = "response-body-content-schema-removed"
	ResponseBodyContentMediaTypeChangedId = "response-body-content-media-type-changed"
	ResponseBodyContentEncodingChangedId  = "response-body-content-encoding-changed"

	ResponsePropertyContentSchemaAddedId      = "response-property-content-schema-added"
	ResponsePropertyContentSchemaRemovedId    = "response-property-content-schema-removed"
	ResponsePropertyContentMediaTypeChangedId = "response-property-content-media-type-changed"
	ResponsePropertyContentEncodingChangedId  = "response-property-content-encoding-changed"
)

func ResponsePropertyContentUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		result = append(result, bodySingleSchemaKeywordChanges(info, DirectionResponse, contentSchemaKeyword)...)

		if info.SchemaDiff.ContentMediaTypeDiff != nil {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "contentMediaType")
			d := info.SchemaDiff.ContentMediaTypeDiff
			result = append(result, info.NewChange(ResponseBodyContentMediaTypeChangedId, []any{d.From, d.To, info.ResponseStatus}, "").
				WithSources(baseSource, revisionSource))
		}

		if info.SchemaDiff.ContentEncodingDiff != nil {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "contentEncoding")
			d := info.SchemaDiff.ContentEncodingDiff
			result = append(result, info.NewChange(ResponseBodyContentEncodingChangedId, []any{d.From, d.To, info.ResponseStatus}, "").
				WithSources(baseSource, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			propName := p.FullName()

			result = append(result, propertySingleSchemaKeywordChanges(p, DirectionResponse, contentSchemaKeyword)...)

			if p.PropertyDiff.ContentMediaTypeDiff != nil {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "contentMediaType")
				d := p.PropertyDiff.ContentMediaTypeDiff
				result = append(result, p.NewChange(ResponsePropertyContentMediaTypeChangedId, []any{propName, d.From, d.To, info.ResponseStatus}, "").
					WithSources(propBaseSource, propRevisionSource))
			}

			if p.PropertyDiff.ContentEncodingDiff != nil {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "contentEncoding")
				d := p.PropertyDiff.ContentEncodingDiff
				result = append(result, p.NewChange(ResponsePropertyContentEncodingChangedId, []any{propName, d.From, d.To, info.ResponseStatus}, "").
					WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
