package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterEnumValueAddedId   = "request-parameter-enum-value-added"
	RequestParameterEnumValueRemovedId = "request-parameter-enum-value-removed"
)

func RequestParameterEnumValueUpdatedCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil {
			return
		}

		result = append(result, checkParameterEnumDiff(
			p.OpInfo,
			p,
			p.ParamDiff.SchemaDiff,
			RequestParameterEnumValueRemovedId,
			RequestParameterEnumValueAddedId,
			func(enumVal any) []any { return []any{enumVal, p.Location, p.ParamName} },
		)...)
	})
	return result
}
