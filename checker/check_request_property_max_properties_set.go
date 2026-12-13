package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyMaxPropertiesSetId     = "request-body-max-properties-set"
	RequestPropertyMaxPropertiesSetId = "request-property-max-properties-set"
)

func RequestPropertyMaxPropertiesSetCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if maxPropertiesDiff := info.SchemaDiff.MaxPropsDiff; maxPropertiesDiff != nil &&
			maxPropertiesDiff.From == nil && maxPropertiesDiff.To != nil {
			_, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "maxProperties")
			result = append(result, info.NewChange(
				RequestBodyMaxPropertiesSetId,
				[]any{maxPropertiesDiff.To},
				boundSetComment,
			).WithSources(nil, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			maxPropertiesDiff := p.PropertyDiff.MaxPropsDiff
			if maxPropertiesDiff == nil || maxPropertiesDiff.From != nil || maxPropertiesDiff.To == nil {
				return
			}

			_, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "maxProperties")
			result = append(result, p.NewChange(
				RequestPropertyMaxPropertiesSetId,
				[]any{p.FullName(), maxPropertiesDiff.To},
				boundSetComment,
			).WithSources(nil, propRevisionSource))
		})
	})

	return result
}
