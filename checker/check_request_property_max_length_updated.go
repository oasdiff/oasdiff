package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyMaxLengthDecreasedId             = "request-body-max-length-decreased"
	RequestBodyMaxLengthIncreasedId             = "request-body-max-length-increased"
	RequestPropertyMaxLengthDecreasedId         = "request-property-max-length-decreased"
	RequestReadOnlyPropertyMaxLengthDecreasedId = "request-read-only-property-max-length-decreased"
	RequestPropertyMaxLengthIncreasedId         = "request-property-max-length-increased"
)

func RequestPropertyMaxLengthUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if maxLengthDiff := info.SchemaDiff.MaxLengthDiff; maxLengthDiff != nil &&
			maxLengthDiff.From != nil &&
			maxLengthDiff.To != nil {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "maxLength")
			if bound.Decreased(maxLengthDiff) {
				result = append(result, info.NewChange(
					RequestBodyMaxLengthDecreasedId,
					[]any{maxLengthDiff.To},
					"",
				).WithSources(baseSource, revisionSource))
			} else {
				result = append(result, info.NewChange(
					RequestBodyMaxLengthIncreasedId,
					[]any{maxLengthDiff.From, maxLengthDiff.To},
					"",
				).WithSources(baseSource, revisionSource))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			maxLengthDiff := p.PropertyDiff.MaxLengthDiff
			if maxLengthDiff == nil {
				return
			}
			if maxLengthDiff.From == nil ||
				maxLengthDiff.To == nil {
				return
			}

			propName := p.FullName()
			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "maxLength")

			if bound.Decreased(maxLengthDiff) {

				id := RequestPropertyMaxLengthDecreasedId

				if p.PropertyDiff.Revision.ReadOnly {
					id = RequestReadOnlyPropertyMaxLengthDecreasedId
				}

				result = append(result, p.NewChange(
					id,
					[]any{propName, maxLengthDiff.To},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			} else {
				result = append(result, p.NewChange(
					RequestPropertyMaxLengthIncreasedId,
					[]any{propName, maxLengthDiff.From, maxLengthDiff.To},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
