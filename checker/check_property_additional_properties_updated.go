package checker

import "github.com/oasdiff/oasdiff/diff"

const (
	RequestBodyAdditionalPropertiesNarrowedId     = "request-body-additional-properties-narrowed"
	RequestBodyAdditionalPropertiesWidenedId      = "request-body-additional-properties-widened"
	RequestPropertyAdditionalPropertiesNarrowedId = "request-property-additional-properties-narrowed"
	RequestPropertyAdditionalPropertiesWidenedId  = "request-property-additional-properties-widened"

	ResponseBodyAdditionalPropertiesNarrowedId     = "response-body-additional-properties-narrowed"
	ResponseBodyAdditionalPropertiesWidenedId      = "response-body-additional-properties-widened"
	ResponsePropertyAdditionalPropertiesNarrowedId = "response-property-additional-properties-narrowed"
	ResponsePropertyAdditionalPropertiesWidenedId  = "response-property-additional-properties-widened"
)

func RequestPropertyAdditionalPropertiesUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	walkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		result = append(result, extraKeysAdditionalProperties.changes(info, extraKeysIds{
			bodyNarrowed:     RequestBodyAdditionalPropertiesNarrowedId,
			bodyWidened:      RequestBodyAdditionalPropertiesWidenedId,
			propertyNarrowed: RequestPropertyAdditionalPropertiesNarrowedId,
			propertyWidened:  RequestPropertyAdditionalPropertiesWidenedId,
		})...)
	})

	return result
}

func ResponsePropertyAdditionalPropertiesUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	walkModifiedResponseSchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		result = append(result, extraKeysAdditionalProperties.changes(info, extraKeysIds{
			bodyNarrowed:     ResponseBodyAdditionalPropertiesNarrowedId,
			bodyWidened:      ResponseBodyAdditionalPropertiesWidenedId,
			propertyNarrowed: ResponsePropertyAdditionalPropertiesNarrowedId,
			propertyWidened:  ResponsePropertyAdditionalPropertiesWidenedId,
		}, info.responseStatus)...)
	})

	return result
}
