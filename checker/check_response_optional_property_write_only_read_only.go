package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/object"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseOptionalPropertyBecameNonWriteOnlyId = "response-optional-property-became-not-write-only"
	ResponseOptionalPropertyBecameWriteOnlyId    = "response-optional-property-became-write-only"
	ResponseOptionalPropertyBecameReadOnlyId     = "response-optional-property-became-read-only"
	ResponseOptionalPropertyBecameNonReadOnlyId  = "response-optional-property-became-not-read-only"
)

func ResponseOptionalPropertyWriteOnlyReadOnlyCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.Parent.Revision.Properties[p.Name] == nil {
				// removed properties processed by the ResponseOptionalPropertyUpdatedCheck check
				return
			}
			if object.RequiredInBase(p.Referrers(), p.Property) {
				// skip required properties — checked at ResponseRequiredPropertyWriteOnlyReadOnlyCheck
				return
			}

			propName := p.FullName()

			if writeOnlyDiff := p.PropertyDiff.WriteOnlyDiff; writeOnlyDiff != nil {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "writeOnly")
				id := ResponseOptionalPropertyBecameNonWriteOnlyId
				if writeOnlyDiff.To == true {
					id = ResponseOptionalPropertyBecameWriteOnlyId
				}
				result = append(result, p.NewChange(
					id,
					[]any{propName, info.ResponseStatus},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}

			if readOnlyDiff := p.PropertyDiff.ReadOnlyDiff; readOnlyDiff != nil {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "readOnly")
				id := ResponseOptionalPropertyBecameNonReadOnlyId
				if readOnlyDiff.To == true {
					id = ResponseOptionalPropertyBecameReadOnlyId
				}
				result = append(result, p.NewChange(
					id,
					[]any{propName, info.ResponseStatus},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
