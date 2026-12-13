package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyMaxIncreasedId              = "response-body-max-increased"
	ResponsePropertyMaxIncreasedId          = "response-property-max-increased"
	ResponseBodyExclusiveMaxIncreasedId     = "response-body-exclusive-max-increased"
	ResponsePropertyExclusiveMaxIncreasedId = "response-property-exclusive-max-increased"
)

func ResponsePropertyMaxIncreasedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if maxDiff := info.SchemaDiff.MaxDiff; maxDiff != nil &&
			maxDiff.From != nil && maxDiff.To != nil && bound.Increased(maxDiff) {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "maximum")
			result = append(result, info.NewChange(
				ResponseBodyMaxIncreasedId,
				[]any{maxDiff.From, maxDiff.To},
				"",
			).WithSources(baseSource, revisionSource))
		}
		if exMaxDiff := info.SchemaDiff.ExclusiveMaxDiff; exMaxDiff != nil &&
			exMaxDiff.From != nil && exMaxDiff.To != nil && bound.Increased(exMaxDiff) {
			exBaseSource, exRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "exclusiveMaximum")
			result = append(result, info.NewChange(
				ResponseBodyExclusiveMaxIncreasedId,
				[]any{exMaxDiff.From, exMaxDiff.To},
				"",
			).WithSources(exBaseSource, exRevisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			propName := p.FullName()

			if maxDiff := p.PropertyDiff.MaxDiff; maxDiff != nil &&
				maxDiff.To != nil && maxDiff.From != nil && bound.Increased(maxDiff) {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "maximum")
				result = append(result, p.NewChange(
					ResponsePropertyMaxIncreasedId,
					[]any{propName, maxDiff.From, maxDiff.To, info.ResponseStatus},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}

			if exMaxDiff := p.PropertyDiff.ExclusiveMaxDiff; exMaxDiff != nil &&
				exMaxDiff.To != nil && exMaxDiff.From != nil && bound.Increased(exMaxDiff) {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "exclusiveMaximum")
				result = append(result, p.NewChange(
					ResponsePropertyExclusiveMaxIncreasedId,
					[]any{propName, exMaxDiff.From, exMaxDiff.To, info.ResponseStatus},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
