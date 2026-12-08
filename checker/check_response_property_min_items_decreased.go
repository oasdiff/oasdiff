package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyMinItemsDecreasedId     = "response-body-min-items-decreased"
	ResponsePropertyMinItemsDecreasedId = "response-property-min-items-decreased"
)

func ResponsePropertyMinItemsDecreasedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	walkModifiedResponseSchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		if minItemsDiff := info.schemaDiff.MinItemsDiff; minItemsDiff != nil &&
			!uintBoundUnset(minItemsDiff) && isDecreasedValue(minItemsDiff) {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.operationItem, info.schemaDiff, "minItems")
			result = append(result, info.newChange(
				ResponseBodyMinItemsDecreasedId,
				[]any{minItemsDiff.From, minItemsDiff.To},
				"",
			).withSources(baseSource, revisionSource))
		}

		info.walkProperties(func(p mediaTypePropertyInfo) {
			minItemsDiff := p.propertyDiff.MinItemsDiff
			if minItemsDiff == nil || uintBoundUnset(minItemsDiff) {
				return
			}
			if !isDecreasedValue(minItemsDiff) {
				return
			}

			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.operationItem, p.propertyDiff, "minItems")
			result = append(result, p.newChange(
				ResponsePropertyMinItemsDecreasedId,
				[]any{p.FullName(), minItemsDiff.From, minItemsDiff.To, info.responseStatus},
				"",
			).withSources(propBaseSource, propRevisionSource))
		})
	})

	return result
}
