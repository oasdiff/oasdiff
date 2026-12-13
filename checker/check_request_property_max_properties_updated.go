package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyMaxPropertiesDecreasedId             = "request-body-max-properties-decreased"
	RequestBodyMaxPropertiesIncreasedId             = "request-body-max-properties-increased"
	RequestPropertyMaxPropertiesDecreasedId         = "request-property-max-properties-decreased"
	RequestReadOnlyPropertyMaxPropertiesDecreasedId = "request-read-only-property-max-properties-decreased"
	RequestPropertyMaxPropertiesIncreasedId         = "request-property-max-properties-increased"
)

func RequestPropertyMaxPropertiesUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if maxPropertiesDiff := info.SchemaDiff.MaxPropsDiff; maxPropertiesDiff != nil &&
			maxPropertiesDiff.From != nil &&
			maxPropertiesDiff.To != nil {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "maxProperties")
			if bound.Decreased(maxPropertiesDiff) {
				result = append(result, info.NewChange(
					RequestBodyMaxPropertiesDecreasedId,
					[]any{maxPropertiesDiff.To},
					"",
				).WithSources(baseSource, revisionSource))
			} else {
				result = append(result, info.NewChange(
					RequestBodyMaxPropertiesIncreasedId,
					[]any{maxPropertiesDiff.From, maxPropertiesDiff.To},
					"",
				).WithSources(baseSource, revisionSource))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			maxPropertiesDiff := p.PropertyDiff.MaxPropsDiff
			if maxPropertiesDiff == nil {
				return
			}
			if maxPropertiesDiff.From == nil ||
				maxPropertiesDiff.To == nil {
				return
			}

			propName := p.FullName()
			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "maxProperties")

			if bound.Decreased(maxPropertiesDiff) {

				id := RequestPropertyMaxPropertiesDecreasedId

				if p.PropertyDiff.Revision.ReadOnly {
					id = RequestReadOnlyPropertyMaxPropertiesDecreasedId
				}

				result = append(result, p.NewChange(
					id,
					[]any{propName, maxPropertiesDiff.To},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			} else {
				result = append(result, p.NewChange(
					RequestPropertyMaxPropertiesIncreasedId,
					[]any{propName, maxPropertiesDiff.From, maxPropertiesDiff.To},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
