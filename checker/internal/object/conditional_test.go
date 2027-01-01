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
	require.False(t, ConditionallyRequiredInBase(refs, property, true))
	require.False(t, visibleInBaseResponse(refs, shared, property.Name))

	// A second path to the same schema makes it visible to the consumer.
	refs[shared] = append(refs[shared], schemawalk.Property{})
	require.True(t, visibleInBaseResponse(refs, shared, property.Name))

	// Only the private use of Shared has a dependency on code.
	private := &diff.SchemaDiff{Base: &openapi3.Schema{DependentRequired: map[string][]string{"kind": {"code"}}}}
	refs[shared] = append(refs[shared], schemawalk.Property{Parent: private, Variant: true})
	refs[private] = []schemawalk.Property{{Parent: hidden, Name: "nested"}}
	require.True(t, ConditionallyRequiredInBase(refs, property, false))
	require.False(t, ConditionallyRequiredInBase(refs, property, true))
	refs[private] = append(refs[private], schemawalk.Property{})
	require.True(t, ConditionallyRequiredInBase(refs, property, true))
}

func TestConditionalRemovalInsideObjectBranches(t *testing.T) {
	branch := &diff.SchemaDiff{Base: &openapi3.Schema{}}
	property := schemawalk.Property{Parent: branch, Object: branch, Name: "code"}
	for _, kind := range []string{"then", "else", "dependentSchemas"} {
		root := &diff.SchemaDiff{Base: &openapi3.Schema{
			If:                &openapi3.SchemaRef{Value: &openapi3.Schema{}},
			DependentRequired: map[string][]string{"kind": {"code"}},
		}}
		switch kind {
		case "then":
			root.ThenDiff = branch
		case "else":
			root.ElseDiff = branch
		case "dependentSchemas":
			root.DependentSchemasDiff = &diff.SchemasDiff{Modified: diff.ModifiedSchemasMap{"kind": branch}}
		}
		require.True(t, ConditionallyRequiredInBase(schemawalk.NewReferrers(root), property, true), kind)
		root.Base.If = nil
		require.Equal(t, kind == "dependentSchemas", ConditionallyRequiredInBase(schemawalk.NewReferrers(root), property, true), kind)
	}
}

func TestConditionalRemovalWithWriteOnlySibling(t *testing.T) {
	branch := &diff.SchemaDiff{Base: &openapi3.Schema{
		Properties:        openapi3.Schemas{"code": {Value: openapi3.NewStringSchema()}},
		DependentRequired: map[string][]string{"kind": {"code"}},
	}}
	annotation := &openapi3.SchemaRef{Value: &openapi3.Schema{
		Properties: openapi3.Schemas{"code": {Value: &openapi3.Schema{WriteOnly: true}}},
	}}
	property := schemawalk.Property{Parent: branch, Object: branch, Name: "code"}
	branch.Base.AllOf = openapi3.SchemaRefs{annotation}
	require.True(t, ConditionallyRequiredInBase(nil, property, false))
	require.False(t, ConditionallyRequiredInBase(nil, property, true))

	// A second use of the same branch can expose the field.
	branch.Base.AllOf = nil
	root := &diff.SchemaDiff{Base: &openapi3.Schema{
		AllOf: openapi3.SchemaRefs{{Value: branch.Base}, annotation},
	}}
	refs := schemawalk.Referrers{branch: {{Parent: root, AllOfRoot: root}}}
	property.Object = root
	require.False(t, ConditionallyRequiredInBase(refs, property, true))
	refs[branch] = append(refs[branch], schemawalk.Property{})
	require.True(t, ConditionallyRequiredInBase(refs, property, true))
}
