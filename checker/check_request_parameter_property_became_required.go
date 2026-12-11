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
		p.WalkPropertiesBecameRequired(operationsSources, func(change diffwalk.RequiredChange) {
			result = append(result, change.NewChange(RequestParameterPropertyBecameRequiredId, []any{change.Path, p.Location, p.ParamName}, ""))
		})
	})
	return result
}
