package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyMaxItemsSetId     = "request-body-max-items-set"
	RequestPropertyMaxItemsSetId = "request-property-max-items-set"
)

func RequestPropertyMaxItemsSetCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if maxItemsDiff := info.SchemaDiff.MaxItemsDiff; maxItemsDiff != nil &&
			maxItemsDiff.From == nil && maxItemsDiff.To != nil {
			_, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "maxItems")
			result = append(result, info.NewChange(
				RequestBodyMaxItemsSetId,
				[]any{maxItemsDiff.To},
				boundSetComment,
			).WithSources(nil, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			maxItemsDiff := p.PropertyDiff.MaxItemsDiff
			if maxItemsDiff == nil || maxItemsDiff.From != nil || maxItemsDiff.To == nil {
				return
			}

			_, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "maxItems")
			result = append(result, p.NewChange(
				RequestPropertyMaxItemsSetId,
				[]any{p.FullName(), maxItemsDiff.To},
				boundSetComment,
			).WithSources(nil, propRevisionSource))
		})
	})

	return result
}
