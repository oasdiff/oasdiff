package checker

import (
	"slices"

	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/extension"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponsePropertyXExtensibleEnumValueAddedId        = "response-property-x-extensible-enum-value-added"
	ResponsePropertyXExtensibleEnumValueAddedCommentId = "response-property-x-extensible-enum-value-added-comment"
)

func ResponsePropertyXExtensibleEnumValueAddedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.PropertyDiff.ExtensionsDiff == nil || p.PropertyDiff.ExtensionsDiff.Modified[diff.XExtensibleEnumExtension] == nil {
				return
			}
			from, ok := p.PropertyDiff.Base.Extensions[diff.XExtensibleEnumExtension].([]any)
			if !ok {
				return
			}
			to, ok := p.PropertyDiff.Revision.Extensions[diff.XExtensibleEnumExtension].([]any)
			if !ok {
				return
			}

			for _, item := range to {
				enumVal := extension.ValueText(item)
				if slices.ContainsFunc(from, func(v any) bool { return extension.ValueText(v) == enumVal }) {
					continue
				}
				baseSource, revisionSource := location.SchemaAddedItemSources(operationsSources, info.OpInfo, p.PropertyDiff, diff.XExtensibleEnumExtension, enumVal)
				result = append(result, p.NewChange(
					ResponsePropertyXExtensibleEnumValueAddedId,
					[]any{enumVal, p.FullName(), info.ResponseStatus},
					ResponsePropertyXExtensibleEnumValueAddedCommentId,
				).WithSources(baseSource, revisionSource))
			}
		})
	})

	return result
}
