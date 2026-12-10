package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyListOfTypesWidenedId      = "request-body-list-of-types-widened"
	RequestBodyListOfTypesNarrowedId     = "request-body-list-of-types-narrowed"
	RequestPropertyListOfTypesWidenedId  = "request-property-list-of-types-widened"
	RequestPropertyListOfTypesNarrowedId = "request-property-list-of-types-narrowed"
)

func RequestPropertyListOfTypesChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		opInfo := diffwalk.NewOpInfoFromDiff(config, info.MethodDiff, operationsSources, info.Method, info.OperationPath)

		// Body-level
		result = append(result, checkBodyListOfTypesChange(
			opInfo,
			info.SchemaDiff,
			info.MediaType,
			"",   // responseStatus not applicable for requests
			true, // isRequest
		)...)

		// Property-level
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.PropertyDiff.Revision == nil {
				return
			}
			result = append(result, checkPropertyListOfTypesChange(
				opInfo,
				p,
				"",   // responseStatus not applicable for requests
				true, // isRequest
			)...)
		})
	})

	return result
}
