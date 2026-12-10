package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterPropertyBecameEnumId = "request-parameter-property-became-enum"
	RequestHeaderPropertyBecameEnumId    = "request-header-property-became-enum"
)

// RequestParameterPropertyBecameEnumCheck reports a property of a request
// parameter's schema that was restricted to an enum. A header's property is
// reported as request-header-property-became-enum.
func RequestParameterPropertyBecameEnumCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	walkModifiedParameters(diffReport, operationsSources, config, func(p paramInfo) {
		if p.paramDiff.SchemaDiff == nil {
			return
		}

		p.walkProperties(func(prop paramPropertyInfo) {
			if !values.BecameEnum(prop.propertyDiff) {
				return
			}

			id, args := RequestParameterPropertyBecameEnumId, []any{prop.FullName(), p.location, p.name}
			if p.location == "header" {
				id, args = RequestHeaderPropertyBecameEnumId, []any{p.name, prop.FullName()}
			}

			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, p.opInfo.operations, prop.propertyDiff, "enum")
			result = append(result, prop.newChange(id, args, "").WithSources(baseSource, revisionSource))
		})
	})
	return result
}
