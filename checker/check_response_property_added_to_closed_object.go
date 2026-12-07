package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponsePropertyAddedWithAdditionalPropertiesFalseId = "response-property-added-with-additional-properties-false"

	closedByAdditionalProperties = "additionalProperties: false"
)

// ResponsePropertyAddedToClosedObjectCheck reports a property added to a
// response object that was closed by additionalProperties: false in the base
// spec. Clients that validate against the previous schema reject the new key,
// so unlike an addition to an open object this is breaking.
func ResponsePropertyAddedToClosedObjectCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	walkModifiedResponseSchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		info.walkAddedProperties(func(prop mediaTypeAddedOrRemovedPropertyInfo) {
			if !isClosedResponseObject(prop.Parent) {
				return
			}
			if prop.property.WriteOnly {
				return
			}
			revisionSource := location.PropertySource(operationsSources, info.operationItem.Revision, prop.property)
			result = append(result, prop.newChange(
				ResponsePropertyAddedWithAdditionalPropertiesFalseId,
				[]any{prop.FullName(), info.responseStatus, closedByAdditionalProperties},
				"",
			).WithSources(nil, revisionSource))
		})
	})

	return result
}

// isClosedResponseObject reports whether parent was closed by
// additionalProperties: false in the base spec.
func isClosedResponseObject(parent *diff.SchemaDiff) bool {
	return parent != nil && getAdditionalPropertiesMode(parent.Base) == additionalPropertiesNone
}
