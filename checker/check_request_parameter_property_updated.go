package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/deprecation"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/object"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterPropertyRemovedId                = "request-parameter-property-removed"
	RequestParameterPropertyRemovedWithDeprecationId = "request-parameter-property-removed-with-deprecation"
	RequestParameterPropertyRemovedBeforeSunsetId    = "request-parameter-property-removed-before-sunset"
	NewRequiredRequestParameterPropertyId            = "new-required-request-parameter-property"
	NewOptionalRequestParameterPropertyId            = "new-optional-request-parameter-property"
)

// RequestParameterPropertyUpdatedCheck reports a property that was added to
// or removed from the schema of a request parameter.
//
// Unlike RequestPropertyUpdatedCheck for a request body, it does not tell a
// new required property with a default value from one without.
func RequestParameterPropertyUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		baseSource, revisionSource := location.ParameterSources(operationsSources, p.OpInfo, p.ParamDiff)

		p.WalkRemovedProperties(func(prop diffwalk.ParamAddedOrRemovedPropertyInfo) {
			if prop.Schema.ReadOnly {
				return
			}
			id, extra, ok := deprecation.Removal(prop.Schema.Deprecated, prop.Schema.Extensions, deprecation.RemovalIds{
				Removed:         RequestParameterPropertyRemovedId,
				WithDeprecation: RequestParameterPropertyRemovedWithDeprecationId,
				BeforeSunset:    RequestParameterPropertyRemovedBeforeSunsetId,
			})
			if !ok {
				return
			}
			result = append(result, prop.NewChange(
				id,
				append([]any{prop.FullName(), p.Location, p.ParamName}, extra...),
				"",
			).WithSources(baseSource, nil))
		})

		p.WalkAddedProperties(func(prop diffwalk.ParamAddedOrRemovedPropertyInfo) {
			if prop.Schema.ReadOnly {
				return
			}
			id := NewOptionalRequestParameterPropertyId
			if object.RequiredInRevision(prop.Referrers(), prop.Property) {
				if p.Location == "header" {
					// Reported as new-required-request-header-property.
					return
				}
				id = NewRequiredRequestParameterPropertyId
			}
			result = append(result, prop.NewChange(
				id,
				[]any{prop.FullName(), p.Location, p.ParamName},
				"",
			).WithSources(nil, revisionSource))
		})
	})
	return result
}
