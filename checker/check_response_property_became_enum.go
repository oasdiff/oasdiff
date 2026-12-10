package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponsePropertyBecameEnumId = "response-property-became-enum"
)

func ResponsePropertyBecameEnumCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	walkModifiedResponseSchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		info.walkProperties(func(p mediaTypePropertyInfo) {
			if !values.BecameEnum(p.propertyDiff) {
				return
			}

			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.methodDiff, p.propertyDiff, "enum")
			result = append(result, p.newChange(
				ResponsePropertyBecameEnumId,
				[]any{p.FullName(), info.responseStatus},
				"",
			).WithSources(baseSource, revisionSource))
		})
	})

	return result
}
