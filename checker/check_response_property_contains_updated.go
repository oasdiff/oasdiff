package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyContainsAddedId            = "response-body-contains-added"
	ResponseBodyContainsRemovedId          = "response-body-contains-removed"
	ResponseBodyMinContainsIncreasedId     = "response-body-min-contains-increased"
	ResponseBodyMinContainsDecreasedId     = "response-body-min-contains-decreased"
	ResponseBodyMaxContainsIncreasedId     = "response-body-max-contains-increased"
	ResponseBodyMaxContainsDecreasedId     = "response-body-max-contains-decreased"
	ResponsePropertyContainsAddedId        = "response-property-contains-added"
	ResponsePropertyContainsRemovedId      = "response-property-contains-removed"
	ResponsePropertyMinContainsIncreasedId = "response-property-min-contains-increased"
	ResponsePropertyMinContainsDecreasedId = "response-property-min-contains-decreased"
	ResponsePropertyMaxContainsIncreasedId = "response-property-max-contains-increased"
	ResponsePropertyMaxContainsDecreasedId = "response-property-max-contains-decreased"
)

func ResponsePropertyContainsUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		result = append(result, bodySingleSchemaKeywordChanges(info, DirectionResponse, containsKeyword)...)

		if d := info.SchemaDiff.MinContainsDiff; d != nil && d.From != nil && d.To != nil {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "minContains")
			if bound.Increased(d) {
				result = append(result, info.NewChange(ResponseBodyMinContainsIncreasedId, []any{d.From, d.To, info.ResponseStatus}, "").
					WithSources(baseSource, revisionSource))
			}
			if bound.Decreased(d) {
				result = append(result, info.NewChange(ResponseBodyMinContainsDecreasedId, []any{d.From, d.To, info.ResponseStatus}, "").
					WithSources(baseSource, revisionSource))
			}
		}

		if d := info.SchemaDiff.MaxContainsDiff; d != nil && d.From != nil && d.To != nil {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "maxContains")
			if bound.Increased(d) {
				result = append(result, info.NewChange(ResponseBodyMaxContainsIncreasedId, []any{d.From, d.To, info.ResponseStatus}, "").
					WithSources(baseSource, revisionSource))
			}
			if bound.Decreased(d) {
				result = append(result, info.NewChange(ResponseBodyMaxContainsDecreasedId, []any{d.From, d.To, info.ResponseStatus}, "").
					WithSources(baseSource, revisionSource))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			propName := p.FullName()

			result = append(result, propertySingleSchemaKeywordChanges(p, DirectionResponse, containsKeyword)...)

			if d := p.PropertyDiff.MinContainsDiff; d != nil && d.From != nil && d.To != nil {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "minContains")
				if bound.Increased(d) {
					result = append(result, p.NewChange(ResponsePropertyMinContainsIncreasedId, []any{propName, d.From, d.To, info.ResponseStatus}, "").
						WithSources(propBaseSource, propRevisionSource))
				}
				if bound.Decreased(d) {
					result = append(result, p.NewChange(ResponsePropertyMinContainsDecreasedId, []any{propName, d.From, d.To, info.ResponseStatus}, "").
						WithSources(propBaseSource, propRevisionSource))
				}
			}

			if d := p.PropertyDiff.MaxContainsDiff; d != nil && d.From != nil && d.To != nil {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "maxContains")
				if bound.Increased(d) {
					result = append(result, p.NewChange(ResponsePropertyMaxContainsIncreasedId, []any{propName, d.From, d.To, info.ResponseStatus}, "").
						WithSources(propBaseSource, propRevisionSource))
				}
				if bound.Decreased(d) {
					result = append(result, p.NewChange(ResponsePropertyMaxContainsDecreasedId, []any{propName, d.From, d.To, info.ResponseStatus}, "").
						WithSources(propBaseSource, propRevisionSource))
				}
			}
		})
	})

	return result
}
