package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/object"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseRequiredPropertyBecameNonWriteOnlyId = "response-required-property-became-not-write-only"
	ResponseRequiredPropertyBecameWriteOnlyId    = "response-required-property-became-write-only"
	ResponseRequiredPropertyBecameReadOnlyId     = "response-required-property-became-read-only"
	ResponseRequiredPropertyBecameNonReadOnlyId  = "response-required-property-became-not-read-only"
)

func ResponseRequiredPropertyWriteOnlyReadOnlyCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.Parent.Revision.Properties[p.Name] == nil {
				// removed properties processed by the ResponseRequiredPropertyUpdatedCheck check
				return
			}
			if !object.RequiredInBase(p.Referrers(), p.Property) {
				// skip non-required properties
				return
			}

			propName := p.FullName()

			if writeOnlyDiff := p.PropertyDiff.WriteOnlyDiff; writeOnlyDiff != nil {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "writeOnly")
				id := ResponseRequiredPropertyBecameNonWriteOnlyId
				if writeOnlyDiff.To == true {
					id = ResponseRequiredPropertyBecameWriteOnlyId
				}
				// the change is the property becoming or ceasing to be
				// writeOnly, so writeOnly cannot excuse it
				result = append(result, p.NewChange(
					id,
					[]any{propName, info.ResponseStatus},
					"",
				).WithoutAdjustment(adjust.Guard(GuardWriteOnly)).WithSources(propBaseSource, propRevisionSource))
			}

			if readOnlyDiff := p.PropertyDiff.ReadOnlyDiff; readOnlyDiff != nil {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "readOnly")
				id := ResponseRequiredPropertyBecameNonReadOnlyId
				if readOnlyDiff.To == true {
					id = ResponseRequiredPropertyBecameReadOnlyId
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
