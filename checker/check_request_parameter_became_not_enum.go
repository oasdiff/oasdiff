package checker

import (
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
	walkModifiedParameters(diffReport, operationsSources, config, func(p paramInfo) {
		if p.paramDiff.SchemaDiff == nil {
			return
		}

		if values.BecameNotEnum(p.paramDiff.SchemaDiff) {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, p.opInfo.operations, p.paramDiff.SchemaDiff, "enum")
			result = append(result, p.newChange(
				RequestParameterBecameNotEnumId,
				[]any{p.location, p.name},
				"",
			).WithSources(baseSource, revisionSource))
		}

		p.walkProperties(func(prop paramPropertyInfo) {
			if !values.BecameNotEnum(prop.propertyDiff) {
				return
			}
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, p.opInfo.operations, prop.propertyDiff, "enum")
			result = append(result, prop.newChange(
				RequestParameterPropertyBecameNotEnumId,
				[]any{prop.FullName(), p.location, p.name},
				"",
			).WithSources(baseSource, revisionSource))
		})
	})
	return result
}
