package stability

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
	stabilitylevel "github.com/oasdiff/oasdiff/internal/stability"
)

const (
	APIStabilityDecreasedId = "api-stability-decreased"
	APIStabilityIncreasedId = "api-stability-increased"
)

// operationLevelChanges reports each modified operation whose stability
// level increased or decreased.
func operationLevelChanges(config *model.Config, diffReport *diff.Diff) model.Changes {
	var result model.Changes

	diffwalk.WalkModifiedOperations(diffReport, config, func(opInfo diffwalk.OpInfo, methodDiff *diff.MethodDiff) {
		change, ok := newLevelChange(config, methodDiff.Base.Extensions, methodDiff.Revision.Extensions)
		if !ok {
			return
		}

		id := APIStabilityIncreasedId
		if change.decreased {
			id = APIStabilityDecreasedId
		}

		baseSource := location.StabilityFieldSource(methodDiff.Base, methodDiff.Base.Origin)
		revisionSource := location.StabilityFieldSource(methodDiff.Revision, methodDiff.Revision.Origin)

		result = append(result, opInfo.NewChange(id, []any{change.base, change.revision}, "").WithSources(baseSource, revisionSource))
	})

	return result
}

// levelChange is a stability level that increased or decreased, on an
// operation or on a property.
type levelChange struct {
	base, revision string // the level on each side, stable where none is stated
	decreased      bool
}

// newLevelChange compares the stability levels in the extensions of the two
// sides of an operation or a property. It returns false where the level did
// not change, where a side has a level that does not parse, and where the
// level in the base is below the threshold.
//
// The level in the base decides, so a level that drops below the threshold
// is reported, and one that rises from below it is not.
func newLevelChange(config *model.Config, baseExtensions, revisionExtensions map[string]any) (levelChange, bool) {
	base, err := stabilitylevel.Level(baseExtensions)
	if err != nil {
		return levelChange{}, false
	}
	revision, err := stabilitylevel.Level(revisionExtensions)
	if err != nil {
		return levelChange{}, false
	}
	base, revision = stabilitylevel.Normalized(base), stabilitylevel.Normalized(revision)

	baseLevel, revisionLevel := model.ParseStabilityLevel(base), model.ParseStabilityLevel(revision)
	if baseLevel == revisionLevel || !config.StabilityLevel.IsIncluded(base) {
		return levelChange{}, false
	}
	return levelChange{base: base, revision: revision, decreased: revisionLevel < baseLevel}, true
}
