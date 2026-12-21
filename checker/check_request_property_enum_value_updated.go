package checker

import (
	"fmt"

	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestPropertyEnumValueRemovedId         = "request-property-enum-value-removed"
	RequestReadOnlyPropertyEnumValueRemovedId = "request-read-only-property-enum-value-removed"
	RequestPropertyEnumValueAddedId           = "request-property-enum-value-added"
)

func RequestPropertyEnumValueUpdatedCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			propName := p.FullName()

			for _, enumVal := range values.DeletedEnumValues(p.PropertyDiff) {
				baseSource, revisionSource := location.SchemaDeletedItemSources(info.OpInfo, p.PropertyDiff, "enum", fmt.Sprintf("%v", enumVal))

				id := RequestPropertyEnumValueRemovedId
				if p.PropertyDiff.Revision.ReadOnly {
					id = RequestReadOnlyPropertyEnumValueRemovedId
				}

				change := p.NewChange(
					id,
					[]any{enumVal, propName},
					"",
				).WithSources(baseSource, revisionSource)
				if values.OpenUnionStillAccepts(p.Property, p.PropertyDiff, enumVal, info.Referrers) {
					change = change.WithAdjustments(adjust.List{adjust.OpenUnion{}})
				}
				result = append(result, change)
			}

			for _, enumVal := range values.AddedEnumValues(p.PropertyDiff) {
				baseSource, revisionSource := location.SchemaAddedItemSources(info.OpInfo, p.PropertyDiff, "enum", fmt.Sprintf("%v", enumVal))
				change := p.NewChange(
					RequestPropertyEnumValueAddedId,
					[]any{enumVal, propName},
					"",
				).WithSources(baseSource, revisionSource)
				if values.OpenUnionAccepted(p.Property, p.PropertyDiff, enumVal, info.Referrers) {
					change = change.WithAdjustments(adjust.List{adjust.OpenUnion{}})
				}
				result = append(result, change)
			}
		})
	})

	return result
}
