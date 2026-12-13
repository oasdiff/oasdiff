package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyMaxLengthIncreasedId     = "response-body-max-length-increased"
	ResponsePropertyMaxLengthIncreasedId = "response-property-max-length-increased"
)

func ResponsePropertyMaxLengthIncreasedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if maxLengthDiff := info.SchemaDiff.MaxLengthDiff; maxLengthDiff != nil &&
			maxLengthDiff.From != nil &&
			maxLengthDiff.To != nil &&
			bound.Increased(maxLengthDiff) {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "maxLength")
			result = append(result, info.NewChange(
				ResponseBodyMaxLengthIncreasedId,
				[]any{maxLengthDiff.From, maxLengthDiff.To},
				"",
			).WithSources(baseSource, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			maxLengthDiff := p.PropertyDiff.MaxLengthDiff
			if maxLengthDiff == nil {
				return
			}
			if maxLengthDiff.To == nil ||
				maxLengthDiff.From == nil {
				return
			}
			if !bound.Increased(maxLengthDiff) {
				return
			}

			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "maxLength")
			result = append(result, p.NewChange(
				ResponsePropertyMaxLengthIncreasedId,
				[]any{p.FullName(), maxLengthDiff.From, maxLengthDiff.To, info.ResponseStatus},
				"",
			).WithSources(propBaseSource, propRevisionSource))
		})
	})

	return result
}
