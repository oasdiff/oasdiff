package checker_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

func TestRequestBodyEncoding(t *testing.T) {
	for _, tc := range []struct {
		name, mediaType, version string
		before, after            string
		want                     int
	}{
		{"wider list", "multipart/related", "3.0.3", "image/png, application/json", "Application/JSON, image/*, text/plain", 0},
		{"quoted codecs", "multipart/related", "3.0.3", `video/mp4; codecs="svc1.56401E, avc1.4D401E", image/png`, "video/mp4, image/*", 0},
		{"quoted revision parameter", "multipart/related", "3.0.3", "image/png", `text/csv; cols="a\",image/png,b"`, 1},
		{"lost last type", "multipart/related", "3.0.3", "image/png, application/json", "image/png", 1},
		{"default", "multipart/related", "3.0.3", "application/json", "", 0},
		{"URL-encoded form", "application/x-www-form-urlencoded", "3.0.3", "application/json", "text/plain", 0},
		{"multipart form 3.0", "multipart/form-data", "3.0.3", "application/json", "text/plain", 1},
		{"multipart form 3.1", "multipart/form-data", "3.1.0", "application/json", "text/plain", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			load := func(contentType string) *openapi3.T {
				doc, err := open("../data/cases/media-type/request-body-encoding-content-type/base.yaml")
				require.NoError(t, err)
				doc.Spec.OpenAPI = tc.version
				body := doc.Spec.Paths.Value("/messages").Post.RequestBody.Value
				media := body.Content["multipart/related"]
				body.Content = openapi3.Content{tc.mediaType: media}
				enc := media.Encoding["message"]
				enc.ContentType = contentType
				enc.Style = "form"
				return doc.Spec
			}
			d, err := diff.Get(diff.NewConfig(), load(tc.before), load(tc.after))
			require.NoError(t, err)
			changes := checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, checker.INFO)
			require.Len(t, changes, tc.want)
			if tc.want == 1 {
				require.Equal(t, checker.RequestBodyContentTypeChangedId, changes[0].GetId())
			}
		})
	}
}

func TestRequestBodyEncodingIgnoredHeaders(t *testing.T) {
	load := func() *openapi3.T {
		doc, err := open("../data/cases/media-type/request-body-encoding-header-removed/base.yaml")
		require.NoError(t, err)
		return doc.Spec
	}
	headers := func(doc *openapi3.T) openapi3.Headers {
		return doc.Paths.Value("/messages").Post.RequestBody.Value.Content["multipart/related"].Encoding["message"].Headers
	}
	base, revision := load(), load()
	headers(base)["Content-Type"] = headers(base)["Content-Id"]
	headers(revision)["content-id"] = headers(revision)["Content-Id"]
	delete(headers(revision), "Content-Id")

	d, err := diff.Get(diff.NewConfig(), base, revision)
	require.NoError(t, err)
	require.Empty(t, checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, checker.INFO))
}
