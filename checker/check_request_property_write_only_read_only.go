package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/object"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/internal/oasversion"
)

const (
	RequestOptionalPropertyBecameNonWriteOnlyCheckId = "request-optional-property-became-not-write-only"
	RequestOptionalPropertyBecameWriteOnlyCheckId    = "request-optional-property-became-write-only"
	RequestOptionalPropertyBecameReadOnlyCheckId     = "request-optional-property-became-read-only"
	RequestOptionalPropertyBecameNonReadOnlyCheckId  = "request-optional-property-became-not-read-only"
	RequestRequiredPropertyBecameNonWriteOnlyCheckId = "request-required-property-became-not-write-only"
	RequestRequiredPropertyBecameWriteOnlyCheckId    = "request-required-property-became-write-only"
	RequestRequiredPropertyBecameReadOnlyCheckId     = "request-required-property-became-read-only"
	RequestRequiredPropertyBecameNonReadOnlyCheckId  = "request-required-property-became-not-read-only"
	RequestRequiredPropertyBecameNonReadOnly31Id     = "request-required-property-became-not-read-only-in-openapi-31"
	RequiredInRequestsCommentId                      = "required-in-requests-comment"
	RequestPropertyBecameReadOnlyCommentId           = "request-property-became-read-only-comment"
)

func RequestPropertyWriteOnlyReadOnlyCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.Parent.Revision.Properties[p.Name] == nil {
				// removed properties processed by the RequestOptionalPropertyUpdatedCheck check
				return
			}
			// a property added to or removed from required is reported by
			// RequestPropertyRequiredUpdatedCheck
			requiredOnBothSides := object.RequiredInBase(p.Referrers(), p.Property) &&
				object.RequiredInRevision(p.Referrers(), p.Property)
			propName := p.FullName()

			if writeOnlyDiff := p.PropertyDiff.WriteOnlyDiff; writeOnlyDiff != nil {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "writeOnly")
				var id string
				if requiredOnBothSides {
					id = RequestRequiredPropertyBecameNonWriteOnlyCheckId
					if writeOnlyDiff.To == true {
						id = RequestRequiredPropertyBecameWriteOnlyCheckId
					}
				} else {
					id = RequestOptionalPropertyBecameNonWriteOnlyCheckId
					if writeOnlyDiff.To == true {
						id = RequestOptionalPropertyBecameWriteOnlyCheckId
					}
				}
				result = append(result, p.NewChange(
					id,
					[]any{propName},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}

			if readOnlyDiff := p.PropertyDiff.ReadOnlyDiff; readOnlyDiff != nil {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "readOnly")
				var id, comment string
				if requiredOnBothSides {
					id = RequestRequiredPropertyBecameNonReadOnlyCheckId
					if readOnlyDiff.To == true {
						id = RequestRequiredPropertyBecameReadOnlyCheckId
					}
				} else {
					id = RequestOptionalPropertyBecameNonReadOnlyCheckId
					if readOnlyDiff.To == true {
						id = RequestOptionalPropertyBecameReadOnlyCheckId
					}
				}
				if readOnlyDiff.To == true {
					comment = RequestPropertyBecameReadOnlyCommentId
				} else if requiredOnBothSides && oasversion.Of(diffReport.BaseOpenAPI) == oasversion.OpenAPI31 {
					// 3.0 applies required to a readOnly property in responses
					// only, 3.1 and later in requests too, so in 3.1 the
					// property was already required in requests
					id = RequestRequiredPropertyBecameNonReadOnly31Id
					comment = RequiredInRequestsCommentId
				}
				// the change is the property becoming or ceasing to be
				// readOnly, so readOnly cannot excuse it
				result = append(result, p.NewChange(
					id,
					[]any{propName},
					comment,
				).WithoutAdjustment(adjust.Guard(GuardReadOnly)).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
