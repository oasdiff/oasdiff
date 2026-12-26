package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponsePropertyXExtensibleEnumValueAddedId        = "response-property-x-extensible-enum-value-added"
	ResponsePropertyXExtensibleEnumValueAddedCommentId = "response-property-x-extensible-enum-value-added-comment"
)

func ResponsePropertyXExtensibleEnumValueAddedCheck(diffReport *diff.Comparison, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			for _, enumVal := range values.AddedExtensibleEnumValues(p.PropertyDiff) {
				baseSource, revisionSource := location.SchemaAddedItemSources(info.OpInfo, p.PropertyDiff, diff.XExtensibleEnumExtension, enumVal)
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
