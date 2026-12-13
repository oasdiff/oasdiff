package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyMinPropertiesIncreasedId     = "request-body-min-properties-increased"
	RequestPropertyMinPropertiesIncreasedId = "request-property-min-properties-increased"
)

func RequestPropertyMinPropertiesIncreasedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if minPropertiesDiff := info.SchemaDiff.MinPropsDiff; minPropertiesDiff != nil &&
			!bound.UintSet(minPropertiesDiff) && bound.Increased(minPropertiesDiff) {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "minProperties")
			result = append(result, info.NewChange(
				RequestBodyMinPropertiesIncreasedId,
				[]any{minPropertiesDiff.To},
				"",
			).WithSources(baseSource, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			minPropertiesDiff := p.PropertyDiff.MinPropsDiff
			if minPropertiesDiff == nil || bound.UintSet(minPropertiesDiff) {
				return
			}
			if !bound.Increased(minPropertiesDiff) {
				return
			}

			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "minProperties")
			result = append(result, p.NewChange(
				RequestPropertyMinPropertiesIncreasedId,
				[]any{p.FullName(), minPropertiesDiff.To},
				"",
			).WithSources(propBaseSource, propRevisionSource))
		})
	})

	return result
}
