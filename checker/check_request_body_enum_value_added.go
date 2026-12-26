package checker

import (
	"fmt"

	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyEnumValueAddedId = "request-body-enum-value-added"
)

func RequestBodyEnumValueAddedCheck(diffReport *diff.Comparison, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, config, func(info diffwalk.MediaTypeInfo) {
		for _, enumVal := range values.AddedEnumValues(info.SchemaDiff) {
			baseSource, revisionSource := location.SchemaAddedItemSources(info.OpInfo, info.SchemaDiff, "enum", fmt.Sprintf("%v", enumVal))
			result = append(result, info.NewChange(RequestBodyEnumValueAddedId, []any{enumVal}, "").
				WithSources(baseSource, revisionSource).WithAdjustments(info.AddedEnumValueAdjustments(enumVal)))
		}
	})

	return result
}
