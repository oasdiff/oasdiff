package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyMinDecreasedId              = "response-body-min-decreased"
	ResponsePropertyMinDecreasedId          = "response-property-min-decreased"
	ResponseBodyExclusiveMinDecreasedId     = "response-body-exclusive-min-decreased"
	ResponsePropertyExclusiveMinDecreasedId = "response-property-exclusive-min-decreased"
)

func ResponsePropertyMinDecreasedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if minDiff := info.SchemaDiff.MinDiff; minDiff != nil &&
			minDiff.From != nil && minDiff.To != nil && bound.Decreased(minDiff) {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "minimum")
			result = append(result, info.NewChange(
				ResponseBodyMinDecreasedId,
				[]any{minDiff.From, minDiff.To},
				"",
			).WithSources(baseSource, revisionSource))
		}
		if exMinDiff := info.SchemaDiff.ExclusiveMinDiff; exMinDiff != nil &&
			exMinDiff.From != nil && exMinDiff.To != nil && bound.Decreased(exMinDiff) {
			exBaseSource, exRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "exclusiveMinimum")
			result = append(result, info.NewChange(
				ResponseBodyExclusiveMinDecreasedId,
				[]any{exMinDiff.From, exMinDiff.To},
				"",
			).WithSources(exBaseSource, exRevisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			propName := p.FullName()

			if minDiff := p.PropertyDiff.MinDiff; minDiff != nil &&
				minDiff.To != nil && minDiff.From != nil && bound.Decreased(minDiff) {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "minimum")
				result = append(result, p.NewChange(
					ResponsePropertyMinDecreasedId,
					[]any{propName, minDiff.From, minDiff.To, info.ResponseStatus},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}

			if exMinDiff := p.PropertyDiff.ExclusiveMinDiff; exMinDiff != nil &&
				exMinDiff.To != nil && exMinDiff.From != nil && bound.Decreased(exMinDiff) {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "exclusiveMinimum")
				result = append(result, p.NewChange(
					ResponsePropertyExclusiveMinDecreasedId,
					[]any{propName, exMinDiff.From, exMinDiff.To, info.ResponseStatus},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
