package stability

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	APIStabilityDecreasedId = "api-stability-decreased"
	APIStabilityIncreasedId = "api-stability-increased"
)

// operationLevelChanges reports each modified operation whose stability
// level increased or decreased.
func operationLevelChanges(config *model.Config, diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap) model.Changes {
	var result model.Changes

	diffwalk.WalkModifiedOperations(diffReport, operationsSources, config, func(opInfo diffwalk.OpInfo, methodDiff *diff.MethodDiff) {
		baseStability, err := Level(methodDiff.Base.Extensions)
		if err != nil {
			return // reported by invalidOperationLevels
		}
		revisionStability, err := Level(methodDiff.Revision.Extensions)
		if err != nil {
			return // reported by invalidOperationLevels
		}

		baseLabel := Normalized(baseStability)
		revisionLabel := Normalized(revisionStability)
		baseLevel := model.ParseStabilityLevel(baseLabel)
		revisionLevel := model.ParseStabilityLevel(revisionLabel)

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
