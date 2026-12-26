package checker

import (
	"fmt"

	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponsePropertyEnumValueAddedId          = "response-property-enum-value-added"
	ResponsePropertyEnumValueAddedCommentId   = "response-property-enum-value-added-comment"
	ResponseWriteOnlyPropertyEnumValueAddedId = "response-write-only-property-enum-value-added"
)

func ResponsePropertyEnumValueAddedCheck(diffReport *diff.Comparison, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			id := ResponsePropertyEnumValueAddedId
			comment := ResponsePropertyEnumValueAddedCommentId

			if p.PropertyDiff.Revision.WriteOnly {
				// Document write-only enum update
				id = ResponseWriteOnlyPropertyEnumValueAddedId
				comment = ""
			}

			for _, enumVal := range values.AddedEnumValues(p.PropertyDiff) {
				baseSource, revisionSource := location.SchemaAddedItemSources(info.OpInfo, p.PropertyDiff, "enum", fmt.Sprintf("%v", enumVal))
				result = append(result, p.NewChange(
					id,
					[]any{enumVal, p.FullName(), info.ResponseStatus},
					comment,
				).WithSources(baseSource, revisionSource).WithAdjustments(p.AddedEnumValueAdjustments(enumVal)))
			}
		})
	})

	return result
}
