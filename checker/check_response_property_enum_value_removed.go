package checker

import (
	"fmt"

	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponsePropertyEnumValueRemovedId = "response-property-enum-value-removed"
)

func ResponseParameterEnumValueRemovedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	walkModifiedResponseSchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		info.walkProperties(func(p mediaTypePropertyInfo) {
			for _, enumVal := range deletedEnumValues(p.propertyDiff) {
				if enclosingSchemaAcceptsOnBothSides(diffReport, p, enumVal) {
					continue
				}

				baseSource, revisionSource := location.SchemaDeletedItemSources(operationsSources, info.operationItem, p.propertyDiff, "enum", fmt.Sprintf("%v", enumVal))
				result = append(result, p.newChange(
					ResponsePropertyEnumValueRemovedId,
					[]any{enumVal, p.FullName(), info.responseStatus},
					"",
				).WithSources(baseSource, revisionSource))
			}
		})
	})

	return result
}
