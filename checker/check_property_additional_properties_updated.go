package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/location"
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

// additionalPropertiesIds are the ids that one side of the wire reports a
// change of additionalProperties with.
type additionalPropertiesIds struct {
	bodyNarrowed, bodyWidened         string
	propertyNarrowed, propertyWidened string
}

func RequestPropertyAdditionalPropertiesUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	walkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		result = append(result, additionalPropertiesChanges(info, additionalPropertiesIds{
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
		result = append(result, additionalPropertiesChanges(info, additionalPropertiesIds{
			bodyNarrowed:     ResponseBodyAdditionalPropertiesNarrowedId,
			bodyWidened:      ResponseBodyAdditionalPropertiesWidenedId,
			propertyNarrowed: ResponsePropertyAdditionalPropertiesNarrowedId,
			propertyWidened:  ResponsePropertyAdditionalPropertiesWidenedId,
		}, info.responseStatus)...)
	})

	return result
}

// additionalPropertiesChanges reports the body that info describes, and each
// of its properties, if its additionalProperties admits fewer extra keys than
// before (narrowed) or more (widened). The message arguments are the two
// forms, after the property's name for a property, followed by statusArgs:
// the status of a response, and nothing for a request.
func additionalPropertiesChanges(info mediaTypeInfo, ids additionalPropertiesIds, statusArgs ...any) Changes {
	var result Changes

	if from, to, narrowed, widened := additionalPropertiesChange(info.schemaDiff); narrowed || widened {
		id := ids.bodyWidened
		if narrowed {
			id = ids.bodyNarrowed
		}
		baseSource, revisionSource := location.SchemaFieldSources(info.operationsSources, info.operationItem, info.schemaDiff, "additionalProperties")
		args := append([]any{from.String(), to.String()}, statusArgs...)
		result = append(result, info.newChange(id, args, "").withSources(baseSource, revisionSource))
	}

	info.walkProperties(func(p mediaTypePropertyInfo) {
		from, to, narrowed, widened := additionalPropertiesChange(p.propertyDiff)
		if !narrowed && !widened {
			return
		}
		id := ids.propertyWidened
		if narrowed {
			id = ids.propertyNarrowed
		}
		baseSource, revisionSource := location.SchemaFieldSources(info.operationsSources, info.operationItem, p.propertyDiff, "additionalProperties")
		args := append([]any{p.FullName(), from.String(), to.String()}, statusArgs...)
		result = append(result, p.newChange(id, args, "").withSources(baseSource, revisionSource))
	})

	return result
}

// additionalPropertiesChange reports whether the set of extra keys an object
// admits shrank (narrowed) or grew (widened). Edits inside an existing
// additionalProperties subschema are left to the subschema traversal.
func additionalPropertiesChange(schemaDiff *diff.SchemaDiff) (from, to additionalPropertiesMode, narrowed, widened bool) {
	if schemaDiff == nil || (schemaDiff.AdditionalPropertiesAllowedDiff == nil &&
		(schemaDiff.AdditionalPropertiesDiff == nil || (!schemaDiff.AdditionalPropertiesDiff.SchemaAdded && !schemaDiff.AdditionalPropertiesDiff.SchemaDeleted))) {
		return
	}
	from = getAdditionalPropertiesMode(schemaDiff.Base)
	to = getAdditionalPropertiesMode(schemaDiff.Revision)
	return from, to, to > from, to < from
}
