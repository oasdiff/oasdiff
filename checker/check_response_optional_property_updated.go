package checker

import (
	"slices"

	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseOptionalPropertyRemovedId          = "response-optional-property-removed"
	ResponseOptionalWriteOnlyPropertyRemovedId = "response-optional-write-only-property-removed"
	ResponseOptionalPropertyAddedId            = "response-optional-property-added"
	ResponseOptionalWriteOnlyPropertyAddedId   = "response-optional-write-only-property-added"
)

func ResponseOptionalPropertyUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	walkModifiedResponseSchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		// info.walkProperties reports modified properties only, so the added
		// and removed ones are walked here.
		info.walkRemovedProperties(func(prop addedOrRemovedPropertyInfo) {
			if slices.Contains(prop.parent.Base.Required, prop.propertyName) {
				// covered by response-required-property-removed
				return
			}

			// A property that moved into a oneOf wrapping (#702) was not
			// removed from the contract, so the raw "property removed"
			// finding is a false positive. Suppress it; the breaking nature
			// of the wrapping is reported once per body as
			// response-body-wrapped-in-one-of.
			if w := prop.parent.OneOfWrappingDiff; w != nil && slices.Contains(w.MovedProperties, prop.propertyName) {
				return
			}
			id := ResponseOptionalPropertyRemovedId
			if prop.property.WriteOnly {
				id = ResponseOptionalWriteOnlyPropertyRemovedId
			}
			baseSource := location.PropertySource(operationsSources, info.operationItem.Base, prop.property)
			result = append(result, prop.newChange(
				id,
				[]any{prop.fullName(), info.responseStatus},
				"",
			).WithSources(baseSource, nil))
		})

		info.walkAddedProperties(func(prop addedOrRemovedPropertyInfo) {
			if slices.Contains(prop.parent.Revision.Required, prop.propertyName) {
				// covered by response-required-property-added
				return
			}
			id := ResponseOptionalPropertyAddedId
			if prop.property.WriteOnly {
				id = ResponseOptionalWriteOnlyPropertyAddedId
			}
			revisionSource := location.PropertySource(operationsSources, info.operationItem.Revision, prop.property)
			result = append(result, prop.newChange(
				id,
				[]any{prop.fullName(), info.responseStatus},
				"",
			).WithSources(nil, revisionSource))
		})
	})

	return result
}
