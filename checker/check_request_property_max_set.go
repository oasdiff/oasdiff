package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyMaxSetId              = "request-body-max-set"
	RequestPropertyMaxSetId          = "request-property-max-set"
	RequestBodyExclusiveMaxSetId     = "request-body-exclusive-max-set"
	RequestPropertyExclusiveMaxSetId = "request-property-exclusive-max-set"
)

func RequestPropertyMaxSetCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if value, ok := maximumBound.WasSet(info.SchemaDiff); ok {
			_, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "maximum")
			result = append(result, info.NewChange(
				RequestBodyMaxSetId,
				[]any{value},
				boundSetComment,
			).WithSources(nil, revisionSource))
		}
		if value, ok := exclusiveMaximumBound.WasSet(info.SchemaDiff); ok {
			_, exRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "exclusiveMaximum")
			result = append(result, info.NewChange(
				RequestBodyExclusiveMaxSetId,
				[]any{value},
				boundSetComment,
			).WithSources(nil, exRevisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			propName := p.FullName()

			if value, ok := maximumBound.WasSet(p.PropertyDiff); ok {
				_, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "maximum")
				result = append(result, p.NewChange(
					RequestPropertyMaxSetId,
					[]any{propName, value},
					boundSetComment,
				).WithSources(nil, propRevisionSource))
			}

			if value, ok := exclusiveMaximumBound.WasSet(p.PropertyDiff); ok {
				_, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "exclusiveMaximum")
				result = append(result, p.NewChange(
					RequestPropertyExclusiveMaxSetId,
					[]any{propName, value},
					boundSetComment,
				).WithSources(nil, propRevisionSource))
			}
		})
	})

	return result
}
