package checker_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/require"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/load"
)

func TestRequestParameterPropertyBecameEnum(t *testing.T) {
	base, err := open("../data/checker/request_parameter_property_became_enum_base.yaml")
	require.NoError(t, err)
	revision, err := open("../data/checker/request_parameter_property_became_enum_revision.yaml")
	require.NoError(t, err)

	d, sources, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), base, revision)
	require.NoError(t, err)

	changes := checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, sources, checker.INFO)
	requireApiChanges(t, []checker.ApiChange{
		{
			Id:          checker.RequestParameterPropertyBecameEnumId,
			Args:        []any{"unit", "path", "coords"},
			Operation:   "GET",
			Path:        "/pets/{coords}",
			OperationId: "listPets",
		},
		{
			Id:          checker.RequestParameterPropertyBecameEnumId,
			Args:        []any{"kind", "query", "filter"},
			Operation:   "GET",
			Path:        "/pets/{coords}",
			OperationId: "listPets",
		},
		checker.ApiChange{
			Id:          checker.RequestParameterPropertyBecameEnumId,
			Args:        []any{"internal", "query", "filter"},
			Operation:   "GET",
			Path:        "/pets/{coords}",
			OperationId: "listPets",
		}.WithAdjustments(checker.Guarded(checker.GuardReadOnly)),
		{
			Id:          checker.RequestParameterPropertyBecameEnumId,
			Args:        []any{"inner/kind", "query", "filter"},
			Operation:   "GET",
			Path:        "/pets/{coords}",
			OperationId: "listPets",
		},
		{
			Id:          checker.RequestParameterPropertyBecameEnumId,
			Args:        []any{"theme", "cookie", "prefs"},
			Operation:   "GET",
			Path:        "/pets/{coords}",
			OperationId: "listPets",
		},
		{
			// A header property keeps its own id.
			Id:          checker.RequestHeaderPropertyBecameEnumId,
			Args:        []any{"X-Meta", "kind"},
			Operation:   "GET",
			Path:        "/pets/{coords}",
			OperationId: "listPets",
		},
		{
			// A header parameter's own schema is reported once, as request-parameter-became-enum.
			Id:          checker.RequestParameterBecameEnumId,
			Args:        []any{"header", "X-Kind"},
			Operation:   "GET",
			Path:        "/pets/{coords}",
			OperationId: "listPets",
		},
	}, changes)

	localizer := checker.NewDefaultLocalizer()
	var texts []string
	for _, c := range changes {
		texts = append(texts, c.GetUncolorizedText(localizer))
		if args := c.(checker.ApiChange).Args; len(args) > 0 && args[0] == "internal" {
			require.Equal(t, checker.INFO, c.GetLevel())
		} else {
			require.Equal(t, checker.ERR, c.GetLevel())
		}
	}
	require.ElementsMatch(t, []string{
		"the property `unit` of the `path` request parameter `coords` was restricted to a list of enum values",
		"the property `kind` of the `query` request parameter `filter` was restricted to a list of enum values",
		"the property `internal` of the `query` request parameter `filter` was restricted to a list of enum values",
		"the property `inner/kind` of the `query` request parameter `filter` was restricted to a list of enum values",
		"the property `theme` of the `cookie` request parameter `prefs` was restricted to a list of enum values",
		"the `X-Meta` request header's property `kind` was restricted to a list of enum values",
		"the `header` request parameter `X-Kind` was restricted to a list of enum values",
	}, texts)
}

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
