package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestPropertyXExtensibleEnumValueRemovedId = "request-property-x-extensible-enum-value-removed"
)

func RequestPropertyXExtensibleEnumValueRemovedCheck(diffReport *diff.Comparison, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			for _, enumVal := range values.DeletedExtensibleEnumValues(p.PropertyDiff) {
				baseSource, revisionSource := location.SchemaDeletedItemSources(info.OpInfo, p.PropertyDiff, diff.XExtensibleEnumExtension, enumVal)
				result = append(result, p.NewChange(
					RequestPropertyXExtensibleEnumValueRemovedId,
					[]any{enumVal, p.FullName()},
					"",
				).WithSources(baseSource, revisionSource))
			}
		})
	})

	return result
}
