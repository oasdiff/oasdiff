package diff

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/require"
)

func TestMediaTypeFallbackProjection(t *testing.T) {
	schema := &openapi3.SchemaRef{Value: openapi3.NewStringSchema()}
	media := &openapi3.MediaType{Schema: schema}
	explicit := openapi3.Content{"application/json": media, "application/*": media}
	fallback := openapi3.Content{"application/*": media}

	for _, tc := range []struct {
		name           string
		base, revised  openapi3.Content
		added, deleted []string
	}{
		{"remove", explicit, fallback, nil, []string{"application/json"}},
		{"add", fallback, explicit, []string{"application/json"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := getContentDiff(NewConfig(), newState(), tc.base, tc.revised)
			require.NoError(t, err)
			require.NotNil(t, raw)
			require.ElementsMatch(t, tc.added, raw.MediaTypeAdded)
			require.ElementsMatch(t, tc.deleted, raw.MediaTypeDeleted)
			require.NotNil(t, raw.compatibility)
			method := &MethodDiff{RequestBodyDiff: &RequestBodyDiff{ContentDiff: raw}}
			projected := method.ForCompatibility()
			require.NotSame(t, method, projected)
			require.Same(t, raw, method.RequestBodyDiff.ContentDiff)
			require.True(t, projected.RequestBodyDiff.ContentDiff.Empty())
		})
	}
}

func TestMediaTypeFallbackPropagatesInvalidContent(t *testing.T) {
	wildcard := openapi3.Content{"application/*": {}}
	invalid := openapi3.Content{"application/*": {}, "application/json": nil}
	for _, tc := range []struct {
		name          string
		base, revised openapi3.Content
	}{
		{"invalid removed type", invalid, wildcard},
		{"invalid added type", wildcard, invalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := getContentDiff(NewConfig(), newState(), tc.base, tc.revised)
			require.EqualError(t, err, "media type is nil")
			require.Nil(t, got)
		})
	}
}

func TestResponseFallbackProjectsNestedMediaCoverage(t *testing.T) {
	media := &openapi3.MediaType{Schema: &openapi3.SchemaRef{Value: openapi3.NewStringSchema()}}
	rangeResponse := &openapi3.ResponseRef{
		Value: &openapi3.Response{Content: openapi3.Content{"application/*": media}},
	}
	explicitResponse := &openapi3.ResponseRef{
		Value: &openapi3.Response{Content: openapi3.Content{"application/*": media, "application/json": media}},
	}
	base := openapi3.NewResponses()
	base.Set("2XX", rangeResponse)
	base.Set("200", explicitResponse)
	revision := openapi3.NewResponses()
	revision.Set("2XX", rangeResponse)

	for _, tc := range []struct {
		name        string
		left, right *openapi3.Responses
		wasDeleted  bool
	}{
		{"remove", base, revision, true},
		{"add", revision, base, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := getResponsesDiff(NewConfig(), newState(), tc.left, tc.right)
			require.NoError(t, err)
			require.NotNil(t, raw)
			if tc.wasDeleted {
				require.Equal(t, []string{"200"}, raw.Deleted)
			} else {
				require.Equal(t, []string{"200"}, raw.Added)
			}
			projected := (&MethodDiff{ResponsesDiff: raw}).ForCompatibility().ResponsesDiff
			require.NotSame(t, raw, projected)
			require.Empty(t, projected.Deleted)
			require.Empty(t, projected.Added)
			require.Contains(t, projected.Modified, "200")
			require.NotNil(t, projected.Modified["200"].ContentDiff)
			require.True(t, projected.Modified["200"].ContentDiff.Empty())
		})
	}
}

func TestResponseFallbackPropagatesInvalidReference(t *testing.T) {
	wildcard := openapi3.NewResponses()
	fallback := &openapi3.ResponseRef{Value: &openapi3.Response{}}
	wildcard.Set("2XX", fallback)
	invalid := openapi3.NewResponses()
	invalid.Set("2XX", fallback)
	invalid.Set("200", nil)

	for _, tc := range []struct {
		name        string
		left, right *openapi3.Responses
	}{
		{"invalid removed response", invalid, wildcard},
		{"invalid added response", wildcard, invalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := getResponsesDiff(NewConfig(), newState(), tc.left, tc.right)
			require.EqualError(t, err, "response reference is nil")
			require.Nil(t, got)
		})
	}
}

func TestResponseFallbackOnlyMatchesValidStatusKeys(t *testing.T) {
	responses := openapi3.NewResponses()
	defaultResponse := &openapi3.ResponseRef{Value: &openapi3.Response{}}
	rangeResponse := &openapi3.ResponseRef{Value: &openapi3.Response{}}
	responses.Set("default", defaultResponse)
	responses.Set("2XX", rangeResponse)
	fallback := responseFallback(responses)

	for _, tc := range []struct {
		key  string
		want *openapi3.ResponseRef
	}{
		{"201", rangeResponse},
		{"500", defaultResponse},
		{"4XX", defaultResponse},
		{"default", nil},
		{"20", nil},
		{"600", nil},
		{"abc", nil},
	} {
		t.Run(tc.key, func(t *testing.T) {
			got, covered := fallback(tc.key)
			require.Equal(t, tc.want != nil, covered)
			if tc.want == nil {
				require.Nil(t, got)
			} else {
				require.Same(t, tc.want, got)
			}
		})
	}
}

func TestFallbackProjectionUsesTheEffectiveSchema(t *testing.T) {
	json := &openapi3.MediaType{Schema: &openapi3.SchemaRef{Value: openapi3.NewObjectSchema()}}
	fallback := &openapi3.MediaType{Schema: &openapi3.SchemaRef{Value: openapi3.NewStringSchema()}}
	explicitContent := openapi3.Content{"application/json": json, "application/*": fallback}
	fallbackContent := openapi3.Content{"application/*": fallback}
	base := openapi3.NewResponses()
	base.Set("200", &openapi3.ResponseRef{Value: &openapi3.Response{Content: explicitContent}})
	revision := openapi3.NewResponses()
	revision.Set("200", &openapi3.ResponseRef{Value: &openapi3.Response{Content: fallbackContent}})

	raw, err := getResponsesDiff(NewConfig(), newState(), base, revision)
	require.NoError(t, err)
	require.NotNil(t, raw)
	require.Contains(t, raw.Modified, "200")
	require.Equal(t, []string{"application/json"}, raw.Modified["200"].ContentDiff.MediaTypeDeleted)
	method := &MethodDiff{ResponsesDiff: raw}
	projected := method.ForCompatibility()
	require.NotSame(t, method, projected)
	content := projected.ResponsesDiff.Modified["200"].ContentDiff
	require.Empty(t, content.MediaTypeDeleted)
	require.Contains(t, content.MediaTypeModified, "application/json")
	require.NotNil(t, content.MediaTypeModified["application/json"].SchemaDiff)
}

func TestMethodWithoutMatchingFallbackKeepsStructuralDiff(t *testing.T) {
	base := openapi3.Content{"application/json": {}}
	revision := openapi3.Content{"text/plain": {}}
	raw, err := getContentDiff(NewConfig(), newState(), base, revision)
	require.NoError(t, err)
	require.NotNil(t, raw)
	require.Equal(t, []string{"application/json"}, raw.MediaTypeDeleted)
	require.Equal(t, []string{"text/plain"}, raw.MediaTypeAdded)
	method := &MethodDiff{RequestBodyDiff: &RequestBodyDiff{ContentDiff: raw}}
	require.Same(t, method, method.ForCompatibility())
}
