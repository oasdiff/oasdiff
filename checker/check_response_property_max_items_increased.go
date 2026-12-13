package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyMaxItemsIncreasedId     = "response-body-max-items-increased"
	ResponsePropertyMaxItemsIncreasedId = "response-property-max-items-increased"
)

func ResponsePropertyMaxItemsIncreasedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if maxItemsDiff := info.SchemaDiff.MaxItemsDiff; maxItemsDiff != nil &&
			maxItemsDiff.From != nil &&
			maxItemsDiff.To != nil &&
			bound.Increased(maxItemsDiff) {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "maxItems")
			result = append(result, info.NewChange(
				ResponseBodyMaxItemsIncreasedId,
				[]any{maxItemsDiff.From, maxItemsDiff.To},
				"",
			).WithSources(baseSource, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			maxItemsDiff := p.PropertyDiff.MaxItemsDiff
			if maxItemsDiff == nil {
				return
			}
			if maxItemsDiff.To == nil ||
				maxItemsDiff.From == nil {
				return
			}
			if !bound.Increased(maxItemsDiff) {
				return
			}

			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "maxItems")
			result = append(result, p.NewChange(
				ResponsePropertyMaxItemsIncreasedId,
				[]any{p.FullName(), maxItemsDiff.From, maxItemsDiff.To, info.ResponseStatus},
				"",
			).WithSources(propBaseSource, propRevisionSource))
		})
	})

	return result
}
