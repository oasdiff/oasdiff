package checker

import (
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestHeaderPropertyBecameRequiredId = "request-header-property-became-required"
)

func RequestHeaderPropertyBecameRequiredCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	walkModifiedParameters(diffReport, operationsSources, config, func(p paramInfo) {
		if p.location != "header" {
			return
		}
		p.walkPropertiesBecameRequired(operationsSources, func(change requiredChange) {
			result = append(result, change.newChange(RequestHeaderPropertyBecameRequiredId, []any{p.name, change.path}, ""))
		})
	})
	return result
}
