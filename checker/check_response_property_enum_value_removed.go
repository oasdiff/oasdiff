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
	ResponsePropertyEnumValueRemovedId = "response-property-enum-value-removed"
)

func ResponseParameterEnumValueRemovedCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			for _, enumVal := range values.DeletedEnumValues(p.PropertyDiff) {
				baseSource, revisionSource := location.SchemaDeletedItemSources(info.OpInfo, p.PropertyDiff, "enum", fmt.Sprintf("%v", enumVal))
				change := p.NewChange(
					ResponsePropertyEnumValueRemovedId,
					[]any{enumVal, p.FullName(), info.ResponseStatus},
					"",
				).WithSources(baseSource, revisionSource)
				if values.OpenUnionStillAccepts(p.Property, p.PropertyDiff, enumVal, info.Referrers) {
					change = change.WithAdjustments(adjust.List{adjust.OpenUnion{}})
				}
				result = append(result, change)
			}
		})
	})

	return result
}
