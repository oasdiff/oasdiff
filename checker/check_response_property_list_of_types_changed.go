package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyListOfTypesWidenedId      = "response-body-list-of-types-widened"
	ResponseBodyListOfTypesNarrowedId     = "response-body-list-of-types-narrowed"
	ResponsePropertyListOfTypesWidenedId  = "response-property-list-of-types-widened"
	ResponsePropertyListOfTypesNarrowedId = "response-property-list-of-types-narrowed"
)

func ResponsePropertyListOfTypesChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		opInfo := diffwalk.NewOpInfoFromDiff(config, info.MethodDiff, operationsSources, info.Method, info.OperationPath)

		// Body-level
		result = append(result, checkBodyListOfTypesChange(
			opInfo,
			info.SchemaDiff,
			info.MediaType,
			info.ResponseStatus,
			false, // isRequest
		)...)

		// Property-level
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.PropertyDiff == nil || p.PropertyDiff.Revision == nil {
				return
			}
			result = append(result, checkPropertyListOfTypesChange(
				opInfo,
				p,
				info.ResponseStatus,
				false, // isRequest
			)...)
		})
	})

	return result
}
