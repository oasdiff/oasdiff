package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterPropertyBecameEnumId = "request-parameter-property-became-enum"
	RequestHeaderPropertyBecameEnumId    = "request-header-property-became-enum"
)

// RequestParameterPropertyBecameEnumCheck reports a property of a request
// parameter's schema that was restricted to an enum. A header's property is
// reported as request-header-property-became-enum.
func RequestParameterPropertyBecameEnumCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil {
			return
		}

		p.WalkProperties(func(prop diffwalk.ParamPropertyInfo) {
			if !values.BecameEnum(prop.PropertyDiff) {
				return
			}

			id, args := RequestParameterPropertyBecameEnumId, []any{prop.FullName(), p.Location, p.ParamName}
			if p.Location == "header" {
				id, args = RequestHeaderPropertyBecameEnumId, []any{p.ParamName, prop.FullName()}
			}

			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, p.OpInfo.Operations, prop.PropertyDiff, "enum")
			result = append(result, prop.NewChange(id, args, "").WithSources(baseSource, revisionSource))
		})
	})
	return result
}
