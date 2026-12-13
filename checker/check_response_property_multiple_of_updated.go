package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyMultipleOfUnsetId                  = "response-body-multiple-of-unset"
	ResponsePropertyMultipleOfUnsetId              = "response-property-multiple-of-unset"
	ResponseBodyMultipleOfChangedId                = "response-body-multiple-of-changed"
	ResponsePropertyMultipleOfChangedId            = "response-property-multiple-of-changed"
	ResponseBodyMultipleOfSpecializedId            = "response-body-multiple-of-specialized"
	ResponseBodyMultipleOfSpecializedCommentId     = "response-body-multiple-of-specialized-comment"
	ResponsePropertyMultipleOfSpecializedId        = "response-property-multiple-of-specialized"
	ResponsePropertyMultipleOfSpecializedCommentId = "response-property-multiple-of-specialized-comment"
)

func ResponsePropertyMultipleOfUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if multipleOfDiff := info.SchemaDiff.MultipleOfDiff; multipleOfDiff != nil && multipleOfDiff.From != nil {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "multipleOf")
			switch {
			case multipleOfDiff.To == nil:
				result = append(result, info.NewChange(
					ResponseBodyMultipleOfUnsetId,
					[]any{multipleOfDiff.From},
					"",
				).WithSources(baseSource, revisionSource))
			case bound.IntegerMultiple(multipleOfDiff.To.(float64), multipleOfDiff.From.(float64)):
				result = append(result, info.NewChange(
					ResponseBodyMultipleOfSpecializedId,
					[]any{multipleOfDiff.From, multipleOfDiff.To},
					ResponseBodyMultipleOfSpecializedCommentId,
				).WithSources(baseSource, revisionSource))
			default:
				result = append(result, info.NewChange(
					ResponseBodyMultipleOfChangedId,
					[]any{multipleOfDiff.From, multipleOfDiff.To},
					"",
				).WithSources(baseSource, revisionSource))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			multipleOfDiff := p.PropertyDiff.MultipleOfDiff
			if multipleOfDiff == nil || multipleOfDiff.From == nil {
				return
			}

			propName := p.FullName()
			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "multipleOf")
			switch {
			case multipleOfDiff.To == nil:
				result = append(result, p.NewChange(
					ResponsePropertyMultipleOfUnsetId,
					[]any{propName, multipleOfDiff.From, info.ResponseStatus},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			case bound.IntegerMultiple(multipleOfDiff.To.(float64), multipleOfDiff.From.(float64)):
				result = append(result, p.NewChange(
					ResponsePropertyMultipleOfSpecializedId,
					[]any{propName, multipleOfDiff.From, multipleOfDiff.To, info.ResponseStatus},
					ResponsePropertyMultipleOfSpecializedCommentId,
				).WithSources(propBaseSource, propRevisionSource))
			default:
				result = append(result, p.NewChange(
					ResponsePropertyMultipleOfChangedId,
					[]any{propName, multipleOfDiff.From, multipleOfDiff.To, info.ResponseStatus},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
