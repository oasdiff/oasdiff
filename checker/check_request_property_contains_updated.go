package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyContainsAddedId            = "request-body-contains-added"
	RequestBodyContainsRemovedId          = "request-body-contains-removed"
	RequestBodyMinContainsIncreasedId     = "request-body-min-contains-increased"
	RequestBodyMinContainsDecreasedId     = "request-body-min-contains-decreased"
	RequestBodyMaxContainsIncreasedId     = "request-body-max-contains-increased"
	RequestBodyMaxContainsDecreasedId     = "request-body-max-contains-decreased"
	RequestPropertyContainsAddedId        = "request-property-contains-added"
	RequestPropertyContainsRemovedId      = "request-property-contains-removed"
	RequestPropertyMinContainsIncreasedId = "request-property-min-contains-increased"
	RequestPropertyMinContainsDecreasedId = "request-property-min-contains-decreased"
	RequestPropertyMaxContainsIncreasedId = "request-property-max-contains-increased"
	RequestPropertyMaxContainsDecreasedId = "request-property-max-contains-decreased"
)

func RequestPropertyContainsUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		result = append(result, bodySingleSchemaKeywordChanges(info, DirectionRequest, containsKeyword)...)

		if d := info.SchemaDiff.MinContainsDiff; d != nil && d.From != nil && d.To != nil {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "minContains")
			if bound.Increased(d) {
				result = append(result, info.NewChange(RequestBodyMinContainsIncreasedId, []any{d.From, d.To}, "").
					WithSources(baseSource, revisionSource))
			}
			if bound.Decreased(d) {
				result = append(result, info.NewChange(RequestBodyMinContainsDecreasedId, []any{d.From, d.To}, "").
					WithSources(baseSource, revisionSource))
			}
		}

		if d := info.SchemaDiff.MaxContainsDiff; d != nil && d.From != nil && d.To != nil {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "maxContains")
			if bound.Increased(d) {
				result = append(result, info.NewChange(RequestBodyMaxContainsIncreasedId, []any{d.From, d.To}, "").
					WithSources(baseSource, revisionSource))
			}
			if bound.Decreased(d) {
				result = append(result, info.NewChange(RequestBodyMaxContainsDecreasedId, []any{d.From, d.To}, "").
					WithSources(baseSource, revisionSource))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			propName := p.FullName()

			result = append(result, propertySingleSchemaKeywordChanges(p, DirectionRequest, containsKeyword)...)

			if d := p.PropertyDiff.MinContainsDiff; d != nil && d.From != nil && d.To != nil {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "minContains")
				if bound.Increased(d) {
					result = append(result, p.NewChange(RequestPropertyMinContainsIncreasedId, []any{propName, d.From, d.To}, "").
						WithSources(propBaseSource, propRevisionSource))
				}
				if bound.Decreased(d) {
					result = append(result, p.NewChange(RequestPropertyMinContainsDecreasedId, []any{propName, d.From, d.To}, "").
						WithSources(propBaseSource, propRevisionSource))
				}
			}

			if d := p.PropertyDiff.MaxContainsDiff; d != nil && d.From != nil && d.To != nil {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "maxContains")
				if bound.Increased(d) {
					result = append(result, p.NewChange(RequestPropertyMaxContainsIncreasedId, []any{propName, d.From, d.To}, "").
						WithSources(propBaseSource, propRevisionSource))
				}
				if bound.Decreased(d) {
					result = append(result, p.NewChange(RequestPropertyMaxContainsDecreasedId, []any{propName, d.From, d.To}, "").
						WithSources(propBaseSource, propRevisionSource))
				}
			}
		})
	})

	return result
}
