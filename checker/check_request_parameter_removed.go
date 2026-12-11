package checker

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/oasdiff/oasdiff/checker/internal/deprecation"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterRemovedId                = "request-parameter-removed" // this is actually the "without deprecation" case but we leave it as is for backward compatibility
	RequestParameterRemovedCommentId         = "request-parameter-removed-comment"
	RequestParameterRemovedWithDeprecationId = "request-parameter-removed-with-deprecation"
	RequestParameterSunsetParseId            = "request-parameter-sunset-parse"
	ParameterRemovedBeforeSunsetId           = "request-parameter-removed-before-sunset"
)

func RequestParameterRemovedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkOperationsParameters(diffReport, operationsSources, config, func(o diffwalk.OperationParams) {
		for paramLocation, paramItems := range o.ParametersDiff.Deleted {
			for _, paramName := range paramItems {
				param := o.BaseParameters.GetByInAndName(paramLocation, paramName)
				if change, ok := checkParameterRemoval(o.OpInfo, param); ok {
					baseSource := location.ParameterSource(operationsSources, o.Base, param)
					result = append(result, change.WithSources(baseSource, nil))
				}
			}
		}
	})
	return result
}

func checkParameterRemoval(opInfo diffwalk.OpInfo, param *openapi3.Parameter) (ApiChange, bool) {
	id, extra, ok := deprecation.Removal(param.Deprecated, param.Extensions, deprecation.RemovalIds{
		Removed:         RequestParameterRemovedId,
		WithDeprecation: RequestParameterRemovedWithDeprecationId,
		BeforeSunset:    ParameterRemovedBeforeSunsetId,
		SunsetParse:     RequestParameterSunsetParseId,
	})
	if !ok {
		return ApiChange{}, false
	}

	comment := ""
	if id == RequestParameterRemovedId {
		comment = RequestParameterRemovedCommentId
	}
	return opInfo.NewApiChange(id, append([]any{param.In, param.Name}, extra...), comment).
		WithAdjustments(adjust.List{adjust.Removal{Required: param.Required}}), true
}
