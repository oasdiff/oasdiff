package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterBecameEnumId = "request-parameter-became-enum"
)

func RequestParameterBecameEnumCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, config, func(p diffwalk.ParamInfo) {
		if p.SchemaDiff == nil {
			return
		}
		baseSource, revisionSource := location.SchemaFieldSources(p.OpInfo, p.SchemaDiff, "enum")

		if enumDiff := p.SchemaDiff.EnumDiff; enumDiff == nil || !enumDiff.EnumAdded {
			return
		}

		result = append(result, p.NewChange(
			RequestParameterBecameEnumId,
			[]any{p.Location, p.ParamName},
			"",
		).WithSources(baseSource, revisionSource))
	})
	return result
}
