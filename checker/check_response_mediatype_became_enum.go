package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseMediaTypeBecameEnumId = "response-mediatype-became-enum"
)

func ResponseMediaTypeBecameEnumCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, config, func(info diffwalk.MediaTypeInfo) {
		if !values.BecameEnum(info.SchemaDiff) {
			return
		}
		baseSource, revisionSource := location.SchemaFieldSources(info.OpInfo, info.SchemaDiff, "enum")
		result = append(result, info.NewChange(ResponseMediaTypeBecameEnumId, []any{info.MediaType, info.ResponseStatus}, "").
			WithSources(baseSource, revisionSource))
	})

	return result
}
