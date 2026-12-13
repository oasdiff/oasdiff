package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyUniqueItemsUnsetId     = "response-body-unique-items-unset"
	ResponsePropertyUniqueItemsUnsetId = "response-property-unique-items-unset"
)

func ResponsePropertyUniqueItemsUnsetCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if uniqueItemsDiff := info.SchemaDiff.UniqueItemsDiff; uniqueItemsDiff != nil &&
			uniqueItemsDiff.To == false {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "uniqueItems")
			result = append(result, info.NewChange(
				ResponseBodyUniqueItemsUnsetId,
				[]any{},
				"",
			).WithSources(baseSource, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			uniqueItemsDiff := p.PropertyDiff.UniqueItemsDiff
			if uniqueItemsDiff == nil || uniqueItemsDiff.To != false {
				return
			}

			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "uniqueItems")
			result = append(result, p.NewChange(
				ResponsePropertyUniqueItemsUnsetId,
				[]any{p.FullName(), info.ResponseStatus},
				"",
			).WithSources(propBaseSource, propRevisionSource))
		})
	})

	return result
}
