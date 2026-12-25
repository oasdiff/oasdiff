package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/object"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	NewRequiredRequestHeaderPropertyId            = "new-required-request-header-property"
	NewRequiredRequestHeaderPropertyWithDefaultId = "new-required-request-header-property-with-default"
)

func NewRequiredRequestHeaderPropertyCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, config, func(p diffwalk.ParamInfo) {
		if p.Location != "header" {
			return
		}
		p.WalkAddedProperties(func(prop diffwalk.ParamAddedOrRemovedPropertyInfo) {
			if prop.Schema.ReadOnly {
				return
			}
			if !object.RequiredInRevision(prop.Referrers(), prop.Property) {
				return
			}

			id, comment := NewRequiredRequestHeaderPropertyId, ""
			if prop.Schema.Default != nil {
				id, comment = NewRequiredRequestHeaderPropertyWithDefaultId, RequiredRequestPropertyWithDefaultCommentId
			}

			baseSource, revisionSource := location.ParameterSources(p.OpInfo, p.ParamDiff)
			result = append(result, prop.NewChange(
				id,
				[]any{p.ParamName, prop.FullName()},
				comment,
			).WithSources(baseSource, revisionSource))
		})
	})
	return result
}
