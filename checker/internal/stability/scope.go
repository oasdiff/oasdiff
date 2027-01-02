package stability

import (
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
	stabilitylevel "github.com/oasdiff/oasdiff/internal/stability"
)

// InScope reports whether an operation is at or above the configured
// stability threshold. An operation whose level does not parse is in scope:
// a mistake in the level does not hide the changes to the operation.
func InScope(config *model.Config, operation *openapi3.Operation) bool {
	level, err := stabilitylevel.Level(operation.Extensions)
	return err != nil || config.StabilityLevel.IsIncluded(level)
}

// leaveOutBelowThreshold replaces the parts of diffReport that hold
// operations with copies that leave out the ones below the threshold.
func leaveOutBelowThreshold(config *model.Config, diffReport *diff.Diff) {
	diffReport.PathsDiff = pathsWithoutBelowThreshold(config, diffReport.PathsDiff)
	diffReport.WebhooksDiff = webhooksWithoutBelowThreshold(config, diffReport.WebhooksDiff)

	below := func(pair diff.OperationPair) bool {
		return !InScope(config, pair.Revision)
	}
	diffReport.SecurityContext = diffReport.SecurityContext.Without(below)
	diffReport.ParametersContext = diffReport.ParametersContext.Without(below)
}

// pathsWithoutBelowThreshold returns a copy of pathsDiff that leaves
// out the paths and operations below the configured stability threshold.
func pathsWithoutBelowThreshold(config *model.Config, pathsDiff *diff.PathsDiff) *diff.PathsDiff {
	if pathsDiff == nil {
		return pathsDiff
	}
	result := *pathsDiff
	result.Deleted = deletedWithoutBelowThreshold(config, pathsDiff.Deleted, pathsDiff.Base.Value)
	result.Modified = modifiedWithoutBelowThreshold(config, pathsDiff.Modified)
	return &result
}

// webhooksWithoutBelowThreshold does for the webhooks what
// pathsWithoutBelowThreshold does for the paths.
func webhooksWithoutBelowThreshold(config *model.Config, webhooksDiff *diff.WebhooksDiff) *diff.WebhooksDiff {
	if webhooksDiff == nil {
		return webhooksDiff
	}
	result := *webhooksDiff
	result.Deleted = deletedWithoutBelowThreshold(config, webhooksDiff.Deleted, func(name string) *openapi3.PathItem {
		return webhooksDiff.Base[name]
	})
	result.Modified = modifiedWithoutBelowThreshold(config, webhooksDiff.Modified)
	return &result
}

// deletedWithoutBelowThreshold returns the deleted paths or webhooks
// that stay: those with an operation in scope.
func deletedWithoutBelowThreshold(config *model.Config, deleted []string, pathItem func(name string) *openapi3.PathItem) []string {
	return slices.DeleteFunc(slices.Clone(deleted), func(name string) bool {
		for _, operation := range pathItem(name).Operations() {
			if InScope(config, operation) {
				return false
			}
		}
		return true
	})
}

// modifiedWithoutBelowThreshold returns a copy of the modified paths
// or webhooks that leaves out their operations below the threshold.
func modifiedWithoutBelowThreshold[M ~map[string]*diff.PathDiff](config *model.Config, modified M) M {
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
			return !InScope(config, pathDiff.Base.GetOperation(method))
		})
		if operationsDiff.Modified != nil {
			operationsDiff.Modified = maps.Clone(operationsDiff.Modified)
			maps.DeleteFunc(operationsDiff.Modified, func(method string, _ *diff.MethodDiff) bool {
				return !InScope(config, pathDiff.Revision.GetOperation(method))
			})
		}
		filtered := *pathDiff
		filtered.OperationsDiff = &operationsDiff
		result[name] = &filtered
	}
	return result
}
