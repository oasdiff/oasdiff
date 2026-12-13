package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyUniqueItemsSetId       = "request-body-unique-items-set"
	RequestPropertyUniqueItemsSetId   = "request-property-unique-items-set"
	RequestBodyUniqueItemsUnsetId     = "request-body-unique-items-unset"
	RequestPropertyUniqueItemsUnsetId = "request-property-unique-items-unset"
)

func RequestPropertyUniqueItemsUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if uniqueItemsDiff := info.SchemaDiff.UniqueItemsDiff; uniqueItemsDiff != nil {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "uniqueItems")
			if uniqueItemsDiff.To == true {
				result = append(result, info.NewChange(
					RequestBodyUniqueItemsSetId,
					[]any{},
					"",
				).WithSources(baseSource, revisionSource))
			} else {
				result = append(result, info.NewChange(
					RequestBodyUniqueItemsUnsetId,
					[]any{},
					"",
				).WithSources(baseSource, revisionSource))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			uniqueItemsDiff := p.PropertyDiff.UniqueItemsDiff
			if uniqueItemsDiff == nil {
				return
			}

			propName := p.FullName()
			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "uniqueItems")

			if uniqueItemsDiff.To == true {
				result = append(result, p.NewChange(
					RequestPropertyUniqueItemsSetId,
					[]any{propName},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			} else {
				result = append(result, p.NewChange(
					RequestPropertyUniqueItemsUnsetId,
					[]any{propName},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
