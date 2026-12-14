package checker_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/require"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/load"
)

// In OpenAPI 3.1, adding an enum to a property that retains const does not
// narrow accepted values and must not emit an error, in any parameter location.
func TestRequestParameterPropertyBecameEnum_WithConst(t *testing.T) {
	for _, tc := range []struct {
		in   string
		enum []any
	}{
		{in: "query", enum: []any{"a"}},
		{in: "header", enum: []any{"a", "b"}},
	} {
		t.Run(tc.in, func(t *testing.T) {
			spec := func(enum []any) *load.SpecInfo {
				prop := &openapi3.Schema{
					Type:  &openapi3.Types{"string"},
					Const: "a",
					Enum:  enum,
				}
				param := &openapi3.Parameter{
					Name: "filter",
					In:   tc.in,
					Schema: &openapi3.SchemaRef{
						Value: &openapi3.Schema{
							Type:       &openapi3.Types{"object"},
							Properties: openapi3.Schemas{"kind": {Value: prop}},
						},
					},
				}
				op := &openapi3.Operation{
					OperationID: "listPets",
					Parameters:  openapi3.Parameters{{Value: param}},
					Responses:   openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{Value: &openapi3.Response{Description: new("OK")}})),
				}
				return &load.SpecInfo{Spec: &openapi3.T{
					OpenAPI: "3.1.0",
					Info:    &openapi3.Info{Title: "t", Version: "1.0.0"},
					Paths:   openapi3.NewPaths(openapi3.WithPath("/pets", &openapi3.PathItem{Get: op})),
				}}
			}

			d, sources, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), spec(nil), spec(tc.enum))
			require.NoError(t, err)

			changes := checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, sources, checker.ERR)
			require.Empty(t, changes)
		})
	}
}
