package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/stability"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	APIStabilityDecreasedId = "api-stability-decreased"
	APIStabilityIncreasedId = "api-stability-increased"
)

// applyStabilityLevelPolicy reports the changes to stability levels and
// leaves out of diffReport the operations below the configured threshold, so
// that the checks that run after it do not see them.
func applyStabilityLevelPolicy(config *Config, diffReport *diff.Diff, result Changes, operationsSources diff.OperationsSourcesMap) Changes {
	// The operation checks run on the whole diff: an invalid level is reported
	// wherever it is, and a level that changed is in scope by its base, so an
	// operation that drops below the threshold is still reported.
	result = append(result, checkInvalidStabilityLevels(config, diffReport, operationsSources)...)
	result = append(result, checkStabilityLevelChanged(config, diffReport, operationsSources)...)

	leaveOutBelowStabilityThreshold(config, diffReport)

	// The property checks run on what remains, so a property of an operation
	// below the threshold is not reported.
	result = append(result, checkInvalidPropertyStabilityLevels(config, diffReport, operationsSources)...)
	result = append(result, RequestPropertyStabilityUpdatedCheck(diffReport, operationsSources, config)...)
	result = append(result, ResponsePropertyStabilityUpdatedCheck(diffReport, operationsSources, config)...)
	return result
}

// checkStabilityLevelChanged emits APIStabilityDecreasedId / APIStabilityIncreasedId changes.
func checkStabilityLevelChanged(config *Config, diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap) Changes {
	var result Changes

	diffwalk.WalkModifiedOperations(diffReport, operationsSources, config, func(opInfo diffwalk.OpInfo, methodDiff *diff.MethodDiff) {
		baseStability, err := stability.Level(methodDiff.Base.Extensions)
		if err != nil {
			return // already reported by checkInvalidStabilityLevels
		}
		revisionStability, err := stability.Level(methodDiff.Revision.Extensions)
		if err != nil {
			return // already reported by checkInvalidStabilityLevels
		}

		baseLabel := stability.Normalized(baseStability)
		revisionLabel := stability.Normalized(revisionStability)
		baseLevel := ParseStabilityLevel(baseLabel)
		revisionLevel := ParseStabilityLevel(revisionLabel)

		if baseLevel == revisionLevel {
			return
		}

		// Gate on the base stability (the level the element is leaving), not the
		// lower of the two. This reports changes to elements that were within the
		// configured threshold before the change: a stable->draft destabilization
		// is reported (base stable meets the threshold), while a draft->stable
		// change of a previously out-of-scope element is not. Using the lower
		// level instead would drop stable->draft by default, which regresses the
		// existing api-stability-decreased ERR.
		if config != nil && !config.StabilityLevel.IsIncluded(baseLabel) {
			return
		}

		changeId := APIStabilityIncreasedId
		if revisionLevel < baseLevel {
			changeId = APIStabilityDecreasedId
		}

		baseSource := location.StabilityFieldSource(operationsSources, methodDiff.Base, methodDiff.Base.Origin)
		revisionSource := location.StabilityFieldSource(operationsSources, methodDiff.Revision, methodDiff.Revision.Origin)

		result = append(result, opInfo.NewApiChange(
			changeId,
			[]any{baseLabel, revisionLabel},
			"",
		).WithSources(baseSource, revisionSource))
	})

	return result
}
