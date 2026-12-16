package checker

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/internal/stability"
	"github.com/oasdiff/oasdiff/diff"
)

const APIInvalidStabilityLevelId = "api-invalid-stability-level"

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

// checkInvalidPropertyStabilityLevels reports each x-stability-level that
// does not parse on a property of a request or response body whose
// extensions changed.
func checkInvalidPropertyStabilityLevels(config *Config, diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap) Changes {
	var result Changes
	if config == nil {
		return result
	}

	invalidLevels := func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.PropertyDiff.ExtensionsDiff == nil {
				return
			}
			operation := p.OpInfo.RevisionOperation()
			// the level in the base is reported, or else the one in the revision
			if _, err := stability.Level(p.PropertyDiff.Base.Extensions); err != nil {
				source := location.StabilityFieldSource(operationsSources, operation, p.PropertyDiff.Base.Origin)
				result = append(result, getAPIInvalidStabilityLevel(p.OpInfo, operation, err).WithSources(source, nil))
				return
			}
			if _, err := stability.Level(p.PropertyDiff.Revision.Extensions); err != nil {
				source := location.StabilityFieldSource(operationsSources, operation, p.PropertyDiff.Revision.Origin)
				result = append(result, getAPIInvalidStabilityLevel(p.OpInfo, operation, err).WithSources(nil, source))
			}
		})
	}
	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, invalidLevels)
	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, invalidLevels)
	return result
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
