package stability

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

const APIInvalidStabilityLevelId = "api-invalid-stability-level"

// An x-stability-level that does not parse is reported where it is in the
// revision. One that is only in the base is not: the revision removed or
// corrected it, so nothing is left to fix.

// invalidOperationLevels reports each x-stability-level that does not parse
// on an added operation and on the revision of a modified one.
func invalidOperationLevels(config *model.Config, diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap) model.Changes {
	var result model.Changes

	report := func(opInfo diffwalk.OpInfo) {
		operation := opInfo.RevisionOperation()
		if change, ok := invalidLevelChange(opInfo, operation.Extensions, operation.Origin); ok {
			result = append(result, change)
		}
	}

	diffwalk.WalkModifiedOperations(diffReport, operationsSources, config, func(opInfo diffwalk.OpInfo, _ *diff.MethodDiff) {
		report(opInfo)
	})
	diffwalk.WalkAddedOperations(diffReport, operationsSources, config, func(opInfo diffwalk.OpInfo, _ bool) {
		report(opInfo)
	})
	return result
}

// invalidPropertyLevels reports each x-stability-level that does not parse
// on the revision of a request or response property whose extensions changed.
func invalidPropertyLevels(config *model.Config, diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap) model.Changes {
	var result model.Changes
	if config == nil {
		return result
	}

	report := func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.PropertyDiff.ExtensionsDiff == nil {
				return
			}
			property := p.PropertyDiff.Revision
			if change, ok := invalidLevelChange(p.OpInfo, property.Extensions, property.Origin); ok {
				result = append(result, change)
			}
		})
	}
	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, report)
	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, report)
	return result
}

// invalidLevelChange returns the change for the stability level in
// extensions, which are those of the revision operation of opInfo or of a
// property in it, if the level does not parse.
func invalidLevelChange(opInfo diffwalk.OpInfo, extensions map[string]any, origin *openapi3.Origin) (model.ApiChange, bool) {
	_, err := Level(extensions)
	if err == nil {
		return model.ApiChange{}, false
	}
	source := location.StabilityFieldSource(opInfo.OperationsSources, opInfo.RevisionOperation(), origin)
	change := opInfo.NewApiChange(
		APIInvalidStabilityLevelId,
		[]any{Value(err), model.StabilityDraft, model.StabilityAlpha, model.StabilityBeta, model.StabilityStable},
		"",
	)
	return change.WithSources(nil, source), true
}
