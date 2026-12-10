package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyMinItemsDecreasedId     = "response-body-min-items-decreased"
	ResponsePropertyMinItemsDecreasedId = "response-property-min-items-decreased"
)

func ResponsePropertyMinItemsDecreasedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if minItemsDiff := info.SchemaDiff.MinItemsDiff; minItemsDiff != nil &&
			!uintBoundUnset(minItemsDiff) && isDecreasedValue(minItemsDiff) {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.MethodDiff, info.SchemaDiff, "minItems")
			result = append(result, info.NewChange(
				ResponseBodyMinItemsDecreasedId,
				[]any{minItemsDiff.From, minItemsDiff.To},
				"",
			).WithSources(baseSource, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			minItemsDiff := p.PropertyDiff.MinItemsDiff
			if minItemsDiff == nil || uintBoundUnset(minItemsDiff) {
				return
			}
			if !isDecreasedValue(minItemsDiff) {
				return
			}

			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.MethodDiff, p.PropertyDiff, "minItems")
			result = append(result, p.NewChange(
				ResponsePropertyMinItemsDecreasedId,
				[]any{p.FullName(), minItemsDiff.From, minItemsDiff.To, info.ResponseStatus},
				"",
			).WithSources(propBaseSource, propRevisionSource))
		})
	})

	return result
}
