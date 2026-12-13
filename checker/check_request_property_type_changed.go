package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/typeformat"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyTypeGeneralizedId     = "request-body-type-generalized"
	RequestBodyTypeChangedId         = "request-body-type-changed"
	RequestBodyTypeCompatibleId      = "request-body-type-compatible"
	RequestPropertyTypeGeneralizedId = "request-property-type-generalized"
	RequestPropertyTypeChangedId     = "request-property-type-changed"
	RequestPropertyTypeCompatibleId  = "request-property-type-compatible"
)

// requestTypeChangeId classifies a request type/format change:
//   - changed (error): breaking.
//   - compatible (info): a type swap safe only because the location isn't
//     strongly typed (object -> string in application/xml), not a real widening;
//     looseComment explains this verdict.
//   - generalized (info): otherwise (a genuine widening, or a safe format change).
//
// stronglyTyped is the location's strong-typing (typeformat.StronglyTyped for a media
// type; false for a text location such as a scalar parameter or header).
func requestTypeChangeId(typeDiff *diff.StringsDiff, formatDiff *diff.ValueDiff, stronglyTyped bool, looseComment string, schemaDiff *diff.SchemaDiff, generalizedId, compatibleId, changedId string) (id, comment string) {
	if typeformat.RequestBreaking(typeDiff, formatDiff, stronglyTyped, schemaDiff) {
		return changedId, ""
	}
	if typeformat.RequestLooseTypeSwap(typeDiff, schemaDiff) {
		return compatibleId, looseComment
	}
	return generalizedId, ""
}

func RequestPropertyTypeChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		schemaDiff := info.SchemaDiff
		typeDiff := schemaDiff.TypeDiff
		formatDiff := schemaDiff.FormatDiff

		if !typeDiff.Empty() || !formatDiff.Empty() {
			id, comment := requestTypeChangeId(typeDiff, formatDiff, typeformat.StronglyTyped(info.MediaType), typeformat.LooselyTypedCommentId, schemaDiff,
				RequestBodyTypeGeneralizedId, RequestBodyTypeCompatibleId, RequestBodyTypeChangedId)
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, schemaDiff, "type")
			result = append(result, info.NewChange(
				id,
				[]any{typeformat.Dimension(schemaDiff), typeformat.Base(schemaDiff), typeformat.Revision(schemaDiff)},
				comment,
			).WithSources(baseSource, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.PropertyDiff.Revision == nil {
				return
			}

			propSchemaDiff := p.PropertyDiff
			propTypeDiff := propSchemaDiff.TypeDiff
			propFormatDiff := propSchemaDiff.FormatDiff

			if !propTypeDiff.Empty() || !propFormatDiff.Empty() {
				id, comment := requestTypeChangeId(propTypeDiff, propFormatDiff, typeformat.StronglyTyped(info.MediaType), typeformat.LooselyTypedCommentId, propSchemaDiff,
					RequestPropertyTypeGeneralizedId, RequestPropertyTypeCompatibleId, RequestPropertyTypeChangedId)
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "type")
				result = append(result, p.NewChange(
					id,
					[]any{p.FullName(), typeformat.Dimension(propSchemaDiff), typeformat.Base(propSchemaDiff), typeformat.Revision(propSchemaDiff)},
					comment,
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
