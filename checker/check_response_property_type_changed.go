package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/typeformat"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyTypeChangedId         = "response-body-type-changed"
	ResponseBodyTypeGeneralizedId     = "response-body-type-generalized"
	ResponseBodyTypeSpecializedId     = "response-body-type-specialized"
	ResponseBodyTypeCompatibleId      = "response-body-type-compatible"
	ResponsePropertyTypeChangedId     = "response-property-type-changed"
	ResponsePropertyTypeGeneralizedId = "response-property-type-generalized"
	ResponsePropertyTypeSpecializedId = "response-property-type-specialized"
	ResponsePropertyTypeCompatibleId  = "response-property-type-compatible"
)

// responseTypeChangeId classifies a response type/format change (the
// contravariant mirror of the request side):
//   - specialized (info): the returned type set narrowed (number -> integer).
//   - compatible (info): a type swap that's safe only because the location isn't
//     strongly typed (string -> object in application/xml), not a narrowing;
//     looseComment explains this verdict.
//   - generalized (error): the returned type set widened (integer -> number).
//   - changed (error): a genuinely incompatible change (string -> integer).
//
// stronglyTyped is the location's strong-typing (typeformat.StronglyTyped for a media
// type; false for a text location such as a response header).
func responseTypeChangeId(typeDiff *diff.StringsDiff, formatDiff *diff.ValueDiff, stronglyTyped bool, looseComment string, schemaDiff *diff.SchemaDiff, specializedId, compatibleId, generalizedId, changedId string) (id, comment string) {
	if typeformat.ResponseBreaking(typeDiff, formatDiff, stronglyTyped, schemaDiff) {
		if typeformat.TypeSetWidened(typeDiff, schemaDiff) {
			return generalizedId, ""
		}
		return changedId, ""
	}
	if typeformat.ResponseLooseTypeSwap(typeDiff, schemaDiff) {
		return compatibleId, looseComment
	}
	return specializedId, ""
}

func ResponsePropertyTypeChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		schemaDiff := info.SchemaDiff
		typeDiff := schemaDiff.TypeDiff
		formatDiff := schemaDiff.FormatDiff

		if !typeDiff.Empty() || !formatDiff.Empty() {
			id, comment := responseTypeChangeId(typeDiff, formatDiff, typeformat.StronglyTyped(info.MediaType), typeformat.LooselyTypedCommentId, schemaDiff,
				ResponseBodyTypeSpecializedId, ResponseBodyTypeCompatibleId, ResponseBodyTypeGeneralizedId, ResponseBodyTypeChangedId)
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, schemaDiff, "type")
			result = append(result, info.NewChange(
				id,
				[]any{typeformat.Dimension(schemaDiff), typeformat.Base(schemaDiff), typeformat.Revision(schemaDiff), info.ResponseStatus},
				comment,
			).WithSources(baseSource, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.PropertyDiff == nil || p.PropertyDiff.Revision == nil {
				return
			}

			propSchemaDiff := p.PropertyDiff
			propTypeDiff := propSchemaDiff.TypeDiff
			propFormatDiff := propSchemaDiff.FormatDiff

			if !propTypeDiff.Empty() || !propFormatDiff.Empty() {
				id, comment := responseTypeChangeId(propTypeDiff, propFormatDiff, typeformat.StronglyTyped(info.MediaType), typeformat.LooselyTypedCommentId, propSchemaDiff,
					ResponsePropertyTypeSpecializedId, ResponsePropertyTypeCompatibleId, ResponsePropertyTypeGeneralizedId, ResponsePropertyTypeChangedId)
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "type")
				result = append(result, p.NewChange(
					id,
					[]any{p.FullName(), typeformat.Dimension(propSchemaDiff), typeformat.Base(propSchemaDiff), typeformat.Revision(propSchemaDiff), info.ResponseStatus},
					comment,
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
