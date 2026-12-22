package checker

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/typeformat"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/internal/nullability"
)

const (
	RequestParameterTypeChangedId                 = "request-parameter-type-changed"
	RequestParameterTypeGeneralizedId             = "request-parameter-type-generalized"
	RequestParameterTypeFormExplodeArrayCommentId = "request-parameter-type-form-explode-array-comment"
)

// isParameterScalarToFormExplodeArray reports whether typeDiff describes a
// non-array-to-array change on a parameter using form/explode serialization
// (the default for query and cookie parameters), where the new array's item
// accepts every value the old scalar did. Per the OpenAPI spec, a client
// sending a single value (?color=red) is a valid one-element array under these
// serialization rules, so such a widening is backwards-compatible.
func isParameterScalarToFormExplodeArray(paramDiff *diff.ParameterDiff, typeDiff *diff.StringsDiff) bool {
	if paramDiff == nil || paramDiff.Revision == nil || paramDiff.SchemaDiff == nil ||
		paramDiff.SchemaDiff.Base == nil || paramDiff.SchemaDiff.Revision == nil {
		return false
	}
	if typeDiff == nil {
		return false
	}

	// The revision must be a (possibly nullable) array and the base a non-array
	// scalar, or union of scalars. "null" is stripped so that preserving or adding
	// nullability around the widening stays in scope (a nullable scalar is
	// ["string","null"], a nullable array ["array","null"]). A base that is
	// untyped or already an array is out of scope and stays on the breaking path.
	addedSansNull := nullability.WithoutNull(typeDiff.Added)
	baseTypes := nullability.WithoutNull(paramDiff.SchemaDiff.Base.Type.Slice())
	if len(addedSansNull) != 1 || addedSansNull[0] != "array" || len(baseTypes) == 0 {
		return false
	}

	method, err := paramDiff.Revision.SerializationMethod()
	if err != nil || method == nil ||
		method.Style != openapi3.SerializationForm || !method.Explode {
		return false
	}

	revSchema := paramDiff.SchemaDiff.Revision
	if revSchema.Items == nil || revSchema.Items.Value == nil {
		return false
	}
	return itemAcceptsBaseScalarValues(paramDiff.SchemaDiff.Base, revSchema.Items.Value)
}

// itemAcceptsBaseScalarValues reports whether the array's item schema accepts
// every value the base scalar accepted, so wrapping the scalar in the array is
// safe. It splits the question along the two axes the rest of check_types.go
// uses:
//
//   - Type: the item's type must contain the base scalar's type(s). Query and
//     cookie parameters are weakly typed (every value is a string on the wire),
//     so typeformat.TypeContained applies the "anything is accepted as a string" rule and
//     the integer-within-number lattice. This is what makes, for example,
//     ["string","integer"] -> array<string> safe, consistent with how the
//     scalar-to-scalar ["string","integer"] -> string change is already treated.
//   - Value constraints: the item must not add or tighten a non-type constraint,
//     which could reject a value valid under the base (e.g. a `pattern` that
//     rejects "5"). With the type removed (compared above), the diff
//     engine's validation-equivalence check covers every remaining keyword
//     (including `const` and the 3.1 conditionals) centrally, ignoring
//     annotation-only differences such as description.
func itemAcceptsBaseScalarValues(base, item *openapi3.Schema) bool {
	if base == nil || item == nil {
		return false
	}

	if !typeformat.TypeContained(nullability.WithoutNull(item.Type.Slice()), nullability.WithoutNull(base.Type.Slice()), false) {
		return false
	}

	// Compare the non-type contract. Zero the type (handled above) and the
	// nullability (handled via "null" stripping / the nullable checkers) on copies
	// so the equivalence check sees only the value constraints.
	baseValue, itemValue := *base, *item
	baseValue.Type, itemValue.Type = nil, nil
	baseValue.Nullable, itemValue.Nullable = false, false
	return diff.SchemaRefsValidationEquivalent(diff.NewConfig(),
		&openapi3.SchemaRef{Value: &baseValue}, &openapi3.SchemaRef{Value: &itemValue})
}

func RequestParameterTypeChangedCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, config, func(p diffwalk.ParamInfo) {
		if p.SchemaDiff == nil {
			return
		}

		schemaDiff := p.SchemaDiff
		typeDiff := schemaDiff.TypeDiff
		formatDiff := schemaDiff.FormatDiff

		if !typeDiff.Empty() || !formatDiff.Empty() {

			id := RequestParameterTypeGeneralizedId
			comment := ""

			// The parameter's own value is serialized as a string on the wire
			// (query/path/header/cookie), so it is non-strongly-typed: a binary
			// generalized/changed verdict with stronglyTyped=false. This differs
			// on purpose from RequestParameterPropertyTypeChangedCheck, which cannot tell
			// how an object parameter is serialized and therefore forks three ways.
			breaking := typeformat.Breaking(typeDiff, formatDiff, false, schemaDiff.Revision.Type)
			if p.MediaType != "" {
				// a parameter that uses content is serialized as a body of its media type is
				breaking = typeformat.RequestBreaking(typeDiff, formatDiff, typeformat.StronglyTyped(p.MediaType), schemaDiff)
			}
			if breaking {
				if isParameterScalarToFormExplodeArray(p.ParamDiff, typeDiff) {
					// The type change would otherwise be breaking; explain why
					// widening to a form/explode array is safe so the verdict is
					// not surprising.
					comment = RequestParameterTypeFormExplodeArrayCommentId
				} else {
					id = RequestParameterTypeChangedId
				}
			}

			baseSource, revisionSource := location.SchemaFieldSources(p.OpInfo, schemaDiff, "type")
			result = append(result, p.NewChange(
				id,
				[]any{p.Location, p.ParamName, typeformat.Dimension(schemaDiff), typeformat.Base(schemaDiff), typeformat.Revision(schemaDiff)},
				comment,
			).WithSources(baseSource, revisionSource))
		}
	})
	return result
}
