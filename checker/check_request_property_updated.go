package checker

import (
	"slices"

	"github.com/oasdiff/oasdiff/checker/internal/deprecation"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestPropertyRemovedId = "request-property-removed"
	// A request that still sends the property is rejected, where on an open
	// object it would be accepted as an extra key.
	RequestPropertyRemovedWithAdditionalPropertiesFalseId = "request-property-removed-with-additional-properties-false"
	RequestPropertyRemovedWithDeprecationId               = "request-property-removed-with-deprecation"
	RequestPropertyRemovedBeforeSunsetId                  = "request-property-removed-before-sunset"
	NewRequiredRequestPropertyId                          = "new-required-request-property"
	NewRequiredRequestPropertyWithDefaultId               = "new-required-request-property-with-default"
	NewOptionalRequestPropertyId                          = "new-optional-request-property"
	RequestBodyWrappedInOneOfId                           = "request-body-wrapped-in-one-of"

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

	walkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		// One finding per wrapped body, not per property. Which one depends on
		// whether an alternative still accepts everything the base did: if none
		// does, a previously valid payload matches nothing; if one does, the
		// payload matches it but oneOf rejects it should it match a second
		// alternative too, which the spec does not say.
		// A nullable wrapping also matches this shape, but the claim filter
		// drops this change there (KindStructure is claimed and became-nullable
		// reports it), so no explicit precedence check is needed.
		if w := info.schemaDiff.OneOfWrappingDiff; !w.Empty() {
			id, comment := RequestBodyWrappedInOneOfId, ""
			if w.OriginalPreserved {
				id, comment = RequestBodyWrappedInOneOfOriginalPreservedId, WrappedInOneOfOriginalPreservedCommentId
			}
			result = append(result, info.newChange(id, nil, comment).WithSources(nil, nil))
		}

		info.walkRemovedProperties(func(prop mediaTypeAddedOrRemovedPropertyInfo) {
			if prop.property.ReadOnly {
				return
			}

			// A property that moved into a oneOf wrapping (#702) was not
			// removed from the contract, so the raw "property removed" finding
			// is a false positive. Suppress it; the breaking nature of the
			// wrapping is reported once per body as request-body-wrapped-in-one-of.
			if w := prop.Parent.OneOfWrappingDiff; w != nil && slices.Contains(w.MovedProperties, prop.Name) {
				return
			}

			id, extra, ok := deprecation.Removal(prop.property.Deprecated, prop.property.Extensions, deprecation.RemovalIds{
				Removed:         RequestPropertyRemovedId,
				WithDeprecation: RequestPropertyRemovedWithDeprecationId,
				BeforeSunset:    RequestPropertyRemovedBeforeSunsetId,
			})
			if !ok {
				return
			}
			args := append([]any{prop.FullName()}, extra...)
			if id == RequestPropertyRemovedId && revisionRejectsRemoved(prop.Property) {
				id = RequestPropertyRemovedWithAdditionalPropertiesFalseId
				args = append(args, closedByAdditionalProperties)
			}

			baseSource := location.PropertySource(operationsSources, info.operationItem.Base, prop.property)
			result = append(result, prop.newChange(
				id,
				args,
				"",
			).WithSources(baseSource, nil))
		})

		info.walkAddedProperties(func(prop mediaTypeAddedOrRemovedPropertyInfo) {
			if prop.property.ReadOnly {
				return
			}

			propName := prop.FullName()
			revisionSource := location.PropertySource(operationsSources, info.operationItem.Revision, prop.property)

			if requiredInRevision(prop.Property) {
				if prop.property.Default == nil {
					result = append(result, prop.newChange(
						NewRequiredRequestPropertyId,
						[]any{propName},
						"",
					).WithSources(nil, revisionSource))
				} else {
					result = append(result, prop.newChange(
						NewRequiredRequestPropertyWithDefaultId,
						[]any{propName},
						RequiredRequestPropertyWithDefaultCommentId,
					).WithSources(nil, revisionSource))
				}
			} else {
				result = append(result, prop.newChange(
					NewOptionalRequestPropertyId,
					[]any{propName},
					"",
				).WithSources(nil, revisionSource))
			}
		})
	})

	return result
}
