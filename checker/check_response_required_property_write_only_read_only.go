package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/adjust"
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

	walkModifiedResponseSchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		info.walkProperties(func(p mediaTypePropertyInfo) {
			if p.Parent.Revision.Properties[p.Name] == nil {
				// removed properties processed by the ResponseRequiredPropertyUpdatedCheck check
				return
			}
			if !object.RequiredInBase(p.Property) {
				// skip non-required properties
				return
			}

			propName := p.FullName()

			if writeOnlyDiff := p.propertyDiff.WriteOnlyDiff; writeOnlyDiff != nil {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.methodDiff, p.propertyDiff, "writeOnly")
				id := ResponseRequiredPropertyBecameNonWriteOnlyId
				if writeOnlyDiff.To == true {
					id = ResponseRequiredPropertyBecameWriteOnlyId
				}
				// the change is the property becoming or ceasing to be
				// writeOnly, so writeOnly cannot excuse it
				result = append(result, p.newChange(
					id,
					[]any{propName, info.responseStatus},
					"",
				).WithoutAdjustment(adjust.Guard(GuardWriteOnly)).WithSources(propBaseSource, propRevisionSource))
			}

			if readOnlyDiff := p.propertyDiff.ReadOnlyDiff; readOnlyDiff != nil {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.methodDiff, p.propertyDiff, "readOnly")
				id := ResponseRequiredPropertyBecameNonReadOnlyId
				if readOnlyDiff.To == true {
					id = ResponseRequiredPropertyBecameReadOnlyId
				}
				result = append(result, p.newChange(
					id,
					[]any{propName, info.responseStatus},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
