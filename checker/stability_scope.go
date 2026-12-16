package checker

import (
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/stability"
	"github.com/oasdiff/oasdiff/diff"
)

// inStabilityScope reports whether an operation is at or above the configured
// stability threshold. An operation whose level does not parse is in scope:
// a mistake in the level does not hide the changes to the operation.
func inStabilityScope(config *Config, operation *openapi3.Operation) bool {
	level, err := stability.Level(operation.Extensions)
	return err != nil || config.StabilityLevel.IsIncluded(level)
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
		return !inStabilityScope(config, pair.Revision)
	}
	diffReport.SecurityContext = diffReport.SecurityContext.Without(below)
	diffReport.ParametersContext = diffReport.ParametersContext.Without(below)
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

// deletedWithoutBelowStabilityThreshold returns the deleted paths or webhooks
// that stay: those with an operation in scope.
func deletedWithoutBelowStabilityThreshold(config *Config, deleted []string, pathItem func(name string) *openapi3.PathItem) []string {
	return slices.DeleteFunc(slices.Clone(deleted), func(name string) bool {
		for _, operation := range pathItem(name).Operations() {
			if inStabilityScope(config, operation) {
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
			return !inStabilityScope(config, pathDiff.Base.GetOperation(method))
		})
		if operationsDiff.Modified != nil {
			operationsDiff.Modified = maps.Clone(operationsDiff.Modified)
			maps.DeleteFunc(operationsDiff.Modified, func(method string, _ *diff.MethodDiff) bool {
				return !inStabilityScope(config, pathDiff.Revision.GetOperation(method))
			})
		}
		filtered := *pathDiff
		filtered.OperationsDiff = &operationsDiff
		result[name] = &filtered
	}
	return result
}
