package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/stability"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	APIInvalidStabilityLevelId = "api-invalid-stability-level"
	APIStabilityDecreasedId    = "api-stability-decreased"
	APIStabilityIncreasedId    = "api-stability-increased"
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
	result = append(result, RequestPropertyStabilityUpdatedCheck(diffReport, operationsSources, config)...)
	result = append(result, ResponsePropertyStabilityUpdatedCheck(diffReport, operationsSources, config)...)
	return result
}

// checkInvalidStabilityLevels reports each x-stability-level that does not
// parse: on either side of a modified operation, and on a removed or an
// added one.
func checkInvalidStabilityLevels(config *Config, diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap) Changes {
	var result Changes

	// reports the level of one side of an operation, at its place in that side
	invalidLevel := func(operation *openapi3.Operation, opInfo diffwalk.OpInfo, base bool) {
		_, err := stability.Level(operation.Extensions)
		if err == nil {
			return
		}
		source := location.StabilityFieldSource(operationsSources, operation, operation.Origin)
		change := getAPIInvalidStabilityLevel(opInfo, operation, err)
		if base {
			result = append(result, change.WithSources(source, nil))
		} else {
			result = append(result, change.WithSources(nil, source))
		}
	}

	diffwalk.WalkModifiedOperations(diffReport, operationsSources, config, func(opInfo diffwalk.OpInfo, methodDiff *diff.MethodDiff) {
		invalidLevel(methodDiff.Base, opInfo, true)
		invalidLevel(methodDiff.Revision, opInfo, false)
	})

	diffwalk.WalkRemovedOperations(diffReport, operationsSources, config, func(opInfo diffwalk.OpInfo, _ bool) {
		invalidLevel(opInfo.BaseOperation(), opInfo, true)
	})

	diffwalk.WalkAddedOperations(diffReport, operationsSources, config, func(opInfo diffwalk.OpInfo, _ bool) {
		invalidLevel(opInfo.RevisionOperation(), opInfo, false)
	})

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

// pathsWithoutBelowStabilityThreshold returns a copy of pathsDiff that leaves
// out the paths and operations below the configured stability threshold.
func pathsWithoutBelowStabilityThreshold(config *Config, pathsDiff *diff.PathsDiff) *diff.PathsDiff {
	if pathsDiff == nil {
		return pathsDiff
	}
	result := *pathsDiff
	result.Deleted = deletedWithoutBelowStabilityThreshold(config, pathsDiff.Deleted, pathsDiff.Base.Value)
	result.Modified = modifiedWithoutBelowStabilityThreshold(config, pathsDiff.Modified)
	return &result
}

// webhooksWithoutBelowStabilityThreshold does for the webhooks what
// pathsWithoutBelowStabilityThreshold does for the paths.
func webhooksWithoutBelowStabilityThreshold(config *Config, webhooksDiff *diff.WebhooksDiff) *diff.WebhooksDiff {
	if webhooksDiff == nil {
		return webhooksDiff
	}
	result := *webhooksDiff
	result.Deleted = deletedWithoutBelowStabilityThreshold(config, webhooksDiff.Deleted, func(name string) *openapi3.PathItem {
		return webhooksDiff.Base[name]
	})
	result.Modified = modifiedWithoutBelowStabilityThreshold(config, webhooksDiff.Modified)
	return &result
}

// includedInStabilityThreshold reports whether a removed operation is in
// scope. One whose stability level does not parse is not: it is reported by
// checkInvalidStabilityLevels.
func includedInStabilityThreshold(config *Config, operation *openapi3.Operation) bool {
	stability, err := stability.Level(operation.Extensions)
	return err == nil && config.StabilityLevel.IsIncluded(stability)
}

// deletedWithoutBelowStabilityThreshold returns the deleted paths or webhooks
// that stay: those with an operation that is included.
func deletedWithoutBelowStabilityThreshold(config *Config, deleted []string, pathItem func(name string) *openapi3.PathItem) []string {
	return slices.DeleteFunc(slices.Clone(deleted), func(name string) bool {
		for _, operation := range pathItem(name).Operations() {
			if includedInStabilityThreshold(config, operation) {
				return false
			}
		}
		return true
	})
}

// modifiedWithoutBelowStabilityThreshold returns a copy of the modified paths
// or webhooks that leaves out their operations below the threshold.
func modifiedWithoutBelowStabilityThreshold[M ~map[string]*diff.PathDiff](config *Config, modified M) M {
	if modified == nil {
		return nil
	}
	result := make(M, len(modified))
	for name, pathDiff := range modified {
		if pathDiff.OperationsDiff == nil {
			result[name] = pathDiff
			continue
		}
		operationsDiff := *pathDiff.OperationsDiff
		operationsDiff.Deleted = slices.DeleteFunc(slices.Clone(operationsDiff.Deleted), func(method string) bool {
			return !includedInStabilityThreshold(config, pathDiff.Base.GetOperation(method))
		})
		if operationsDiff.Modified != nil {
			operationsDiff.Modified = maps.Clone(operationsDiff.Modified)
			maps.DeleteFunc(operationsDiff.Modified, func(method string, _ *diff.MethodDiff) bool {
				return belowStabilityThreshold(config, pathDiff.Revision.GetOperation(method))
			})
		}
		filtered := *pathDiff
		filtered.OperationsDiff = &operationsDiff
		result[name] = &filtered
	}
	return result
}

// leaveOutBelowStabilityThreshold replaces the parts of diffReport that hold
// operations with copies that leave out the ones below the threshold.
func leaveOutBelowStabilityThreshold(config *Config, diffReport *diff.Diff) {
	if config == nil {
		return
	}
	diffReport.PathsDiff = pathsWithoutBelowStabilityThreshold(config, diffReport.PathsDiff)
	diffReport.WebhooksDiff = webhooksWithoutBelowStabilityThreshold(config, diffReport.WebhooksDiff)

	below := func(pair diff.OperationPair) bool {
		return belowStabilityThreshold(config, pair.Revision)
	}
	diffReport.SecurityContext = diffReport.SecurityContext.Without(below)
	diffReport.ParametersContext = diffReport.ParametersContext.Without(below)
}

// An operation whose stability level does not parse counts as in scope.
func belowStabilityThreshold(config *Config, operation *openapi3.Operation) bool {
	stability, err := stability.Level(operation.Extensions)
	if err != nil {
		return false
	}
	return !config.StabilityLevel.IsIncluded(stability)
}

// getAPIInvalidStabilityLevel returns the change for a stability level that
// does not parse, in the operation of opInfo. operation is the side of it
// that the change takes its operationId and attributes from.
func getAPIInvalidStabilityLevel(opInfo diffwalk.OpInfo, operation *openapi3.Operation, err error) ApiChange {
	return model.NewApiChange(
		APIInvalidStabilityLevelId,
		opInfo.Config,
		[]any{stability.Value(err), StabilityDraft, StabilityAlpha, StabilityBeta, StabilityStable},
		"",
		opInfo.OperationsSources,
		operation,
		opInfo.Method,
		opInfo.Path,
		opInfo.Webhook,
	)
}
