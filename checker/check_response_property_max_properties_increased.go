package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyMaxPropertiesIncreasedId     = "response-body-max-properties-increased"
	ResponsePropertyMaxPropertiesIncreasedId = "response-property-max-properties-increased"
)

func ResponsePropertyMaxPropertiesIncreasedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if maxPropertiesDiff := info.SchemaDiff.MaxPropsDiff; maxPropertiesDiff != nil &&
			maxPropertiesDiff.From != nil &&
			maxPropertiesDiff.To != nil &&
			bound.Increased(maxPropertiesDiff) {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "maxProperties")
			result = append(result, info.NewChange(
				ResponseBodyMaxPropertiesIncreasedId,
				[]any{maxPropertiesDiff.From, maxPropertiesDiff.To},
				"",
			).WithSources(baseSource, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			maxPropertiesDiff := p.PropertyDiff.MaxPropsDiff
			if maxPropertiesDiff == nil {
				return
			}
			if maxPropertiesDiff.To == nil ||
				maxPropertiesDiff.From == nil {
				return
			}
			if !bound.Increased(maxPropertiesDiff) {
				return
			}

			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "maxProperties")
			result = append(result, p.NewChange(
				ResponsePropertyMaxPropertiesIncreasedId,
				[]any{p.FullName(), maxPropertiesDiff.From, maxPropertiesDiff.To, info.ResponseStatus},
				"",
			).WithSources(propBaseSource, propRevisionSource))
		})
	})

	return result
}
