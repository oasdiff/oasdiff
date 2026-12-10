package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestHeaderPropertyBecameEnumId = "request-header-property-became-enum"
)

func RequestHeaderPropertyBecameEnumCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	walkModifiedParameters(diffReport, operationsSources, config, func(p paramInfo) {
		if p.location != "header" {
			return
		}
		if p.paramDiff.SchemaDiff == nil {
			return
		}

		p.walkProperties(func(prop paramPropertyInfo) {

			if enumDiff := prop.propertyDiff.EnumDiff; enumDiff == nil || !enumDiff.EnumAdded {
				return
			}

			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, p.opInfo.operations, prop.propertyDiff, "enum")
			result = append(result, prop.newChange(
				RequestHeaderPropertyBecameEnumId,
				[]any{p.name, prop.FullName()},
				"",
			).WithSources(propBaseSource, propRevisionSource))
		})
	})
	return result
}
