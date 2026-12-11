package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterPropertyBecameNotEnumId = "request-parameter-property-became-not-enum"
)

func RequestParameterPropertyBecameNotEnumCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil {
			return
		}

		p.WalkProperties(func(prop diffwalk.ParamPropertyInfo) {
			if !values.BecameNotEnum(prop.PropertyDiff) {
				return
			}
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, p.OpInfo.Operations, prop.PropertyDiff, "enum")
			result = append(result, prop.NewChange(
				RequestParameterPropertyBecameNotEnumId,
				[]any{prop.FullName(), p.Location, p.ParamName},
				"",
			).WithSources(baseSource, revisionSource))
		})
	})
	return result
}
