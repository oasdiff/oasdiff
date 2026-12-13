package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyMinItemsSetId     = "request-body-min-items-set"
	RequestPropertyMinItemsSetId = "request-property-min-items-set"
)

func RequestPropertyMinItemsSetCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if minItemsDiff := info.SchemaDiff.MinItemsDiff; bound.UintSet(minItemsDiff) {
			_, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "minItems")
			result = append(result, info.NewChange(
				RequestBodyMinItemsSetId,
				[]any{minItemsDiff.To},
				boundSetComment,
			).WithSources(nil, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			minItemsDiff := p.PropertyDiff.MinItemsDiff
			if !bound.UintSet(minItemsDiff) {
				return
			}

			_, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "minItems")
			result = append(result, p.NewChange(
				RequestPropertyMinItemsSetId,
				[]any{p.FullName(), minItemsDiff.To},
				boundSetComment,
			).WithSources(nil, propRevisionSource))
		})
	})

	return result
}
