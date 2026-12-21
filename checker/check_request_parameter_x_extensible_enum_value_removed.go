package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterXExtensibleEnumValueRemovedId = "request-parameter-x-extensible-enum-value-removed"
)

func RequestParameterXExtensibleEnumValueRemovedCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, config, func(p diffwalk.ParamInfo) {
		for _, enumVal := range values.DeletedExtensibleEnumValues(p.ParamDiff.SchemaDiff) {
			baseSource, revisionSource := location.SchemaDeletedItemSources(p.OpInfo, p.ParamDiff.SchemaDiff, diff.XExtensibleEnumExtension, enumVal)
			result = append(result, p.NewChange(
				RequestParameterXExtensibleEnumValueRemovedId,
				[]any{enumVal, p.Location, p.ParamName},
				"",
			).WithSources(baseSource, revisionSource))
		}
	})
	return result
}
