package diff

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/internal/nullability"
)

// NullableWrappingDiff marks that a schema was made nullable by wrapping it in
// a oneOf or anyOf with a bare null alternative: base X becomes
// oneOf: [{type: "null"}, X'] where X' is validation-equivalent to X. This is
// the common OpenAPI 3.1 idiom for making a $ref'd schema nullable, since a
// $ref cannot carry a type array.
//
// The wrap is equivalent to adding "null" to X's type set: the null branch
// cannot overlap X (the detector requires X to reject null), so oneOf's
// exactly-one rule behaves as anyOf here. Recognizing it keeps naive top-level
// comparisons (enum, pattern, type) from reading X's constraints as removed;
// they moved into the branch unchanged.
//
// Third member of the wrapping-recognition family, after ListOfTypesDiff
// (scalar type sets) and OneOfWrappingDiff (object alternatives, a breaking
// restructuring): this is the provably-safe wrapping shape those two don't
// classify.
type NullableWrappingDiff struct {
	// NullabilityAdded is true when the base schema was wrapped (the revision
	// accepts everything the base did, plus null).
	NullabilityAdded bool `json:"nullabilityAdded,omitempty" yaml:"nullabilityAdded,omitempty"`
	// NullabilityRemoved is true when the base was the wrapper and the
	// revision is its non-null branch (the revision accepts everything the
	// base did, except null).
	NullabilityRemoved bool `json:"nullabilityRemoved,omitempty" yaml:"nullabilityRemoved,omitempty"`
}

// Empty indicates whether a change was found in this element.
func (diff *NullableWrappingDiff) Empty() bool {
	return diff == nil || (!diff.NullabilityAdded && !diff.NullabilityRemoved)
}

// getNullableWrappingDiff detects the nullable-wrapping pattern in either
// direction (the revision wraps a schema equivalent to the base, or the base
// was the wrapper and the revision is its non-null branch) and returns nil
// when neither applies.
func getNullableWrappingDiff(u *unroller, base, revision *openapi3.Schema) *NullableWrappingDiff {
	if base == nil || revision == nil {
		return nil
	}
	if isNullableWrap(u, base, revision, false) {
		return &NullableWrappingDiff{NullabilityAdded: true}
	}
	if isNullableWrap(u, revision, base, true) {
		return &NullableWrappingDiff{NullabilityRemoved: true}
	}
	return nil
}

// isNullableWrap reports whether wrapped is exactly plain made nullable:
// oneOf or anyOf: [{type: "null"}, plain'] with plain' validation-equivalent
// to plain. reversed says that wrapped is the base side, so that the
// equivalence is asked as base against revision (see unroller.diff).
func isNullableWrap(u *unroller, plain, wrapped *openapi3.Schema, reversed bool) bool {
	// The plain side must itself be free of compositions (so the equivalence
	// below is meaningful) and must reject null: wrapping an already-nullable
	// schema is not a pure widening. Under oneOf's exactly-one rule null would
	// match both branches and be rejected; under anyOf nothing changes.
	if len(plain.OneOf) > 0 || len(plain.AnyOf) > 0 || len(plain.AllOf) > 0 || plain.Not != nil {
		return false
	}
	if nullability.TypeAccepts(plain) {
		return false
	}
	// The wrapped side must be a bare wrapper: exactly a two-branch oneOf or
	// anyOf, nothing constraining at the top level. Only the composition that
	// holds the branches is cleared, so a schema with both is not a wrapper.
	branches := wrapped.OneOf
	if len(branches) == 0 {
		branches = wrapped.AnyOf
	}
	if len(branches) != 2 {
		return false
	}
	bare := *wrapped
	if len(wrapped.OneOf) > 0 {
		bare.OneOf = nil
	} else {
		bare.AnyOf = nil
	}
	if !constrainsNothing(u.config, &bare) {
		return false
	}
	var payload *openapi3.SchemaRef
	nullBranches := 0
	for _, ref := range branches {
		if isBareNullSchema(u.config, schemaValue(ref)) {
			nullBranches++
			continue
		}
		payload = ref
	}
	if nullBranches != 1 || payload == nil {
		return false
	}
	if reversed {
		return u.equivalent(payload, &openapi3.SchemaRef{Value: plain})
	}
	return u.equivalent(&openapi3.SchemaRef{Value: plain}, payload)
}

// constrainsNothing reports whether the schema is validation-equivalent to the
// empty schema (which accepts everything). Checking by equivalence rather than
// by a hand-maintained field list means a validation keyword this package
// doesn't anticipate makes the recognition decline (safe) instead of silently
// passing (unsound).
func constrainsNothing(config *Config, schema *openapi3.Schema) bool {
	return SchemaRefsValidationEquivalent(config, &openapi3.SchemaRef{Value: schema}, emptySchemaRef())
}

// isBareNullSchema reports whether the schema accepts exactly null and nothing
// else: type ["null"], with everything beyond the type validation-equivalent
// to the empty schema (same rationale as constrainsNothing).
func isBareNullSchema(config *Config, schema *openapi3.Schema) bool {
	if schema == nil {
		return false
	}
	types := schema.Type.Slice()
	if len(types) != 1 || types[0] != "null" {
		return false
	}
	bare := *schema
	bare.Type = nil
	return constrainsNothing(config, &bare)
}

func emptySchemaRef() *openapi3.SchemaRef {
	return &openapi3.SchemaRef{Value: &openapi3.Schema{}}
}
