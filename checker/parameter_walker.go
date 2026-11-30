package checker

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// paramInfo is what walkModifiedParameters hands its processor.
type paramInfo struct {
	opInfo    opInfo
	location  string
	name      string
	paramDiff *diff.ParameterDiff
}

// operationParams is what walkOperationsParameters hands its processor.
type operationParams struct {
	opInfo opInfo
	diff.OperationParameters
}

// walkOperationsParameters invokes processor for every operation whose
// parameters changed, comparing the parameters each operation has, its own and
// its path item's, rather than each list where it is written.
func walkOperationsParameters(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config, processor func(o operationParams)) {
	parametersContext := diffReport.ParametersContext
	if parametersContext == nil {
		return
	}
	for _, operation := range parametersContext.Operations {
		path := operation.Path
		if operation.Webhook {
			path = webhookPathPrefix + path
		}
		processor(operationParams{
			opInfo:              newOpInfoFromDiff(config, operation.OperationPair, operationsSources, operation.Method, path),
			OperationParameters: operation,
		})
	}
}

// walkModifiedParameters invokes processor for every modified parameter of
// every operation whose parameters changed.
func walkModifiedParameters(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config, processor func(p paramInfo)) {
	walkOperationsParameters(diffReport, operationsSources, config, func(o operationParams) {
		for location, params := range o.ParametersDiff.Modified {
			for name, paramDiff := range params {
				processor(paramInfo{
					opInfo:    o.opInfo,
					location:  location,
					name:      name,
					paramDiff: paramDiff,
				})
			}
		}
	})
}

// newChange returns a change to the parameter's own schema.
func (p paramInfo) newChange(id string, args []any, comment string) ApiChange {
	return p.opInfo.NewApiChange(id, args, comment).WithSchema(p.paramDiff.SchemaDiff, p.paramDiff.SchemaDiff, "")
}

// walkProperties invokes processor for every modified property under the
// parameter's schema that schemawalk.Walker reaches.
func (p paramInfo) walkProperties(processor func(prop paramPropertyInfo)) {
	if p.paramDiff.SchemaDiff == nil {
		return
	}
	schemawalk.Walker{Enter: func(propertyPath, propertyName string, propertyDiff, parent *diff.SchemaDiff, underAllOf bool) {
		processor(paramPropertyInfo{
			paramInfo:    p,
			propertyPath: propertyPath,
			propertyName: propertyName,
			underAllOf:   underAllOf,
			propertyDiff: propertyDiff,
			parent:       parent,
		})
	}}.Walk(p.paramDiff.SchemaDiff)
}

// paramPropertyInfo is what paramInfo.walkProperties hands its processor. It
// embeds paramInfo so the parameter-level fields are promoted onto it.
type paramPropertyInfo struct {
	paramInfo
	propertyPath string
	propertyName string
	underAllOf   bool
	propertyDiff *diff.SchemaDiff
	parent       *diff.SchemaDiff
}

// fullName returns the path of the property from the parameter's schema.
func (p paramPropertyInfo) fullName() string {
	return schemawalk.PropertyFullName(p.propertyPath, p.propertyName)
}

// newChange shadows the promoted parameter-level helper so the change records
// the property's own schema diff, and adds what the walk knows about the
// place it was found at.
func (p paramPropertyInfo) newChange(id string, args []any, comment string) ApiChange {
	return p.paramInfo.newChange(id, args, comment).WithSchema(p.paramDiff.SchemaDiff, p.propertyDiff, p.fullName()).
		WithAllOfDisclaimers(p.underAllOf, p.propertyDiff)
}

// walkAddedProperties invokes processor for every property added under the
// parameter's schema.
func (p paramInfo) walkAddedProperties(processor func(prop paramAddedPropertyInfo)) {
	schemawalk.AddedProperties(p.paramDiff.SchemaDiff, func(propertyPath string, propertyName string, property *openapi3.Schema, parent *diff.SchemaDiff, underAllOf bool) {
		processor(paramAddedPropertyInfo{
			paramInfo:    p,
			propertyPath: propertyPath,
			propertyName: propertyName,
			underAllOf:   underAllOf,
			property:     property,
			parent:       parent,
		})
	})
}

// paramAddedPropertyInfo is what paramInfo.walkAddedProperties hands its
// processor. An added property has a schema but no diff, so the change is
// recorded at the schema it was added to.
type paramAddedPropertyInfo struct {
	paramInfo
	propertyPath string
	propertyName string
	underAllOf   bool
	property     *openapi3.Schema
	parent       *diff.SchemaDiff
}

// fullName returns the path of the property from the parameter's schema.
func (p paramAddedPropertyInfo) fullName() string {
	return schemawalk.PropertyFullName(p.propertyPath, p.propertyName)
}

func (p paramAddedPropertyInfo) newChange(id string, args []any, comment string) ApiChange {
	return p.paramInfo.newChange(id, args, comment).WithSchema(p.paramDiff.SchemaDiff, p.parent, p.fullName()).
		WithAllOfDisclaimers(p.underAllOf, nil)
}
