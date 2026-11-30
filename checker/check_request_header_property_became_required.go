package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestHeaderPropertyBecameRequiredId = "request-header-property-became-required"
)

func RequestHeaderPropertyBecameRequiredCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	walkModifiedParameters(diffReport, operationsSources, config, func(p paramInfo) {
		if p.location != "header" {
			return
		}
		if p.paramDiff.SchemaDiff == nil {
			return
		}

		if p.paramDiff.SchemaDiff.RequiredDiff != nil {
			for _, changedRequiredPropertyName := range p.paramDiff.SchemaDiff.RequiredDiff.Added {
				if p.paramDiff.SchemaDiff.Revision.Properties[changedRequiredPropertyName] == nil {
					continue
				}
				if p.paramDiff.SchemaDiff.Revision.Properties[changedRequiredPropertyName].Value.ReadOnly {
					continue
				}

				if p.paramDiff.SchemaDiff.Base.Properties[changedRequiredPropertyName] == nil {
					// new added required properties processed via the new-required-request-header-property check
					continue
				}

				baseSource, revisionSource := location.SchemaAddedItemSources(operationsSources, p.opInfo.operations, p.paramDiff.SchemaDiff, "required", changedRequiredPropertyName)
				result = append(result, p.newChange(
					RequestHeaderPropertyBecameRequiredId,
					[]any{p.name, changedRequiredPropertyName},
					"",
				).WithSources(baseSource, revisionSource))
			}
		}

		p.walkProperties(func(prop paramPropertyInfo) {
			requiredDiff := prop.propertyDiff.RequiredDiff
			if requiredDiff == nil {
				return
			}
			for _, changedRequiredPropertyName := range requiredDiff.Added {
				if prop.propertyDiff.Revision.Properties[changedRequiredPropertyName] == nil {
					continue
				}
				if prop.propertyDiff.Revision.Properties[changedRequiredPropertyName].Value.ReadOnly {
					continue
				}
				propBaseSource, propRevisionSource := location.SchemaAddedItemSources(operationsSources, p.opInfo.operations, prop.propertyDiff, "required", changedRequiredPropertyName)
				// The walk is at the schema that lists the property as required,
				// and the change is about the property, so it is recorded there.
				changedPropertyPath := schemawalk.PropertyFullName(prop.fullName(), changedRequiredPropertyName)
				result = append(result, prop.newChange(
					RequestHeaderPropertyBecameRequiredId,
					[]any{p.name, changedPropertyPath},
					"",
				).WithSchema(p.paramDiff.SchemaDiff, prop.propertyDiff, changedPropertyPath).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})
	return result
}
