package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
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
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		if p.Location == "header" {
			return
		}
		walkPropertiesBecameRequired(p, operationsSources, func(change requiredChange) {
			result = append(result, change.newChange(RequestParameterPropertyBecameRequiredId, []any{change.path, p.Location, p.ParamName}, ""))
		})
	})
	return result
}
