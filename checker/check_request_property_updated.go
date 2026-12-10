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
	RequestPropertyRemovedId                = "request-property-removed"
	RequestPropertyRemovedWithDeprecationId = "request-property-removed-with-deprecation"
	RequestPropertyRemovedBeforeSunsetId    = "request-property-removed-before-sunset"
	NewRequiredRequestPropertyId            = "new-required-request-property"
	NewRequiredRequestPropertyWithDefaultId = "new-required-request-property-with-default"
	NewOptionalRequestPropertyId            = "new-optional-request-property"
	RequestBodyWrappedInOneOfId             = "request-body-wrapped-in-one-of"

	RequestBodyWrappedInOneOfOriginalPreservedId = "request-body-wrapped-in-one-of-original-preserved"

	// Shared by the request and response wrapped-in-one-of-original-preserved
	// checks. The spec does not say whether the alternatives overlap, and
	// oneOf rejects a payload matching more than one, so a payload that was
	// valid before may or may not still be accepted.
	WrappedInOneOfOriginalPreservedCommentId = "wrapped-in-one-of-original-preserved-warning-comment"

	// Shared by the two "required request property with a default" checks. A
	// request that omits a required property is invalid under the new contract
	// whether or not the property has a default: the default is a server-side
	// fallback, not a rule that makes the omitted property valid. So these are
	// breaking (ERR), same as the no-default siblings, with this comment
	// explaining why the default does not make them safe.
	RequiredRequestPropertyWithDefaultCommentId = "required-request-property-with-default-error-comment"
)

func RequestPropertyUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		// One finding per wrapped body, not per property. Which one depends on
		// whether an alternative still accepts everything the base did: if none
		// does, a previously valid payload matches nothing; if one does, the
		// payload matches it but oneOf rejects it should it match a second
		// alternative too, which the spec does not say.
		// A nullable wrapping also matches this shape, but the claim filter
		// drops this change there (KindStructure is claimed and became-nullable
		// reports it), so no explicit precedence check is needed.
		if w := info.SchemaDiff.OneOfWrappingDiff; !w.Empty() {
			id, comment := RequestBodyWrappedInOneOfId, ""
			if w.OriginalPreserved {
				id, comment = RequestBodyWrappedInOneOfOriginalPreservedId, WrappedInOneOfOriginalPreservedCommentId
			}
			result = append(result, info.NewChange(id, nil, comment).WithSources(nil, nil))
		}

		info.WalkRemovedProperties(func(prop diffwalk.MediaTypeAddedOrRemovedPropertyInfo) {
			if prop.Schema.ReadOnly {
				return
			}

			// A property that moved into a oneOf wrapping (#702) was not
			// removed from the contract, so the raw "property removed" finding
			// is a false positive. Suppress it; the breaking nature of the
			// wrapping is reported once per body as request-body-wrapped-in-one-of.
			if w := prop.Parent.OneOfWrappingDiff; w != nil && slices.Contains(w.MovedProperties, prop.Name) {
				return
			}

			id, extra, ok := deprecation.Removal(prop.Schema.Deprecated, prop.Schema.Extensions, deprecation.RemovalIds{
				Removed:         RequestPropertyRemovedId,
				WithDeprecation: RequestPropertyRemovedWithDeprecationId,
				BeforeSunset:    RequestPropertyRemovedBeforeSunsetId,
			})
			if !ok {
				return
			}
			args := append([]any{prop.FullName()}, extra...)

			baseSource := location.PropertySource(operationsSources, info.MethodDiff.Base, prop.Schema)
			result = append(result, prop.NewChange(
				id,
				args,
				"",
			).WithAdjustments(additionalPropertiesFalse(DirectionRequest, prop.Property)).
				WithAdjustments(removal(object.RequiredInBase(prop.Property))).
				WithSources(baseSource, nil))
		})

		info.WalkAddedProperties(func(prop diffwalk.MediaTypeAddedOrRemovedPropertyInfo) {
			if prop.Schema.ReadOnly {
				return
			}

			propName := prop.FullName()
			revisionSource := location.PropertySource(operationsSources, info.MethodDiff.Revision, prop.Schema)

			if object.RequiredInRevision(prop.Property) {
				if prop.Schema.Default == nil {
					result = append(result, prop.NewChange(
						NewRequiredRequestPropertyId,
						[]any{propName},
						"",
					).WithSources(nil, revisionSource))
				} else {
					result = append(result, prop.NewChange(
						NewRequiredRequestPropertyWithDefaultId,
						[]any{propName},
						RequiredRequestPropertyWithDefaultCommentId,
					).WithSources(nil, revisionSource))
				}
			} else {
				result = append(result, prop.NewChange(
					NewOptionalRequestPropertyId,
					[]any{propName},
					"",
				).WithSources(nil, revisionSource))
			}
		})
	})

	return result
}
