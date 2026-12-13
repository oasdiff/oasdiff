package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyMinPropertiesDecreasedId     = "response-body-min-properties-decreased"
	ResponsePropertyMinPropertiesDecreasedId = "response-property-min-properties-decreased"
)

func ResponsePropertyMinPropertiesDecreasedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if minPropertiesDiff := info.SchemaDiff.MinPropsDiff; minPropertiesDiff != nil &&
			!bound.UintUnset(minPropertiesDiff) && bound.Decreased(minPropertiesDiff) {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "minProperties")
			result = append(result, info.NewChange(
				ResponseBodyMinPropertiesDecreasedId,
				[]any{minPropertiesDiff.From, minPropertiesDiff.To},
				"",
			).WithSources(baseSource, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			minPropertiesDiff := p.PropertyDiff.MinPropsDiff
			if minPropertiesDiff == nil || bound.UintUnset(minPropertiesDiff) {
				return
			}
			if !bound.Decreased(minPropertiesDiff) {
				return
			}

			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "minProperties")
			result = append(result, p.NewChange(
				ResponsePropertyMinPropertiesDecreasedId,
				[]any{p.FullName(), minPropertiesDiff.From, minPropertiesDiff.To, info.ResponseStatus},
				"",
			).WithSources(propBaseSource, propRevisionSource))
		})
	})

	return result
}
