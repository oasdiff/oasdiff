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
	NewRequiredRequestParameterPropertyWithDefaultId = "new-required-request-parameter-property-with-default"
	NewOptionalRequestParameterPropertyId            = "new-optional-request-parameter-property"
)

// RequestParameterPropertyUpdatedCheck reports a property that was added to
// or removed from the schema of a request parameter.
func RequestParameterPropertyUpdatedCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, config, func(p diffwalk.ParamInfo) {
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
			baseSource, _ := location.ParameterSources(p.OpInfo, p.ParamDiff)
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
			id, comment := NewOptionalRequestParameterPropertyId, ""
			if object.RequiredInRevision(prop.Referrers(), prop.Property) {
				if p.Location == "header" {
					// Reported by NewRequiredRequestHeaderPropertyCheck.
					return
				}
				id = NewRequiredRequestParameterPropertyId
				if prop.Schema.Default != nil {
					id, comment = NewRequiredRequestParameterPropertyWithDefaultId, RequiredRequestPropertyWithDefaultCommentId
				}
			}
			_, revisionSource := location.ParameterSources(p.OpInfo, p.ParamDiff)
			result = append(result, prop.NewChange(
				id,
				[]any{prop.FullName(), p.Location, p.ParamName},
				comment,
			).WithSources(nil, revisionSource))
		})
	})
	return result
}
