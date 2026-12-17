package object

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/require"
)

func TestConditionallyRequired(t *testing.T) {
	required := &openapi3.SchemaRef{Value: &openapi3.Schema{Required: []string{"code"}}}
	cyclic := &openapi3.SchemaRef{Value: &openapi3.Schema{}}
	cyclic.Value.AnyOf = openapi3.SchemaRefs{cyclic}
	for _, schema := range []*openapi3.Schema{
		{OneOf: openapi3.SchemaRefs{nil, required}},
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
