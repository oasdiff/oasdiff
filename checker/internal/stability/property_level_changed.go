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

// propertyLevelChanges reports each request and response property whose
// stability level increased or decreased.
func propertyLevelChanges(config *model.Config, diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap) model.Changes {
	var result model.Changes

	report := func(increasedId, decreasedId string) func(diffwalk.MediaTypeInfo) {
		return func(info diffwalk.MediaTypeInfo) {
			info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
				if p.PropertyDiff.ExtensionsDiff == nil {
					return
				}
				base, revision := p.PropertyDiff.Base, p.PropertyDiff.Revision
				change, ok := newLevelChange(config, base.Extensions, revision.Extensions)
				if !ok {
					return
				}

				id := increasedId
				if change.decreased {
					id = decreasedId
				}

				operation := p.OpInfo.RevisionOperation()
				baseSource := location.StabilityFieldSource(operationsSources, operation, base.Origin)
				revisionSource := location.StabilityFieldSource(operationsSources, operation, revision.Origin)

				result = append(result, p.NewChange(id, []any{p.FullName(), change.base, change.revision}, "").WithSources(baseSource, revisionSource))
			})
		}
	}

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config,
		report(RequestPropertyStabilityIncreasedId, RequestPropertyStabilityDecreasedId))
	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config,
		report(ResponsePropertyStabilityIncreasedId, ResponsePropertyStabilityDecreasedId))
	return result
}
