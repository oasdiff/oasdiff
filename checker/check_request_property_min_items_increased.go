package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyMinItemsIncreasedId     = "request-body-min-items-increased"
	RequestPropertyMinItemsIncreasedId = "request-property-min-items-increased"
)

func RequestPropertyMinItemsIncreasedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if minItemsDiff := info.SchemaDiff.MinItemsDiff; minItemsDiff != nil &&
			!uintBoundSet(minItemsDiff) && isIncreasedValue(minItemsDiff) {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.MethodDiff, info.SchemaDiff, "minItems")
			result = append(result, info.NewChange(
				RequestBodyMinItemsIncreasedId,
				[]any{minItemsDiff.To},
				"",
			).WithSources(baseSource, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			minItemsDiff := p.PropertyDiff.MinItemsDiff
			if minItemsDiff == nil || uintBoundSet(minItemsDiff) {
				return
			}
			if !isIncreasedValue(minItemsDiff) {
				return
			}

			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.MethodDiff, p.PropertyDiff, "minItems")
			result = append(result, p.NewChange(
				RequestPropertyMinItemsIncreasedId,
				[]any{p.FullName(), minItemsDiff.To},
				"",
			).WithSources(propBaseSource, propRevisionSource))
		})
	})

	return result
}
