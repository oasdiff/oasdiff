package stability

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestPropertyStabilityDecreasedId  = "request-property-stability-decreased"
	RequestPropertyStabilityIncreasedId  = "request-property-stability-increased"
	ResponsePropertyStabilityDecreasedId = "response-property-stability-decreased"
	ResponsePropertyStabilityIncreasedId = "response-property-stability-increased"
)

// requestPropertyLevelChanges reports each request property whose stability
// level increased or decreased, where the level in the base is in scope.
func requestPropertyLevelChanges(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *model.Config) model.Changes {
	result := make(model.Changes, 0)
	if config == nil {
		return result
	}
	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			propertyLevelChange(p,
				RequestPropertyStabilityDecreasedId, RequestPropertyStabilityIncreasedId, &result)
		})
	})
	return result
}

// responsePropertyLevelChanges does for the response properties what
// requestPropertyLevelChanges does for the request properties.
func responsePropertyLevelChanges(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *model.Config) model.Changes {
	result := make(model.Changes, 0)
	if config == nil {
		return result
	}
	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			propertyLevelChange(p,
				ResponsePropertyStabilityDecreasedId, ResponsePropertyStabilityIncreasedId, &result)
		})
	})
	return result
}

func propertyLevelChange(p diffwalk.MediaTypePropertyInfo, decreasedId string, increasedId string, result *model.Changes) {
	if p.PropertyDiff.ExtensionsDiff == nil {
		return
	}

	op := p.OpInfo.RevisionOperation()

	baseStability, err := Level(p.PropertyDiff.Base.Extensions)
	if err != nil {
		return // reported by invalidPropertyLevels
	}
	revisionStability, err := Level(p.PropertyDiff.Revision.Extensions)
	if err != nil {
		return // reported by invalidPropertyLevels
	}

	baseLabel := Normalized(baseStability)
	revisionLabel := Normalized(revisionStability)
	baseLevel := model.ParseStabilityLevel(baseLabel)
	revisionLevel := model.ParseStabilityLevel(revisionLabel)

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
