package stability

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// ApplyPolicy returns the changes to stability levels and leaves out of
// diffReport the operations below the configured threshold, so that the
// checks that run after it do not see them.
func ApplyPolicy(config *model.Config, diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap) model.Changes {
	var result model.Changes

	// The operation checks run on the whole diff: an invalid level is reported
	// wherever it is, and a level that changed is in scope by its base, so an
	// operation that drops below the threshold is still reported.
	result = append(result, invalidOperationLevels(config, diffReport, operationsSources)...)
	result = append(result, operationLevelChanges(config, diffReport, operationsSources)...)

	leaveOutBelowThreshold(config, diffReport)

	// The property checks run on what remains, so a property of an operation
	// below the threshold is not reported.
	result = append(result, invalidPropertyLevels(config, diffReport, operationsSources)...)
	result = append(result, requestPropertyLevelChanges(diffReport, operationsSources, config)...)
	result = append(result, responsePropertyLevelChanges(diffReport, operationsSources, config)...)
	return result
}
