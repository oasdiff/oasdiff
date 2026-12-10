package checker

import (
	"math/big"
	"strconv"

	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyMultipleOfSetId                    = "request-body-multiple-of-set"
	RequestPropertyMultipleOfSetId                = "request-property-multiple-of-set"
	RequestBodyMultipleOfUnsetId                  = "request-body-multiple-of-unset"
	RequestPropertyMultipleOfUnsetId              = "request-property-multiple-of-unset"
	RequestBodyMultipleOfChangedId                = "request-body-multiple-of-changed"
	RequestPropertyMultipleOfChangedId            = "request-property-multiple-of-changed"
	RequestBodyMultipleOfGeneralizedId            = "request-body-multiple-of-generalized"
	RequestBodyMultipleOfGeneralizedCommentId     = "request-body-multiple-of-generalized-comment"
	RequestPropertyMultipleOfGeneralizedId        = "request-property-multiple-of-generalized"
	RequestPropertyMultipleOfGeneralizedCommentId = "request-property-multiple-of-generalized-comment"
)

// isIntegerMultiple reports whether a is an integer multiple of b, in which
// case every multiple of a is also a multiple of b. The comparison is exact:
// each value is read back as the decimal it round-trips to, so 0.3 over 0.1
// is the rational 3 rather than a float slightly below it, and a ratio that
// is merely close to an integer is not one.
func isIntegerMultiple(a, b float64) bool {
	if b == 0 {
		return false
	}
	ratioA, okA := new(big.Rat).SetString(strconv.FormatFloat(a, 'g', -1, 64))
	ratioB, okB := new(big.Rat).SetString(strconv.FormatFloat(b, 'g', -1, 64))
	if !okA || !okB {
		return false
	}
	return new(big.Rat).Quo(ratioA, ratioB).IsInt()
}

func RequestPropertyMultipleOfUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if multipleOfDiff := info.SchemaDiff.MultipleOfDiff; multipleOfDiff != nil {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.MethodDiff, info.SchemaDiff, "multipleOf")
			switch {
			case multipleOfDiff.From == nil:
				result = append(result, info.NewChange(
					RequestBodyMultipleOfSetId,
					[]any{multipleOfDiff.To},
					boundSetComment,
				).WithSources(nil, revisionSource))
			case multipleOfDiff.To == nil:
				result = append(result, info.NewChange(
					RequestBodyMultipleOfUnsetId,
					[]any{multipleOfDiff.From},
					"",
				).WithSources(baseSource, revisionSource))
			case isIntegerMultiple(multipleOfDiff.From.(float64), multipleOfDiff.To.(float64)):
				result = append(result, info.NewChange(
					RequestBodyMultipleOfGeneralizedId,
					[]any{multipleOfDiff.From, multipleOfDiff.To},
					RequestBodyMultipleOfGeneralizedCommentId,
				).WithSources(baseSource, revisionSource))
			default:
				result = append(result, info.NewChange(
					RequestBodyMultipleOfChangedId,
					[]any{multipleOfDiff.From, multipleOfDiff.To},
					"",
				).WithSources(baseSource, revisionSource))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			multipleOfDiff := p.PropertyDiff.MultipleOfDiff
			if multipleOfDiff == nil {
				return
			}

			propName := p.FullName()
			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.MethodDiff, p.PropertyDiff, "multipleOf")
			switch {
			case multipleOfDiff.From == nil:
				result = append(result, p.NewChange(
					RequestPropertyMultipleOfSetId,
					[]any{propName, multipleOfDiff.To},
					boundSetComment,
				).WithSources(nil, propRevisionSource))
			case multipleOfDiff.To == nil:
				result = append(result, p.NewChange(
					RequestPropertyMultipleOfUnsetId,
					[]any{propName, multipleOfDiff.From},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			case isIntegerMultiple(multipleOfDiff.From.(float64), multipleOfDiff.To.(float64)):
				result = append(result, p.NewChange(
					RequestPropertyMultipleOfGeneralizedId,
					[]any{propName, multipleOfDiff.From, multipleOfDiff.To},
					RequestPropertyMultipleOfGeneralizedCommentId,
				).WithSources(propBaseSource, propRevisionSource))
			default:
				result = append(result, p.NewChange(
					RequestPropertyMultipleOfChangedId,
					[]any{propName, multipleOfDiff.From, multipleOfDiff.To},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}
