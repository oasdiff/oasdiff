package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyMaxLengthUnsetId     = "response-body-max-length-unset"
	ResponsePropertyMaxLengthUnsetId = "response-property-max-length-unset"
)

func ResponsePropertyMaxLengthUnsetCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if maxLengthDiff := info.SchemaDiff.MaxLengthDiff; maxLengthDiff != nil &&
			maxLengthDiff.From != nil && maxLengthDiff.To == nil {
			baseSource, _ := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "maxLength")
			result = append(result, info.NewChange(
				ResponseBodyMaxLengthUnsetId,
				[]any{maxLengthDiff.From},
				"",
			).WithSources(baseSource, nil))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			maxLengthDiff := p.PropertyDiff.MaxLengthDiff
			if maxLengthDiff == nil || maxLengthDiff.To != nil || maxLengthDiff.From == nil {
				return
			}

			propBaseSource, _ := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "maxLength")
			result = append(result, p.NewChange(
				ResponsePropertyMaxLengthUnsetId,
				[]any{p.FullName(), maxLengthDiff.From, info.ResponseStatus},
				"",
			).WithSources(propBaseSource, nil))
		})
	})

	return result
}
