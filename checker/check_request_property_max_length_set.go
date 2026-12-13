package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyMaxLengthSetId     = "request-body-max-length-set"
	RequestPropertyMaxLengthSetId = "request-property-max-length-set"
)

func RequestPropertyMaxLengthSetCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if maxLengthDiff := info.SchemaDiff.MaxLengthDiff; maxLengthDiff != nil &&
			maxLengthDiff.From == nil && maxLengthDiff.To != nil {
			_, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "maxLength")
			result = append(result, info.NewChange(
				RequestBodyMaxLengthSetId,
				[]any{maxLengthDiff.To},
				boundSetComment,
			).WithSources(nil, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			maxLengthDiff := p.PropertyDiff.MaxLengthDiff
			if maxLengthDiff == nil || maxLengthDiff.From != nil || maxLengthDiff.To == nil {
				return
			}

			_, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "maxLength")
			result = append(result, p.NewChange(
				RequestPropertyMaxLengthSetId,
				[]any{p.FullName(), maxLengthDiff.To},
				boundSetComment,
			).WithSources(nil, propRevisionSource))
		})
	})

	return result
}
