package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterPropertyBecameEnumId = "request-parameter-property-became-enum"
)

// RequestParameterPropertyBecameEnumCheck reports a property of a request
// parameter's schema that was restricted to an enum. A header's property is
// reported by RequestHeaderPropertyBecameEnumCheck.
func RequestParameterPropertyBecameEnumCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	walkModifiedParameters(diffReport, operationsSources, config, func(p paramInfo) {
		if p.location == "header" {
			return
		}
		if p.paramDiff.SchemaDiff == nil {
			return
		}

		p.walkProperties(func(prop paramPropertyInfo) {
			if !becameEnum(prop.propertyDiff) {
				return
			}

			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, p.opInfo.operations, prop.propertyDiff, "enum")
			result = append(result, prop.newChange(
				RequestParameterPropertyBecameEnumId,
				[]any{prop.FullName(), p.location, p.name},
				"",
			).WithSources(propBaseSource, propRevisionSource))
		})
	})
	return result
}
