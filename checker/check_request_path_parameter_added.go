package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	NewRequestPathParameterId = "new-request-path-parameter"
)

func NewRequestPathParameterCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkOperationsParameters(diffReport, operationsSources, config, func(o diffwalk.OperationParams) {
		for _, paramName := range o.ParametersDiff.Added["path"] {
			param := o.RevisionParameters.GetByInAndName("path", paramName)
			revisionSource := location.ParameterSource(operationsSources, o.Revision, param)
			result = append(result, o.OpInfo.NewApiChange(
				NewRequestPathParameterId,
				[]any{paramName},
				"",
			).WithSources(nil, revisionSource))
		}
	})
	return result
}
