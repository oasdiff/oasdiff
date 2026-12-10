package checker

import (
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	APIStabilityDecreasedId = "api-stability-decreased"
	APIStabilityIncreasedId = "api-stability-increased"
)

// applyStabilityLevelPolicy is a thin pipeline that validates, detects changes, and filters.
func applyStabilityLevelPolicy(config *Config, diffReport *diff.Diff, result Changes, operationsSources diff.OperationsSourcesMap) Changes {
	filterContextsBelowStabilityThreshold(config, diffReport)
	if diffReport.PathsDiff == nil {
		return result
	}
	result = append(result, checkInvalidStabilityLevels(config, diffReport, operationsSources)...)
	result = append(result, checkStabilityLevelChanged(config, diffReport, operationsSources)...)
	diffReport.PathsDiff = withoutBelowStabilityThreshold(config, diffReport.PathsDiff)
	// Detect property-level stability changes after filtering, so a property
	// change on an operation below the threshold (already removed from the diff)
	// is not reported. Unlike an endpoint stability change, a property change
	// never moves its operation out of scope, so an in-scope operation survives
	// the filter and its property changes are still seen here.
	result = append(result, RequestPropertyStabilityUpdatedCheck(diffReport, operationsSources, config)...)
	result = append(result, ResponsePropertyStabilityUpdatedCheck(diffReport, operationsSources, config)...)
	return result
}

// checkInvalidStabilityLevels emits change records for unparseable x-stability-level values.
func checkInvalidStabilityLevels(config *Config, diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap) Changes {
	var result Changes

	for path, pathDiff := range diffReport.PathsDiff.Modified {
		if pathDiff.OperationsDiff == nil {
			continue
		}
		for operation, methodDiff := range pathDiff.OperationsDiff.Modified {
			if _, err := getStabilityLevel(pathDiff.Base.GetOperation(operation).Extensions); err != nil {
				baseSource := location.StabilityFieldSource(operationsSources, methodDiff.Base, methodDiff.Base.Origin)
				result = append(result, getAPIInvalidStabilityLevel(config, methodDiff.Base, operationsSources, operation, path, err).WithSources(baseSource, nil))
			}
			if _, err := getStabilityLevel(pathDiff.Revision.GetOperation(operation).Extensions); err != nil {
				revisionSource := location.StabilityFieldSource(operationsSources, methodDiff.Revision, methodDiff.Revision.Origin)
				result = append(result, getAPIInvalidStabilityLevel(config, methodDiff.Revision, operationsSources, operation, path, err).WithSources(nil, revisionSource))
			}
		}
		for _, operation := range pathDiff.OperationsDiff.Deleted {
			operationItem := pathDiff.Base.GetOperation(operation)
			if _, err := getStabilityLevel(operationItem.Extensions); err != nil {
				baseSource := location.StabilityFieldSource(operationsSources, operationItem, operationItem.Origin)
				result = append(result, getAPIInvalidStabilityLevel(config, operationItem, operationsSources, operation, path, err).WithSources(baseSource, nil))
			}
		}
	}

	// Also check deleted paths for invalid stability
	for _, path := range diffReport.PathsDiff.Deleted {
		pathVal := diffReport.PathsDiff.Base.Value(path)
		for operation, operationItem := range pathVal.Operations() {
			if _, err := getStabilityLevel(pathVal.GetOperation(operation).Extensions); err != nil {
				baseSource := location.StabilityFieldSource(operationsSources, operationItem, operationItem.Origin)
				result = append(result, getAPIInvalidStabilityLevel(config, operationItem, operationsSources, operation, path, err).WithSources(baseSource, nil))
			}
		}
	}

	return result
}

// checkStabilityLevelChanged emits APIStabilityDecreasedId / APIStabilityIncreasedId changes.
func checkStabilityLevelChanged(config *Config, diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap) Changes {
	var result Changes

	for path, pathDiff := range diffReport.PathsDiff.Modified {
		if pathDiff.OperationsDiff == nil {
			continue
		}
		for operation, methodDiff := range pathDiff.OperationsDiff.Modified {
			baseStability, err := getStabilityLevel(pathDiff.Base.GetOperation(operation).Extensions)
			if err != nil {
				continue // already reported by checkInvalidStabilityLevels
			}
			revisionStability, err := getStabilityLevel(pathDiff.Revision.GetOperation(operation).Extensions)
			if err != nil {
				continue // already reported by checkInvalidStabilityLevels
			}

			baseLabel := normalizedStability(baseStability)
			revisionLabel := normalizedStability(revisionStability)
			baseLevel := ParseStabilityLevel(baseLabel)
			revisionLevel := ParseStabilityLevel(revisionLabel)

			if baseLevel == revisionLevel {
				continue
			}

			// Gate on the base stability (the level the element is leaving), not the
			// lower of the two. This reports changes to elements that were within the
			// configured threshold before the change: a stable->draft destabilization
			// is reported (base stable meets the threshold), while a draft->stable
			// change of a previously out-of-scope element is not. Using the lower
			// level instead would drop stable->draft by default, which regresses the
			// existing api-stability-decreased ERR.
			if config != nil && !config.StabilityLevel.IsIncluded(baseLabel) {
				continue
			}

			changeId := APIStabilityIncreasedId
			if revisionLevel < baseLevel {
				changeId = APIStabilityDecreasedId
			}

			baseSource := location.StabilityFieldSource(operationsSources, pathDiff.Base.GetOperation(operation), pathDiff.Base.GetOperation(operation).Origin)
			revisionSource := location.StabilityFieldSource(operationsSources, methodDiff.Revision, methodDiff.Revision.Origin)

			opInfo := diffwalk.NewOpInfoFromDiff(config, methodDiff, operationsSources, operation, path)
			result = append(result, opInfo.NewApiChange(
				changeId,
				[]any{baseLabel, revisionLabel},
				"",
			).WithSources(baseSource, revisionSource))
		}
	}

	return result
}

// withoutBelowStabilityThreshold returns a copy of pathsDiff that leaves out
// the paths and operations below the configured stability threshold.
func withoutBelowStabilityThreshold(config *Config, pathsDiff *diff.PathsDiff) *diff.PathsDiff {
	if config == nil {
		return pathsDiff
	}

	// A deleted item whose stability level does not parse is left out: it is
	// reported by checkInvalidStabilityLevels.
	included := func(operation *openapi3.Operation) bool {
		stability, err := getStabilityLevel(operation.Extensions)
		return err == nil && config.StabilityLevel.IsIncluded(stability)
	}

	result := *pathsDiff

	// a deleted path stays when any of its operations is included
	result.Deleted = slices.DeleteFunc(slices.Clone(pathsDiff.Deleted), func(path string) bool {
		for _, operation := range pathsDiff.Base.Value(path).Operations() {
			if included(operation) {
				return false
			}
		}
		return true
	})

	if pathsDiff.Modified == nil {
		return &result
	}
	result.Modified = make(diff.ModifiedPaths, len(pathsDiff.Modified))
	for path, pathDiff := range pathsDiff.Modified {
		if pathDiff.OperationsDiff == nil {
			result.Modified[path] = pathDiff
			continue
		}
		operationsDiff := *pathDiff.OperationsDiff
		operationsDiff.Deleted = slices.DeleteFunc(slices.Clone(operationsDiff.Deleted), func(method string) bool {
			return !included(pathDiff.Base.GetOperation(method))
		})
		if operationsDiff.Modified != nil {
			operationsDiff.Modified = maps.Clone(operationsDiff.Modified)
			maps.DeleteFunc(operationsDiff.Modified, func(method string, _ *diff.MethodDiff) bool {
				return belowStabilityThreshold(config, pathDiff.Revision.GetOperation(method))
			})
		}
		filtered := *pathDiff
		filtered.OperationsDiff = &operationsDiff
		result.Modified[path] = &filtered
	}
	return &result
}

// filterContextsBelowStabilityThreshold replaces the contexts with copies that
// leave out the operations below the threshold.
func filterContextsBelowStabilityThreshold(config *Config, diffReport *diff.Diff) {
	if config == nil {
		return
	}
	below := func(pair diff.OperationPair) bool {
		return belowStabilityThreshold(config, pair.Revision)
	}
	diffReport.SecurityContext = diffReport.SecurityContext.Without(below)
	diffReport.ParametersContext = diffReport.ParametersContext.Without(below)
}

// An operation whose stability level does not parse counts as in scope.
func belowStabilityThreshold(config *Config, operation *openapi3.Operation) bool {
	stability, err := getStabilityLevel(operation.Extensions)
	if err != nil {
		return false
	}
	return !config.StabilityLevel.IsIncluded(stability)
}

// normalizedStability returns StabilityStable for an empty label, otherwise the label itself.

func getAPIInvalidStabilityLevel(config *Config, operation *openapi3.Operation, operationsSources diff.OperationsSourcesMap, method string, path string, err error) ApiChange {
	return NewApiChange(
		APIInvalidStabilityLevelId,
		config,
		[]any{stabilityValue(err), StabilityDraft, StabilityAlpha, StabilityBeta, StabilityStable},
		"",
		operationsSources,
		operation,
		method,
		path,
	)
}
