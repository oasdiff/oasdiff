package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestHeaderPropertyBecameRequiredId = "request-header-property-became-required"
)

func RequestHeaderPropertyBecameRequiredCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		if p.Location != "header" {
			return
		}
		walkPropertiesBecameRequired(p, operationsSources, func(change requiredChange) {
			result = append(result, change.newChange(RequestHeaderPropertyBecameRequiredId, []any{p.ParamName, change.path}, ""))
		})
	})
	return result
}
