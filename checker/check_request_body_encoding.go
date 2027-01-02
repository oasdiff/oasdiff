package checker

import (
	"mime"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/internal/oasversion"
)

const (
	RequestBodyContentTypeChangedId = "request-body-content-type-changed"
	RequestBodyHeaderRemovedId      = "request-body-header-removed"
)

// RequestBodyEncodingCheck reports removed multipart headers and content types
// no longer accepted by a multipart or URL-encoded request part. It compares
// explicit content types on both sides, ignoring media type parameters as
// kin-openapi does. It does not infer defaults from the schema.
func RequestBodyEncodingCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedOperations(diffReport, config, func(op diffwalk.OpInfo, method *diff.MethodDiff) {
		body := method.RequestBodyDiff
		if body == nil || body.ContentDiff == nil {
			return
		}
		for name, media := range body.ContentDiff.MediaTypeModified {
			if media.EncodingsDiff == nil {
				continue
			}
			mediaType, _, err := mime.ParseMediaType(name)
			multipart := strings.HasPrefix(mediaType, "multipart/")
			if err != nil || (!multipart && mediaType != "application/x-www-form-urlencoded") {
				continue
			}
			baseName := name
			if media.NameDiff != nil {
				baseName, _ = media.NameDiff.NameDiff.From.(string)
			}
			for part, encoding := range media.EncodingsDiff.Modified {
				base := requestEncoding(method.Base, baseName, part)
				revision := requestEncoding(method.Revision, name, part)
				if base == nil || revision == nil {
					continue
				}
				if encoding.ContentTypeDiff != nil &&
					usesEncodingContentType(base, mediaType, diffReport.BaseOpenAPI) &&
					usesEncodingContentType(revision, mediaType, diffReport.RevisionOpenAPI) &&
					losesContentType(base, revision) {
					result = append(result, op.NewChange(
						RequestBodyContentTypeChangedId, []any{part, name, base.ContentType, revision.ContentType}, "",
					).WithSources(
						location.NewSourceFromField(method.Base, base.Origin, "contentType"),
						location.NewSourceFromField(method.Revision, revision.Origin, "contentType"),
					))
				}
				if !multipart || encoding.HeadersDiff == nil || len(encoding.HeadersDiff.Deleted) == 0 {
					continue
				}
				// The diff keeps the original spelling of header names. Content-Type
				// is controlled by the encoding's contentType field alone.
				present := map[string]bool{"content-type": true}
				for header := range revision.Headers {
					present[strings.ToLower(header)] = true
				}
				for _, header := range encoding.HeadersDiff.Deleted {
					if present[strings.ToLower(header)] {
						continue
					}
					source := location.RequestBodyMediaTypeSource(method.Base, baseName)
					if ref := base.Headers[header]; ref != nil && ref.Value != nil && ref.Value.Origin != nil {
						source = location.NewSourceFromOrigin(method.Base, ref.Value.Origin)
					}
					result = append(result, op.NewChange(
						RequestBodyHeaderRemovedId, []any{header, part, name}, "",
					).WithSources(source, nil))
				}
			}
		}
	})
	return result
}

func requestEncoding(op *openapi3.Operation, name, part string) *openapi3.Encoding {
	if op == nil || op.RequestBody == nil || op.RequestBody.Value == nil {
		return nil
	}
	if media := op.RequestBody.Value.Content[name]; media != nil {
		return media.Encoding[part]
	}
	return nil
}

// Explicit serialization keywords override contentType for URL-encoded forms
// and, since OpenAPI 3.1, multipart/form-data.
func usesEncodingContentType(enc *openapi3.Encoding, mediaType, version string) bool {
	if enc.ContentType == "" {
		return false
	}
	formData := mediaType == "multipart/form-data" && oasversion.Of(version) == oasversion.OpenAPI31
	if mediaType != "application/x-www-form-urlencoded" && !formData {
		return true
	}
	if enc.Style != "" || enc.Explode != nil || enc.AllowReserved {
		return false
	}
	// Only origin tracking distinguishes an explicit false from omission.
	if enc.Origin != nil {
		_, explicit := enc.Origin.Fields.Lookup("allowReserved")
		return !explicit
	}
	return true
}

func losesContentType(base, revision *openapi3.Encoding) bool {
	allowed := openapi3.Encoding{ContentType: bareMediaRanges(revision.ContentType)}
	for mediaType := range strings.SplitSeq(bareMediaRanges(base.ContentType), ",") {
		if !allowed.AllowsContentType(mediaType) {
			return true
		}
	}
	return false
}

// AllowsContentType splits on every comma before ignoring parameters.
// Strip parameters first so a quoted comma (e.g. codecs="s263, samr")
// cannot introduce a spurious media range on either side.
func bareMediaRanges(list string) string {
	if !strings.Contains(list, ";") {
		return list
	}
	var ranges strings.Builder
	var params, quoted bool
	for i := 0; i < len(list); i++ {
		if !params {
			if list[i] == ';' {
				params = true
			} else {
				ranges.WriteByte(list[i])
			}
			continue
		}
		switch list[i] {
		case '\\':
			if quoted {
				i++
			}
		case '"':
			quoted = !quoted
		case ',':
			if !quoted {
				ranges.WriteByte(',')
				params = false
			}
		}
	}
	return ranges.String()
}
