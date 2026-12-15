package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/stability"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestPropertyStabilityDecreasedId  = "request-property-stability-decreased"
	RequestPropertyStabilityIncreasedId  = "request-property-stability-increased"
	ResponsePropertyStabilityDecreasedId = "response-property-stability-decreased"
	ResponsePropertyStabilityIncreasedId = "response-property-stability-increased"
)

// RequestPropertyStabilityUpdatedCheck detects request properties where x-stability-level changed.
// Only emits changes when the property's base stability meets the configured threshold.
func RequestPropertyStabilityUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	if config == nil {
		return result
	}
	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			checkPropertyStabilityChange(p,
				RequestPropertyStabilityDecreasedId, RequestPropertyStabilityIncreasedId, &result)
		})
	})
	return result
}

// ResponsePropertyStabilityUpdatedCheck detects response properties where x-stability-level changed.
// Only emits changes when the property's base stability meets the configured threshold.
func ResponsePropertyStabilityUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	if config == nil {
		return result
	}
	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			checkPropertyStabilityChange(p,
				ResponsePropertyStabilityDecreasedId, ResponsePropertyStabilityIncreasedId, &result)
		})
	})
	return result
}

func checkPropertyStabilityChange(p diffwalk.MediaTypePropertyInfo, decreasedId string, increasedId string, result *Changes) {
	if p.PropertyDiff.ExtensionsDiff == nil {
		return
	}

	op := p.OpInfo.RevisionOperation()

	// An unparseable x-stability-level on a property is reported here: unlike
	// the endpoint case, checkInvalidStabilityLevels does not descend into
	// property schemas, so there is no other backstop for it.
	baseStability, err := stability.Level(p.PropertyDiff.Base.Extensions)
	if err != nil {
		baseSource := location.StabilityFieldSource(p.OpInfo.OperationsSources, op, p.PropertyDiff.Base.Origin)
		*result = append(*result, getAPIInvalidStabilityLevel(p.OpInfo.Config, op, p.OpInfo.OperationsSources, p.OpInfo.Method, p.OpInfo.Path, err).WithSources(baseSource, nil))
		return
	}
	revisionStability, err := stability.Level(p.PropertyDiff.Revision.Extensions)
	if err != nil {
		revisionSource := location.StabilityFieldSource(p.OpInfo.OperationsSources, op, p.PropertyDiff.Revision.Origin)
		*result = append(*result, getAPIInvalidStabilityLevel(p.OpInfo.Config, op, p.OpInfo.OperationsSources, p.OpInfo.Method, p.OpInfo.Path, err).WithSources(nil, revisionSource))
		return
	}

	baseLabel := stability.Normalized(baseStability)
	revisionLabel := stability.Normalized(revisionStability)
	baseLevel := ParseStabilityLevel(baseLabel)
	revisionLevel := ParseStabilityLevel(revisionLabel)

	if baseLevel == revisionLevel {
		return
	}

	// Gate on the base stability (the level the property is leaving), consistent
	// with the endpoint-level check, so a destabilization from a tracked level is
	// reported rather than dropped.
	if !p.OpInfo.Config.StabilityLevel.IsIncluded(baseLabel) {
		return
	}

	changeId := increasedId
	if revisionLevel < baseLevel {
		changeId = decreasedId
	}

	baseSource := location.StabilityFieldSource(p.OpInfo.OperationsSources, op, p.PropertyDiff.Base.Origin)
	revisionSource := location.StabilityFieldSource(p.OpInfo.OperationsSources, op, p.PropertyDiff.Revision.Origin)

	*result = append(*result, p.NewChange(
		changeId,
		[]any{p.FullName(), baseLabel, revisionLabel},
		"",
	).WithSources(baseSource, revisionSource))
}
