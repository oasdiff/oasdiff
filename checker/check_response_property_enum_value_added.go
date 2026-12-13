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

func ResponsePropertyEnumValueAddedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			id := ResponsePropertyEnumValueAddedId
			comment := ResponsePropertyEnumValueAddedCommentId

			if p.PropertyDiff.Revision.WriteOnly {
				// Document write-only enum update
				id = ResponseWriteOnlyPropertyEnumValueAddedId
				comment = ""
			}

			for _, enumVal := range values.AddedEnumValues(p.PropertyDiff) {
				if values.OpenUnionAccepted(p.Property, p.PropertyDiff, enumVal, info.Referrers) {
					continue
				}
				baseSource, revisionSource := location.SchemaAddedItemSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "enum", fmt.Sprintf("%v", enumVal))
				result = append(result, p.NewChange(
					id,
					[]any{enumVal, p.FullName(), info.ResponseStatus},
					comment,
				).WithSources(baseSource, revisionSource))
			}
		})
	})

	return result
}
