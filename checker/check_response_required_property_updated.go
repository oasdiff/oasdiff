package checker

import (
	"slices"

	"github.com/oasdiff/oasdiff/checker/internal/deprecation"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/object"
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

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		// One finding per wrapped body, not per property, and the single
		// emission point for the response side. Which one depends on whether an
		// alternative still describes everything the base did: if none does, a
		// field that was guaranteed may now be absent; if one does, the
		// response still matches it, and the spec does not say whether it also
		// matches a second alternative, which oneOf rejects.
		// A nullable wrapping also matches this shape, but the claim filter
		// drops this change there (KindStructure is claimed and became-nullable
		// reports it), so no explicit precedence check is needed.
		if w := info.SchemaDiff.OneOfWrappingDiff; !w.Empty() {
			id, comment := ResponseBodyWrappedInOneOfId, ""
			if w.OriginalPreserved {
				id, comment = ResponseBodyWrappedInOneOfOriginalPreservedId, WrappedInOneOfOriginalPreservedCommentId
			}
			result = append(result, info.NewChange(id, nil, comment).WithSources(nil, nil))
		}

		info.WalkRemovedProperties(func(prop diffwalk.MediaTypeAddedOrRemovedPropertyInfo) {
			id := ResponseRequiredPropertyRemovedId
			if prop.Schema.WriteOnly {
				id = ResponseRequiredWriteOnlyPropertyRemovedId
			}
			if !object.RequiredInBase(prop.Property) {
				// Covered by response-optional-property-removed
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

			args := []any{prop.FullName(), info.ResponseStatus}
			// A writeOnly property is not in responses, so its deprecation doesn't matter here.
			if !prop.Schema.WriteOnly {
				stageId, extra, ok := deprecation.Removal(prop.Schema.Deprecated, prop.Schema.Extensions, deprecation.RemovalIds{
					Removed:         ResponseRequiredPropertyRemovedId,
					WithDeprecation: ResponseRequiredPropertyRemovedWithDeprecationId,
					BeforeSunset:    ResponseRequiredPropertyRemovedBeforeSunsetId,
				})
				if !ok {
					return
				}
				id, args = stageId, append(args, extra...)
			}

			baseSource := location.PropertySource(operationsSources, info.MethodDiff.Base, prop.Schema)
			result = append(result, prop.NewChange(
				id,
				args,
				"",
			).WithSources(baseSource, nil))
		})
		info.WalkAddedProperties(func(prop diffwalk.MediaTypeAddedOrRemovedPropertyInfo) {
			id := ResponseRequiredPropertyAddedId
			if prop.Schema.WriteOnly {
				id = ResponseRequiredWriteOnlyPropertyAddedId
			}
			if !object.RequiredInRevision(prop.Property) {
				// Covered by response-optional-property-added
				return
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
