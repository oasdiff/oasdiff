package checker

import (
	"fmt"

	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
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

	walkModifiedResponseSchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		var references *schemawalk.References
		referencesOnce := func() schemawalk.References {
			if references == nil {
				r := schemawalk.NewReferences(info.schemaDiff)
				references = &r
			}
			return *references
		}
		info.walkProperties(func(p mediaTypePropertyInfo) {
			id := ResponsePropertyEnumValueAddedId
			comment := ResponsePropertyEnumValueAddedCommentId

			if p.propertyDiff.Revision.WriteOnly {
				// Document write-only enum update
				id = ResponseWriteOnlyPropertyEnumValueAddedId
				comment = ""
			}

			for _, enumVal := range values.AddedEnumValues(p.propertyDiff) {
				if p.openUnionAccepted(enumVal, referencesOnce) {
					continue
				}
				baseSource, revisionSource := location.SchemaAddedItemSources(operationsSources, info.methodDiff, p.propertyDiff, "enum", fmt.Sprintf("%v", enumVal))
				result = append(result, p.newChange(
					id,
					[]any{enumVal, p.FullName(), info.responseStatus},
					comment,
				).WithSources(baseSource, revisionSource))
			}
		})
	})

	return result
}
