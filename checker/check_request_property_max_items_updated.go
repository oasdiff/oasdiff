package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyMaxItemsDecreasedId             = "request-body-max-items-decreased"
	RequestBodyMaxItemsIncreasedId             = "request-body-max-items-increased"
	RequestPropertyMaxItemsDecreasedId         = "request-property-max-items-decreased"
	RequestReadOnlyPropertyMaxItemsDecreasedId = "request-read-only-property-max-items-decreased"
	RequestPropertyMaxItemsIncreasedId         = "request-property-max-items-increased"
)

func RequestPropertyMaxItemsUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if maxItemsDiff := info.SchemaDiff.MaxItemsDiff; maxItemsDiff != nil &&
			maxItemsDiff.From != nil &&
			maxItemsDiff.To != nil {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "maxItems")
			if bound.Decreased(maxItemsDiff) {
				result = append(result, info.NewChange(
					RequestBodyMaxItemsDecreasedId,
					[]any{maxItemsDiff.To},
					"",
				).WithSources(baseSource, revisionSource))
			} else {
				result = append(result, info.NewChange(
					RequestBodyMaxItemsIncreasedId,
					[]any{maxItemsDiff.From, maxItemsDiff.To},
					"",
				).WithSources(baseSource, revisionSource))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			maxItemsDiff := p.PropertyDiff.MaxItemsDiff
			if maxItemsDiff == nil {
				return
			}
			if maxItemsDiff.From == nil ||
				maxItemsDiff.To == nil {
				return
			}

			propName := p.FullName()
			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "maxItems")

			if bound.Decreased(maxItemsDiff) {

				id := RequestPropertyMaxItemsDecreasedId

				if p.PropertyDiff.Revision.ReadOnly {
					id = RequestReadOnlyPropertyMaxItemsDecreasedId
				}

				result = append(result, p.NewChange(
					id,
					[]any{propName, maxItemsDiff.To},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			} else {
				result = append(result, p.NewChange(
					RequestPropertyMaxItemsIncreasedId,
					[]any{propName, maxItemsDiff.From, maxItemsDiff.To},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
