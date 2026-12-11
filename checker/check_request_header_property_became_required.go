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
		p.WalkPropertiesBecameRequired(operationsSources, func(change diffwalk.RequiredChange) {
			result = append(result, change.NewChange(RequestHeaderPropertyBecameRequiredId, []any{p.ParamName, change.Path}, ""))
		})
	})
	return result
}
