package checker

import (
	"slices"

	"github.com/oasdiff/oasdiff/checker/internal/deprecation"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseRequiredPropertyRemovedId          = "response-required-property-removed"
	ResponseRequiredWriteOnlyPropertyRemovedId = "response-required-write-only-property-removed"
	ResponseRequiredPropertyAddedId            = "response-required-property-added"
	ResponseRequiredWriteOnlyPropertyAddedId   = "response-required-write-only-property-added"
	ResponseBodyWrappedInOneOfId               = "response-body-wrapped-in-one-of"

	ResponseBodyWrappedInOneOfOriginalPreservedId = "response-body-wrapped-in-one-of-original-preserved"

	ResponseRequiredPropertyRemovedWithDeprecationId = "response-required-property-removed-with-deprecation"
	ResponseRequiredPropertyRemovedBeforeSunsetId    = "response-required-property-removed-before-sunset"
)

func ResponseRequiredPropertyUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	walkModifiedResponseSchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		// One finding per wrapped body, not per property, and the single
		// emission point for the response side. Which one depends on whether an
		// alternative still describes everything the base did: if none does, a
		// field that was guaranteed may now be absent; if one does, the
		// response still matches it, and the spec does not say whether it also
		// matches a second alternative, which oneOf rejects.
		// A nullable wrapping also matches this shape, but the claim filter
		// drops this change there (KindStructure is claimed and became-nullable
		// reports it), so no explicit precedence check is needed.
		if w := info.schemaDiff.OneOfWrappingDiff; !w.Empty() {
			id, comment := ResponseBodyWrappedInOneOfId, ""
			if w.OriginalPreserved {
				id, comment = ResponseBodyWrappedInOneOfOriginalPreservedId, WrappedInOneOfOriginalPreservedCommentId
			}
			result = append(result, info.newChange(id, nil, comment).WithSources(nil, nil))
		}

		// info.walkProperties reports modified properties only, so the added
		// and removed ones are walked here.
		info.walkRemovedProperties(func(prop addedOrRemovedPropertyInfo) {
			id := ResponseRequiredPropertyRemovedId
			if prop.property.WriteOnly {
				id = ResponseRequiredWriteOnlyPropertyRemovedId
			}
			if !slices.Contains(prop.parent.Base.Required, prop.propertyName) {
				// Covered by response-optional-property-removed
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

			args := []any{prop.fullName(), info.responseStatus}
			// A writeOnly property is not in responses, so its deprecation doesn't matter here.
			if !prop.property.WriteOnly {
				stageId, extra, ok := deprecation.Removal(prop.property.Deprecated, prop.property.Extensions, deprecation.RemovalIds{
					Removed:         ResponseRequiredPropertyRemovedId,
					WithDeprecation: ResponseRequiredPropertyRemovedWithDeprecationId,
					BeforeSunset:    ResponseRequiredPropertyRemovedBeforeSunsetId,
				})
				if !ok {
					return
				}
				id, args = stageId, append(args, extra...)
			}

			baseSource := location.PropertySource(operationsSources, info.operationItem.Base, prop.property)
			result = append(result, prop.newChange(
				id,
				args,
				"",
			).WithSources(baseSource, nil))
		})
		info.walkAddedProperties(func(prop addedOrRemovedPropertyInfo) {
			id := ResponseRequiredPropertyAddedId
			if prop.property.WriteOnly {
				id = ResponseRequiredWriteOnlyPropertyAddedId
			}
			if !slices.Contains(prop.parent.Revision.Required, prop.propertyName) {
				// Covered by response-optional-property-added
				return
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
