package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/object"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	NewRequiredRequestHeaderPropertyId = "new-required-request-header-property"
)

func NewRequiredRequestHeaderPropertyCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		if p.Location != "header" {
			return
		}
		baseSource, revisionSource := location.ParameterSources(operationsSources, p.OpInfo.Operations, p.ParamDiff)
		p.WalkAddedProperties(func(prop diffwalk.ParamAddedOrRemovedPropertyInfo) {
			if prop.Schema.ReadOnly {
				return
			}
			if !object.RequiredInRevision(prop.References(), prop.Property) {
				return
			}

			result = append(result, prop.NewChange(
				NewRequiredRequestHeaderPropertyId,
				[]any{p.ParamName, prop.FullName()},
				"",
			).WithSources(baseSource, revisionSource))
		})
	})
	return result
}
