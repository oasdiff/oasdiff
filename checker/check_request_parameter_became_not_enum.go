package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterBecameNotEnumId         = "request-parameter-became-not-enum"
	RequestParameterPropertyBecameNotEnumId = "request-parameter-property-became-not-enum"
)

func RequestParameterBecameNotEnumCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil {
			return
		}

		if values.BecameNotEnum(p.ParamDiff.SchemaDiff) {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, p.OpInfo.Operations, p.ParamDiff.SchemaDiff, "enum")
			result = append(result, p.NewChange(
				RequestParameterBecameNotEnumId,
				[]any{p.Location, p.ParamName},
				"",
			).WithSources(baseSource, revisionSource))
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
