package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/object"
	"github.com/oasdiff/oasdiff/diff"
)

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

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		result = append(result, extraKeysChanges(object.AdditionalProperties, info,
			extraKeysIds{narrowed: RequestBodyAdditionalPropertiesNarrowedId, widened: RequestBodyAdditionalPropertiesWidenedId},
			extraKeysIds{narrowed: RequestPropertyAdditionalPropertiesNarrowedId, widened: RequestPropertyAdditionalPropertiesWidenedId},
		)...)
	})

	return result
}

func ResponsePropertyAdditionalPropertiesUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		result = append(result, extraKeysChanges(object.AdditionalProperties, info,
			extraKeysIds{narrowed: ResponseBodyAdditionalPropertiesNarrowedId, widened: ResponseBodyAdditionalPropertiesWidenedId},
			extraKeysIds{narrowed: ResponsePropertyAdditionalPropertiesNarrowedId, widened: ResponsePropertyAdditionalPropertiesWidenedId},
			info.ResponseStatus)...)
	})

	return result
}
