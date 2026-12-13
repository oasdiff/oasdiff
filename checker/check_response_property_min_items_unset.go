package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyMinItemsUnsetId     = "response-body-min-items-unset"
	ResponsePropertyMinItemsUnsetId = "response-property-min-items-unset"
)

func ResponsePropertyMinItemsUnsetCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if minItemsDiff := info.SchemaDiff.MinItemsDiff; bound.UintUnset(minItemsDiff) {
			baseSource, _ := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "minItems")
			result = append(result, info.NewChange(
				ResponseBodyMinItemsUnsetId,
				[]any{minItemsDiff.From},
				"",
			).WithSources(baseSource, nil))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			minItemsDiff := p.PropertyDiff.MinItemsDiff
			if !bound.UintUnset(minItemsDiff) {
				return
			}

			propBaseSource, _ := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "minItems")
			result = append(result, p.NewChange(
				ResponsePropertyMinItemsUnsetId,
				[]any{p.FullName(), minItemsDiff.From, info.ResponseStatus},
				"",
			).WithSources(propBaseSource, nil))
		})
	})

	return result
}
