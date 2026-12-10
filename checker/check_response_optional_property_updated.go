package checker

import (
	"slices"

	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/object"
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

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkRemovedProperties(func(prop diffwalk.MediaTypeAddedOrRemovedPropertyInfo) {
			if object.RequiredInBase(prop.Property) {
				// covered by response-required-property-removed
				return
			}

			// A property that moved into a oneOf wrapping (#702) was not
			// removed from the contract, so the raw "property removed"
			// finding is a false positive. Suppress it; the breaking nature
			// of the wrapping is reported once per body as
			// response-body-wrapped-in-one-of.
			if w := prop.Parent.OneOfWrappingDiff; w != nil && slices.Contains(w.MovedProperties, prop.Name) {
				return
			}
			id := ResponseOptionalPropertyRemovedId
			if prop.Schema.WriteOnly {
				id = ResponseOptionalWriteOnlyPropertyRemovedId
			}
			baseSource := location.PropertySource(operationsSources, info.MethodDiff.Base, prop.Schema)
			result = append(result, prop.NewChange(
				id,
				[]any{prop.FullName(), info.ResponseStatus},
				"",
			).WithSources(baseSource, nil))
		})

		info.WalkAddedProperties(func(prop diffwalk.MediaTypeAddedOrRemovedPropertyInfo) {
			if object.RequiredInRevision(prop.Property) {
				// covered by response-required-property-added
				return
			}
			id := ResponseOptionalPropertyAddedId
			if prop.Schema.WriteOnly {
				id = ResponseOptionalWriteOnlyPropertyAddedId
			}
			revisionSource := location.PropertySource(operationsSources, info.MethodDiff.Revision, prop.Schema)
			result = append(result, prop.NewChange(
				id,
				[]any{prop.FullName(), info.ResponseStatus},
				"",
			).WithAdjustments(additionalPropertiesFalse(DirectionResponse, prop.Property)).WithSources(nil, revisionSource))
		})
	})

	return result
}
