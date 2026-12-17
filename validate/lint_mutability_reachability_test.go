package validate

import (
	"os"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker"
	"github.com/stretchr/testify/require"
)

func TestLint_RequiredMutabilityReachability(t *testing.T) {
	fixture, err := os.ReadFile("../data/validate/cases/mutability/required-read-only-and-write-only/spec.yaml")
	require.NoError(t, err)
	const readOnly = "required-read-only-property-in-request"
	const writeOnly = "required-write-only-property-in-response"

	for _, tt := range []struct {
		name    string
		version string
		edit    func(parent *openapi3.Schema, request, response *openapi3.MediaType)
		want    []string
	}{
		{name: "OpenAPI 3.0", version: "3.0.3"},
		{name: "OpenAPI 3.1", version: "3.1.0", want: []string{readOnly, writeOnly}},
		{name: "OpenAPI 3.2", version: "3.2.0", want: []string{readOnly, writeOnly}},
		{
			name: "optional properties", version: "3.1.0",
			edit: func(parent *openapi3.Schema, _, _ *openapi3.MediaType) { parent.Required = nil },
		},
		{
			name: "request-only parent preserves existing readOnly warning", version: "3.1.0",
			edit: func(_ *openapi3.Schema, _, response *openapi3.MediaType) { response.Schema = nil },
			want: []string{ReadOnlyOnlyInRequestsID},
		},
		{
			name: "response-only parent preserves existing writeOnly warning", version: "3.1.0",
			edit: func(_ *openapi3.Schema, request, _ *openapi3.MediaType) { request.Schema = nil },
			want: []string{WriteOnlyOnlyInResponsesID},
		},
		{
			name: "request only negates the parent", version: "3.1.0",
			edit: func(_ *openapi3.Schema, request, _ *openapi3.MediaType) {
				request.Schema = &openapi3.SchemaRef{Value: &openapi3.Schema{Not: request.Schema}}
			},
			want: []string{writeOnly},
		},
		{
			name: "response only tests the parent", version: "3.1.0",
			edit: func(_ *openapi3.Schema, _, response *openapi3.MediaType) {
				response.Schema = &openapi3.SchemaRef{Value: &openapi3.Schema{If: response.Schema}}
			},
			want: []string{readOnly},
		},
		{
			name: "negated reference before positive reference", version: "3.1.0",
			edit: func(_ *openapi3.Schema, request, _ *openapi3.MediaType) {
				request.Schema = &openapi3.SchemaRef{Value: &openapi3.Schema{
					AnyOf: openapi3.SchemaRefs{{Value: &openapi3.Schema{Not: request.Schema}}, request.Schema},
				}}
			},
			want: []string{readOnly, writeOnly},
		},
		{
			name: "unreachable parent", version: "3.1.0",
			edit: func(_ *openapi3.Schema, request, response *openapi3.MediaType) {
				request.Schema, response.Schema = nil, nil
			},
		},
		{
			name: "request reaches the leaf but not its requiring parent", version: "3.1.0",
			edit: func(parent *openapi3.Schema, request, _ *openapi3.MediaType) {
				request.Schema = parent.Properties["id"]
			},
			want: []string{WriteOnlyOnlyInResponsesID},
		},
		{
			name: "response reaches the leaf but not its requiring parent", version: "3.1.0",
			edit: func(parent *openapi3.Schema, _, response *openapi3.MediaType) {
				response.Schema = parent.Properties["id"]
			},
			want: []string{readOnly},
		},
		{
			name: "required and flags split across allOf", version: "3.1.0",
			edit: func(parent *openapi3.Schema, _, _ *openapi3.MediaType) {
				parent.AllOf = openapi3.SchemaRefs{{Value: &openapi3.Schema{Properties: parent.Properties}}}
				parent.Properties = nil
			},
			want: []string{readOnly, writeOnly},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			spec := mustLoad(t, string(fixture))
			spec.OpenAPI = tt.version
			if tt.edit != nil {
				post := spec.Paths.Map()["/pets"].Post
				tt.edit(spec.Components.Schemas["Pet"].Value,
					post.RequestBody.Value.Content["application/json"],
					post.Responses.Map()["200"].Value.Content["application/json"])
			}
			findings := lintMutabilityReachability(spec, "spec.yaml")
			var ids []string
			for _, finding := range findings {
				ids = append(ids, finding.Id)
				require.Equal(t, checker.WARN, finding.Level)
				if finding.Id == readOnly || finding.Id == writeOnly {
					require.Contains(t, finding.Text, "separate request and response schemas")
					require.Contains(t, finding.Text, "remove the property from required")
				}
			}
			require.ElementsMatch(t, tt.want, ids)
		})
	}
}

const requestOnlyReadOnlySpec = `
openapi: 3.0.0
info: { title: t, version: "1" }
paths:
  /items:
    post:
      requestBody:
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/Item'
      responses: { "200": { description: ok } }
components:
  schemas:
    Item:
      type: object
      properties:
        id:
          type: string
          readOnly: true
`

func TestLint_ReadOnlyOnlyInRequests(t *testing.T) {
	findings := lintMutabilityReachability(mustLoad(t, requestOnlyReadOnlySpec), "spec.yaml")
	require.Len(t, findings, 1)
	require.Equal(t, ReadOnlyOnlyInRequestsID, findings[0].Id)
	require.Equal(t, checker.WARN, findings[0].Level)
	require.Contains(t, findings[0].Text, `"id"`)
}

// The same component referenced by a response as well clears the finding:
// the readOnly property has a side where it appears.
func TestLint_ReadOnlySharedWithResponse(t *testing.T) {
	spec := mustLoad(t, `
openapi: 3.0.0
info: { title: t, version: "1" }
paths:
  /items:
    post:
      requestBody:
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/Item'
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Item'
components:
  schemas:
    Item:
      type: object
      properties:
        id:
          type: string
          readOnly: true
`)
	require.Empty(t, lintMutabilityReachability(spec, "spec.yaml"))
}

// The mirror: a writeOnly property in a schema only responses use.
func TestLint_WriteOnlyOnlyInResponses(t *testing.T) {
	spec := mustLoad(t, `
openapi: 3.0.0
info: { title: t, version: "1" }
paths:
  /items:
    get:
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                type: object
                properties:
                  secret:
                    type: string
                    writeOnly: true
`)
	findings := lintMutabilityReachability(spec, "spec.yaml")
	require.Len(t, findings, 1)
	require.Equal(t, WriteOnlyOnlyInResponsesID, findings[0].Id)
}

// A readOnly property in a response-only schema is the flag used as
// intended; nothing to report. An orphan component is not reported either:
// reachable from nowhere is not reachable only from requests.
func TestLint_ReadOnlyUsedAsIntended(t *testing.T) {
	spec := mustLoad(t, `
openapi: 3.0.0
info: { title: t, version: "1" }
paths:
  /items:
    get:
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Item'
components:
  schemas:
    Item:
      type: object
      properties:
        id:
          type: string
          readOnly: true
    Orphan:
      type: object
      properties:
        stale:
          type: string
          readOnly: true
`)
	require.Empty(t, lintMutabilityReachability(spec, "spec.yaml"))
}

// Reachability descends into sub-schemas: a readOnly property nested under
// an allOf branch of a request-only schema is found.
func TestLint_ReadOnlyNestedUnderAllOf(t *testing.T) {
	spec := mustLoad(t, `
openapi: 3.0.0
info: { title: t, version: "1" }
paths:
  /items:
    post:
      requestBody:
        content:
          application/json:
            schema:
              allOf:
                - type: object
                  properties:
                    id:
                      type: string
                      readOnly: true
      responses: { "200": { description: ok } }
`)
	findings := lintMutabilityReachability(spec, "spec.yaml")
	require.Len(t, findings, 1)
	require.Equal(t, ReadOnlyOnlyInRequestsID, findings[0].Id)
}

// Reachability crosses component indirections: the operation references a
// components.requestBodies entry, whose schema references one component
// schema, which nests another holding the readOnly property. All resolved
// refs share schema identity, so the marking reaches the leaf and the
// finding reports at its definition.
func TestLint_ReadOnlyThroughComponentChain(t *testing.T) {
	spec := mustLoad(t, `
openapi: 3.0.0
info: { title: t, version: "1" }
paths:
  /items:
    post:
      requestBody:
        $ref: '#/components/requestBodies/CreateItem'
      responses: { "200": { description: ok } }
components:
  requestBodies:
    CreateItem:
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Item'
  schemas:
    Item:
      type: object
      properties:
        meta:
          $ref: '#/components/schemas/Meta'
    Meta:
      type: object
      properties:
        id:
          type: string
          readOnly: true
`)
	findings := lintMutabilityReachability(spec, "spec.yaml")
	require.Len(t, findings, 1)
	require.Equal(t, ReadOnlyOnlyInRequestsID, findings[0].Id)
	require.Contains(t, findings[0].Text, `"id"`)
}

// The same chain with the leaf also referenced from a components.responses
// entry that an operation uses: the shared definition clears everywhere.
func TestLint_ComponentChainSharedWithResponse(t *testing.T) {
	spec := mustLoad(t, `
openapi: 3.0.0
info: { title: t, version: "1" }
paths:
  /items:
    post:
      requestBody:
        $ref: '#/components/requestBodies/CreateItem'
      responses:
        "200":
          $ref: '#/components/responses/ItemResponse'
components:
  requestBodies:
    CreateItem:
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Item'
  responses:
    ItemResponse:
      description: ok
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Meta'
  schemas:
    Item:
      type: object
      properties:
        meta:
          $ref: '#/components/schemas/Meta'
    Meta:
      type: object
      properties:
        id:
          type: string
          readOnly: true
`)
	require.Empty(t, lintMutabilityReachability(spec, "spec.yaml"))
}

// A callback whose operation carries the callback that reached it would mark
// the same path item forever. The readOnly property inside the callback is
// still reported, so the walk reaches through the cycle rather than stopping
// at it.
func TestLint_ReadOnlyInsideCallbackCycle(t *testing.T) {
	findings := lintMutabilityReachability(mustLoad(t, `
openapi: 3.0.3
info: { title: t, version: "1" }
paths:
  /x:
    post:
      responses: { "200": { description: ok } }
      callbacks:
        cb:
          $ref: '#/components/callbacks/cb'
components:
  callbacks:
    cb:
      '{$request.body#/u}':
        post:
          requestBody:
            content:
              application/json:
                schema:
                  $ref: '#/components/schemas/Item'
          responses: { "200": { description: ok } }
          callbacks:
            cb:
              $ref: '#/components/callbacks/cb'
  schemas:
    Item:
      type: object
      properties:
        id:
          type: string
          readOnly: true
`), "spec.yaml")

	require.Len(t, findings, 1)
	require.Equal(t, ReadOnlyOnlyInRequestsID, findings[0].Id)
	require.Contains(t, findings[0].Text, `"id"`)
}
