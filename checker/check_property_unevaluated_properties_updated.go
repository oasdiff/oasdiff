package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/object"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyUnevaluatedPropertiesAddedId        = "request-body-unevaluated-properties-added"
	RequestBodyUnevaluatedPropertiesRemovedId      = "request-body-unevaluated-properties-removed"
	RequestBodyUnevaluatedPropertiesNarrowedId     = "request-body-unevaluated-properties-narrowed"
	RequestBodyUnevaluatedPropertiesWidenedId      = "request-body-unevaluated-properties-widened"
	RequestPropertyUnevaluatedPropertiesAddedId    = "request-property-unevaluated-properties-added"
	RequestPropertyUnevaluatedPropertiesRemovedId  = "request-property-unevaluated-properties-removed"
	RequestPropertyUnevaluatedPropertiesNarrowedId = "request-property-unevaluated-properties-narrowed"
	RequestPropertyUnevaluatedPropertiesWidenedId  = "request-property-unevaluated-properties-widened"

	ResponseBodyUnevaluatedPropertiesAddedId        = "response-body-unevaluated-properties-added"
	ResponseBodyUnevaluatedPropertiesRemovedId      = "response-body-unevaluated-properties-removed"
	ResponseBodyUnevaluatedPropertiesNarrowedId     = "response-body-unevaluated-properties-narrowed"
	ResponseBodyUnevaluatedPropertiesWidenedId      = "response-body-unevaluated-properties-widened"
	ResponsePropertyUnevaluatedPropertiesAddedId    = "response-property-unevaluated-properties-added"
	ResponsePropertyUnevaluatedPropertiesRemovedId  = "response-property-unevaluated-properties-removed"
	ResponsePropertyUnevaluatedPropertiesNarrowedId = "response-property-unevaluated-properties-narrowed"
	ResponsePropertyUnevaluatedPropertiesWidenedId  = "response-property-unevaluated-properties-widened"
)

// RequestPropertyUnevaluatedPropertiesUpdatedCheck reports a request body or
// property whose unevaluatedProperties changed between true, false and a
// subschema.
func RequestPropertyUnevaluatedPropertiesUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		result = append(result, extraKeysChanges(object.UnevaluatedProperties, info,
			extraKeysIds{
				narrowed: RequestBodyUnevaluatedPropertiesNarrowedId,
				widened:  RequestBodyUnevaluatedPropertiesWidenedId,
				added:    RequestBodyUnevaluatedPropertiesAddedId,
				removed:  RequestBodyUnevaluatedPropertiesRemovedId,
			},
			extraKeysIds{
				narrowed: RequestPropertyUnevaluatedPropertiesNarrowedId,
				widened:  RequestPropertyUnevaluatedPropertiesWidenedId,
				added:    RequestPropertyUnevaluatedPropertiesAddedId,
				removed:  RequestPropertyUnevaluatedPropertiesRemovedId,
			},
		)...)
	})

	return result
}

// ResponsePropertyUnevaluatedPropertiesUpdatedCheck reports a response body or
// property whose unevaluatedProperties changed between true, false and a
// subschema.
func ResponsePropertyUnevaluatedPropertiesUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		result = append(result, extraKeysChanges(object.UnevaluatedProperties, info,
			extraKeysIds{
				narrowed: ResponseBodyUnevaluatedPropertiesNarrowedId,
				widened:  ResponseBodyUnevaluatedPropertiesWidenedId,
				added:    ResponseBodyUnevaluatedPropertiesAddedId,
				removed:  ResponseBodyUnevaluatedPropertiesRemovedId,
			},
			extraKeysIds{
				narrowed: ResponsePropertyUnevaluatedPropertiesNarrowedId,
				widened:  ResponsePropertyUnevaluatedPropertiesWidenedId,
				added:    ResponsePropertyUnevaluatedPropertiesAddedId,
				removed:  ResponsePropertyUnevaluatedPropertiesRemovedId,
			},
			info.ResponseStatus,
		)...)
	})

	return result
}
