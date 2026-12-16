package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterBecameNotEnumId = "request-parameter-became-not-enum"
)

func RequestParameterBecameNotEnumCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil {
			return
		}

		if values.BecameNotEnum(p.ParamDiff.SchemaDiff) {
			baseSource, revisionSource := location.SchemaFieldSources(p.OpInfo, p.ParamDiff.SchemaDiff, "enum")
			result = append(result, p.NewChange(
				RequestParameterBecameNotEnumId,
				[]any{p.Location, p.ParamName},
				"",
			).WithSources(baseSource, revisionSource))
		}
	})
	return result
}
