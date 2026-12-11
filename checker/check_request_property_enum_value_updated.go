package checker

import (
	"fmt"

	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestPropertyEnumValueRemovedId         = "request-property-enum-value-removed"
	RequestReadOnlyPropertyEnumValueRemovedId = "request-read-only-property-enum-value-removed"
	RequestPropertyEnumValueAddedId           = "request-property-enum-value-added"
)

func RequestPropertyEnumValueUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		var references *schemawalk.References
		referencesOnce := func() schemawalk.References {
			if references == nil {
				r := schemawalk.NewReferences(info.SchemaDiff)
				references = &r
			}
			return *references
		}
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			propName := p.FullName()

			for _, enumVal := range values.DeletedEnumValues(p.PropertyDiff) {
				if values.OpenUnionStillAccepts(p.Property, p.PropertyDiff, enumVal, referencesOnce) {
					continue
				}
				baseSource, revisionSource := location.SchemaDeletedItemSources(operationsSources, info.MethodDiff, p.PropertyDiff, "enum", fmt.Sprintf("%v", enumVal))

				id := RequestPropertyEnumValueRemovedId
				if p.PropertyDiff.Revision.ReadOnly {
					id = RequestReadOnlyPropertyEnumValueRemovedId
				}

				result = append(result, p.NewChange(
					id,
					[]any{enumVal, propName},
					"",
				).WithSources(baseSource, revisionSource))
			}

			for _, enumVal := range values.AddedEnumValues(p.PropertyDiff) {
				if values.OpenUnionAccepted(p.Property, p.PropertyDiff, enumVal, referencesOnce) {
					continue
				}
				baseSource, revisionSource := location.SchemaAddedItemSources(operationsSources, info.MethodDiff, p.PropertyDiff, "enum", fmt.Sprintf("%v", enumVal))
				result = append(result, p.NewChange(
					RequestPropertyEnumValueAddedId,
					[]any{enumVal, propName},
					"",
				).WithSources(baseSource, revisionSource))
			}
		})
	})

	return result
}
