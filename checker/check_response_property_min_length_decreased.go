package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyMinLengthDecreasedId     = "response-body-min-length-decreased"
	ResponsePropertyMinLengthDecreasedId = "response-property-min-length-decreased"
)

func ResponsePropertyMinLengthDecreasedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if minLengthDiff := info.SchemaDiff.MinLengthDiff; minLengthDiff != nil &&
			!bound.UintUnset(minLengthDiff) && bound.Decreased(minLengthDiff) {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "minLength")
			result = append(result, info.NewChange(
				ResponseBodyMinLengthDecreasedId,
				[]any{minLengthDiff.From, minLengthDiff.To},
				"",
			).WithSources(baseSource, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			minLengthDiff := p.PropertyDiff.MinLengthDiff
			if minLengthDiff == nil || bound.UintUnset(minLengthDiff) {
				return
			}
			if !bound.Decreased(minLengthDiff) {
				return
			}

			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "minLength")
			result = append(result, p.NewChange(
				ResponsePropertyMinLengthDecreasedId,
				[]any{p.FullName(), minLengthDiff.From, minLengthDiff.To, info.ResponseStatus},
				"",
			).WithSources(propBaseSource, propRevisionSource))
		})
	})

	return result
}
