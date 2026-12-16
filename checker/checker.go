package checker

//go:generate go-localize -input localizations_src -output localizations
import (
	"slices"

	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/internal/stability"
	"github.com/oasdiff/oasdiff/diff"
)

// CheckBackwardCompatibility runs the checks and returns the changes with
// level WARN or ERR; see CheckBackwardCompatibilityUntilLevel.
func CheckBackwardCompatibility(config *Config, diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap) Changes {
	return CheckBackwardCompatibilityUntilLevel(config, diffReport, operationsSources, WARN)
}

// CheckBackwardCompatibilityUntilLevel runs the checks and returns the changes
// with level equal or higher than the given level. Changes claimed by a
// recognized schema transition are dropped, so each transition is reported
// only by its own finding (see checker/internal/transition).
// It does not modify the caller's diffReport: the pipeline works on a shallow
// copy and replaces the parts it filters or extends with copies.
func CheckBackwardCompatibilityUntilLevel(config *Config, diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, level Level) Changes {
	result := make(Changes, 0)

	if diffReport == nil {
		return result
	}

	report := *diffReport
	diffReport = &report

	result = append(result, stability.ApplyPolicy(config, diffReport, operationsSources)...)

	for _, check := range config.Checks {
		if check == nil {
			continue
		}
		errs := check(diffReport, operationsSources, config)
		result = append(result, errs...)
	}

	// Runs before anything that reads a change's level.
	result = model.Finalize(config, result)

	filteredResult := make(Changes, 0)
	for _, change := range result {
		if change.GetLevel() >= level {
			filteredResult = append(filteredResult, change)
		}
	}

	slices.SortFunc(filteredResult, CompareChanges)
	return filteredResult
}
