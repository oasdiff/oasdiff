package checker

import (
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterPropertyBecameRequiredId = "request-parameter-property-became-required"
)

// RequestParameterPropertyBecameRequiredCheck reports a property of a request
// parameter's schema that became required. A header's property is reported
// by RequestHeaderPropertyBecameRequiredCheck.
func RequestParameterPropertyBecameRequiredCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	walkModifiedParameters(diffReport, operationsSources, config, func(p paramInfo) {
		if p.location == "header" {
			return
		}
		p.walkPropertiesBecameRequired(operationsSources, func(propertyPath string, newChange func(id string, args []any) ApiChange) {
			result = append(result, newChange(RequestParameterPropertyBecameRequiredId, []any{propertyPath, p.location, p.name}))
		})
	})
	return result
}
