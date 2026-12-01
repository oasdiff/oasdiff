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
		p.walkRequiredChanges(operationsSources, func(change requiredChange) {
			// a read-only property is not sent in a request
			if !change.added || change.property.readOnly {
				return
			}
			result = append(result, change.newChange(RequestParameterPropertyBecameRequiredId, []any{change.path, p.location, p.name}, ""))
		})
	})
	return result
}
