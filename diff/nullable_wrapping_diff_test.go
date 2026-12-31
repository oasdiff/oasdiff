package diff

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/require"
)

func schemaRefs(schemas ...*openapi3.Schema) openapi3.SchemaRefs {
	refs := make(openapi3.SchemaRefs, 0, len(schemas))
	for _, schema := range schemas {
		refs = append(refs, &openapi3.SchemaRef{Value: schema})
	}
	return refs
}

func TestGetNullableWrappingDiff(t *testing.T) {
	cfg := NewConfig()
	str := &openapi3.Schema{Type: &openapi3.Types{"string"}, Enum: []any{"a", "b"}}
	null := &openapi3.Schema{Type: &openapi3.Types{"null"}}
	wrap := func(branches ...*openapi3.Schema) *openapi3.Schema {
		return &openapi3.Schema{OneOf: schemaRefs(branches...)}
	}

	require.False(t, getNullableWrappingDiff(newUnroller(cfg, newState()), str, wrap(null, str)).Empty(), "the pure wrap is recognized")
	require.False(t, getNullableWrappingDiff(newUnroller(cfg, newState()), str, wrap(str, null)).Empty(), "branch order does not matter")

	nullableStr := &openapi3.Schema{Type: &openapi3.Types{"string", "null"}}
	require.True(t, getNullableWrappingDiff(newUnroller(cfg, newState()), nullableStr, wrap(null, nullableStr)).Empty(),
		"wrapping an already-nullable schema is not a pure widening under oneOf")

	other := &openapi3.Schema{Type: &openapi3.Types{"string"}, Enum: []any{"a"}}
	require.True(t, getNullableWrappingDiff(newUnroller(cfg, newState()), str, wrap(null, other)).Empty(),
		"a non-equivalent branch is not recognized")

	require.True(t, getNullableWrappingDiff(newUnroller(cfg, newState()), str, wrap(null, str, str)).Empty(),
		"only a two-branch wrap is recognized")

	nullWithEnum := &openapi3.Schema{Type: &openapi3.Types{"null"}, Enum: []any{"x"}}
	require.True(t, getNullableWrappingDiff(newUnroller(cfg, newState()), str, wrap(nullWithEnum, str)).Empty(),
		"a constrained null branch is not a bare null")

	// The bare-ness checks are by validation equivalence to the empty schema,
	// not a field list: an unanticipated constraining keyword on the wrapper
	// declines the recognition, while annotations don't.
	constrained := wrap(null, str)
	constrained.MinProps = 1
	require.True(t, getNullableWrappingDiff(newUnroller(cfg, newState()), str, constrained).Empty(),
		"a wrapper with its own constraints is not bare")

	annotated := wrap(null, str)
	annotated.Description = "now nullable"
	require.False(t, getNullableWrappingDiff(newUnroller(cfg, newState()), str, annotated).Empty(),
		"annotations on the wrapper don't block the recognition")

	nullDescribed := &openapi3.Schema{Type: &openapi3.Types{"null"}, Description: "no value"}
	require.False(t, getNullableWrappingDiff(newUnroller(cfg, newState()), str, wrap(nullDescribed, str)).Empty(),
		"annotations on the null branch don't block the recognition")
}

func TestGetNullableWrappingDiff_AnyOf(t *testing.T) {
	cfg := NewConfig()
	str := &openapi3.Schema{Type: &openapi3.Types{"string"}, Enum: []any{"a", "b"}}
	null := &openapi3.Schema{Type: &openapi3.Types{"null"}}
	wrapped := &openapi3.Schema{AnyOf: schemaRefs(str, null)}

	require.Equal(t, &NullableWrappingDiff{NullabilityAdded: true}, getNullableWrappingDiff(newUnroller(cfg, newState()), str, wrapped))
	require.Equal(t, &NullableWrappingDiff{NullabilityRemoved: true}, getNullableWrappingDiff(newUnroller(cfg, newState()), wrapped, str))

	nullableStr := &openapi3.Schema{Type: &openapi3.Types{"string", "null"}}
	require.True(t, getNullableWrappingDiff(newUnroller(cfg, newState()), nullableStr, &openapi3.Schema{AnyOf: schemaRefs(nullableStr, null)}).Empty(),
		"wrapping an already-nullable schema in anyOf changes nothing")

	require.True(t, getNullableWrappingDiff(newUnroller(cfg, newState()), str, &openapi3.Schema{AnyOf: schemaRefs(str, null, str)}).Empty(),
		"only a two-branch wrap is recognized")

	require.True(t, getNullableWrappingDiff(newUnroller(cfg, newState()), str, &openapi3.Schema{OneOf: schemaRefs(str, null), AnyOf: schemaRefs(str, null)}).Empty(),
		"a schema with both compositions is not a bare wrapper")
}

// The pairs that recognizing a wrap compares are built with the graph, so an
// unroll adds none.
func TestNullableWrapping_CandidatesBuiltBeforeUnroll(t *testing.T) {
	// each call returns a new recursive schema, so the two sides are compared
	// only through the wrap
	tree := func() *openapi3.Schema {
		schema := &openapi3.Schema{Type: &openapi3.Types{"object"}}
		schema.Properties = openapi3.Schemas{"parent": {Ref: "#/components/schemas/Tree", Value: schema}}
		return schema
	}
	null := &openapi3.Schema{Type: &openapi3.Types{"null"}}
	oneOf := &openapi3.Schema{OneOf: schemaRefs(tree(), null)}
	anyOf := &openapi3.Schema{AnyOf: schemaRefs(tree(), null)}

	for name, pair := range map[string][2]*openapi3.Schema{
		"oneOf added":   {tree(), oneOf},
		"oneOf removed": {oneOf, tree()},
		"anyOf added":   {tree(), anyOf},
		"anyOf removed": {anyOf, tree()},
	} {
		t.Run(name, func(t *testing.T) {
			cfg, state := NewConfig(), newState()
			node, err := getSchemaDiffNode(cfg, state, &openapi3.SchemaRef{Value: pair[0]}, &openapi3.SchemaRef{Value: pair[1]})
			require.NoError(t, err)
			built := len(state.graph.nodes)

			u := newUnroller(cfg, state)
			unrolled := u.unroll(node)
			require.NoError(t, u.err)
			require.False(t, unrolled.NullableWrappingDiff.Empty())
			require.Len(t, state.graph.nodes, built)
		})
	}
}
