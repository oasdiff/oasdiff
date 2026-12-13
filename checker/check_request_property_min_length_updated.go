package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyMinLengthIncreasedId     = "request-body-min-length-increased"
	RequestBodyMinLengthDecreasedId     = "request-body-min-length-decreased"
	RequestPropertyMinLengthIncreasedId = "request-property-min-length-increased"
	RequestPropertyMinLengthDecreasedId = "request-property-min-length-decreased"
)

func RequestPropertyMinLengthUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if minLengthDiff := info.SchemaDiff.MinLengthDiff; minLengthDiff != nil &&
			!bound.UintSet(minLengthDiff) && !bound.UintUnset(minLengthDiff) {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "minLength")
			id := RequestBodyMinLengthDecreasedId
			if bound.Increased(minLengthDiff) {
				id = RequestBodyMinLengthIncreasedId
			}
			result = append(result, info.NewChange(
				id,
				[]any{minLengthDiff.From, minLengthDiff.To},
				"",
			).WithSources(baseSource, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			minLengthDiff := p.PropertyDiff.MinLengthDiff
			if minLengthDiff == nil || bound.UintSet(minLengthDiff) || bound.UintUnset(minLengthDiff) {
				return
			}

			propName := p.FullName()
			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "minLength")
			id := RequestPropertyMinLengthIncreasedId
			if bound.Decreased(minLengthDiff) {
				id = RequestPropertyMinLengthDecreasedId
			}
			result = append(result, p.NewChange(
				id,
				[]any{propName, minLengthDiff.From, minLengthDiff.To},
				"",
			).WithSources(propBaseSource, propRevisionSource))
		})
	})

	return result
}
