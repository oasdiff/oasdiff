package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/object"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	NewRequiredRequestHeaderPropertyId = "new-required-request-header-property"
)

func NewRequiredRequestHeaderPropertyCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	walkModifiedParameters(diffReport, operationsSources, config, func(p paramInfo) {
		if p.location != "header" {
			return
		}
		baseSource, revisionSource := location.ParameterSources(operationsSources, p.opInfo.operations, p.paramDiff)
		p.walkAddedProperties(func(prop paramAddedOrRemovedPropertyInfo) {
			if prop.property.ReadOnly {
				return
			}
			if !object.RequiredInRevision(prop.Property) {
				return
			}

			result = append(result, prop.newChange(
				NewRequiredRequestHeaderPropertyId,
				[]any{p.name, prop.FullName()},
				"",
			).WithSources(baseSource, revisionSource))
		})
	})
	return result
}
