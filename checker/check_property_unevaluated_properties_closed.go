package checker

import "github.com/oasdiff/oasdiff/diff"

const (
	RequestBodyUnevaluatedPropertiesNarrowedId      = "request-body-unevaluated-properties-narrowed"
	RequestBodyUnevaluatedPropertiesWidenedId       = "request-body-unevaluated-properties-widened"
	RequestPropertyUnevaluatedPropertiesNarrowedId  = "request-property-unevaluated-properties-narrowed"
	RequestPropertyUnevaluatedPropertiesWidenedId   = "request-property-unevaluated-properties-widened"
	ResponseBodyUnevaluatedPropertiesNarrowedId     = "response-body-unevaluated-properties-narrowed"
	ResponseBodyUnevaluatedPropertiesWidenedId      = "response-body-unevaluated-properties-widened"
	ResponsePropertyUnevaluatedPropertiesNarrowedId = "response-property-unevaluated-properties-narrowed"
	ResponsePropertyUnevaluatedPropertiesWidenedId  = "response-property-unevaluated-properties-widened"
)

// RequestPropertyUnevaluatedPropertiesClosedCheck reports a request body or
// property whose unevaluatedProperties became false or stopped being false.
func RequestPropertyUnevaluatedPropertiesClosedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	walkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		result = append(result, extraKeysUnevaluatedProperties.changes(info, extraKeysIds{
			bodyNarrowed:     RequestBodyUnevaluatedPropertiesNarrowedId,
			bodyWidened:      RequestBodyUnevaluatedPropertiesWidenedId,
			propertyNarrowed: RequestPropertyUnevaluatedPropertiesNarrowedId,
			propertyWidened:  RequestPropertyUnevaluatedPropertiesWidenedId,
		})...)
	})

	return result
}

// ResponsePropertyUnevaluatedPropertiesClosedCheck reports a response body or
// property whose unevaluatedProperties became false or stopped being false.
func ResponsePropertyUnevaluatedPropertiesClosedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	walkModifiedResponseSchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		result = append(result, extraKeysUnevaluatedProperties.changes(info, extraKeysIds{
			bodyNarrowed:     ResponseBodyUnevaluatedPropertiesNarrowedId,
			bodyWidened:      ResponseBodyUnevaluatedPropertiesWidenedId,
			propertyNarrowed: ResponsePropertyUnevaluatedPropertiesNarrowedId,
			propertyWidened:  ResponsePropertyUnevaluatedPropertiesWidenedId,
		}, info.responseStatus)...)
	})

	return result
}
