package object

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

func TestConditionallyRequired(t *testing.T) {
	required := &openapi3.SchemaRef{Value: &openapi3.Schema{Required: []string{"code"}}}
	cyclic := &openapi3.SchemaRef{Value: &openapi3.Schema{}}
	cyclic.Value.AnyOf = openapi3.SchemaRefs{cyclic}
	// A variant can refer back to the root through allOf. The root's
	// required list still describes an unconditional requirement.
	root := &openapi3.Schema{Required: []string{"code"}}
	root.OneOf = openapi3.SchemaRefs{{Value: &openapi3.Schema{AllOf: openapi3.SchemaRefs{{Value: root}}}}}
	require.False(t, conditionallyRequired(root, "code"))
	require.False(t, conditionallyRequired(required.Value, "code"))
	require.False(t, conditionallyRequired(&openapi3.Schema{AllOf: openapi3.SchemaRefs{required}}, "code"))
	for _, schema := range []*openapi3.Schema{
		{OneOf: openapi3.SchemaRefs{nil, required}},
		{OneOf: openapi3.SchemaRefs{{Value: &openapi3.Schema{AllOf: openapi3.SchemaRefs{required}}}}},
		{AllOf: openapi3.SchemaRefs{{Value: &openapi3.Schema{AnyOf: openapi3.SchemaRefs{required}}}}},
		{AnyOf: openapi3.SchemaRefs{cyclic, required}},
		{DependentRequired: map[string][]string{"kind": {"code"}}},
		{DependentSchemas: openapi3.Schemas{"kind": required}},
		{If: cyclic, Then: required},
		{If: cyclic, Else: required},
	} {
		require.True(t, conditionallyRequired(schema, "code"))
		require.False(t, conditionallyRequired(schema, "other"))
	}
	require.False(t, conditionallyRequired(&openapi3.Schema{Then: required}, "code"))
	require.False(t, conditionallyRequired(&openapi3.Schema{If: required}, "code"))
	require.False(t, conditionallyRequired(cyclic.Value, "code"))
}

func TestConditionalRemovalAcrossReferences(t *testing.T) {
	shared := &diff.SchemaDiff{Base: &openapi3.Schema{}}
	hidden := &diff.SchemaDiff{Base: &openapi3.Schema{WriteOnly: true}}
	property := schemawalk.Property{Parent: shared, Object: shared, Name: "code"}
	refs := schemawalk.Referrers{
		shared: {{Parent: shared, Variant: true}, {Parent: hidden, Name: "secret"}},
		hidden: {{}},
	}
	require.False(t, ConditionallyRequiredInBase(refs, property))
	require.False(t, VisibleInBaseResponse(refs, property))

	// A second path to the same schema makes it visible to the consumer.
	refs[shared] = append(refs[shared], schemawalk.Property{})
	require.True(t, VisibleInBaseResponse(refs, property))
}
