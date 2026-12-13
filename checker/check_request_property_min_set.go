package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyMinSetId              = "request-body-min-set"
	RequestPropertyMinSetId          = "request-property-min-set"
	RequestBodyExclusiveMinSetId     = "request-body-exclusive-min-set"
	RequestPropertyExclusiveMinSetId = "request-property-exclusive-min-set"
)

func RequestPropertyMinSetCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if value, ok := minimumBound.WasSet(info.SchemaDiff); ok {
			_, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "minimum")
			result = append(result, info.NewChange(
				RequestBodyMinSetId,
				[]any{value},
				boundSetComment,
			).WithSources(nil, revisionSource))
		}
		if value, ok := exclusiveMinimumBound.WasSet(info.SchemaDiff); ok {
			_, exRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "exclusiveMinimum")
			result = append(result, info.NewChange(
				RequestBodyExclusiveMinSetId,
				[]any{value},
				boundSetComment,
			).WithSources(nil, exRevisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			propName := p.FullName()

			if value, ok := minimumBound.WasSet(p.PropertyDiff); ok {
				_, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "minimum")
				result = append(result, p.NewChange(
					RequestPropertyMinSetId,
					[]any{propName, value},
					boundSetComment,
				).WithSources(nil, propRevisionSource))
			}

			if value, ok := exclusiveMinimumBound.WasSet(p.PropertyDiff); ok {
				_, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "exclusiveMinimum")
				result = append(result, p.NewChange(
					RequestPropertyExclusiveMinSetId,
					[]any{propName, value},
					boundSetComment,
				).WithSources(nil, propRevisionSource))
			}
		})
	})

	return result
}
