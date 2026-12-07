package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterPropertyRemovedId                              = "request-parameter-property-removed"
	RequestParameterPropertyRemovedWithAdditionalPropertiesFalseId = "request-parameter-property-removed-with-additional-properties-false"
	NewRequiredRequestParameterPropertyId                          = "new-required-request-parameter-property"
	NewOptionalRequestParameterPropertyId                          = "new-optional-request-parameter-property"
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
			id, args := RequestParameterPropertyRemovedId, []any{prop.FullName(), p.location, p.name}
			if revisionRejectsRemoved(prop.Property) {
				id = RequestParameterPropertyRemovedWithAdditionalPropertiesFalseId
				args = append(args, closedByAdditionalProperties)
			}
			result = append(result, prop.newChange(id, args, "").WithSources(baseSource, nil))
		})

		p.walkAddedProperties(func(prop paramAddedOrRemovedPropertyInfo) {
			if prop.property.ReadOnly {
				return
			}
			id := NewOptionalRequestParameterPropertyId
			if requiredInRevision(prop.Property) {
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
