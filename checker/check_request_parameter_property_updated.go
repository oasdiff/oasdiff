package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/object"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterPropertyRemovedId     = "request-parameter-property-removed"
	NewRequiredRequestParameterPropertyId = "new-required-request-parameter-property"
	NewOptionalRequestParameterPropertyId = "new-optional-request-parameter-property"
)

// RequestParameterPropertyUpdatedCheck reports a property that was added to
// or removed from the schema of a request parameter.
//
// Unlike RequestPropertyUpdatedCheck for a request body, it does not read the
// deprecated flag or the sunset date of a removed property, and it does not
// tell a new required property with a default value from one without.
func RequestParameterPropertyUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	walkModifiedParameters(diffReport, operationsSources, config, func(p paramInfo) {
		baseSource, revisionSource := location.ParameterSources(operationsSources, p.opInfo.operations, p.paramDiff)

		p.walkRemovedProperties(func(prop paramAddedOrRemovedPropertyInfo) {
			if prop.property.ReadOnly {
				return
			}
			result = append(result, prop.newChange(
				RequestParameterPropertyRemovedId,
				[]any{prop.FullName(), p.location, p.name},
				"",
			).WithAdjustments(additionalPropertiesFalse(DirectionRequest, prop.Property)).
				WithAdjustments(removal(object.RequiredInBase(prop.Property))).
				WithSources(baseSource, nil))
		})

		p.walkAddedProperties(func(prop paramAddedOrRemovedPropertyInfo) {
			if prop.property.ReadOnly {
				return
			}
			id := NewOptionalRequestParameterPropertyId
			if object.RequiredInRevision(prop.Property) {
				if p.location == "header" {
					// Reported as new-required-request-header-property.
					return
				}
				id = NewRequiredRequestParameterPropertyId
			}
			result = append(result, prop.newChange(
				id,
				[]any{prop.FullName(), p.location, p.name},
				"",
			).WithSources(nil, revisionSource))
		})
	})
	return result
}
