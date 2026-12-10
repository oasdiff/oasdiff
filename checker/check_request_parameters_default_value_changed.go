package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterDefaultValueChangedId = "request-parameter-default-value-changed"
	RequestParameterDefaultValueAddedId   = "request-parameter-default-value-added"
	RequestParameterDefaultValueRemovedId = "request-parameter-default-value-removed"
)

func RequestParameterDefaultValueChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {

		baseParam := p.ParamDiff.Base
		if baseParam == nil || baseParam.Required {
			return
		}

		revisionParam := p.ParamDiff.Revision
		if revisionParam == nil || revisionParam.Required {
			return
		}

		if p.ParamDiff.SchemaDiff == nil {
			return
		}

		defaultValueDiff := p.ParamDiff.SchemaDiff.DefaultDiff
		if defaultValueDiff.Empty() {
			return
		}

		baseSource, revisionSource := location.SchemaFieldSources(operationsSources, p.OpInfo.Operations, p.ParamDiff.SchemaDiff, "default")
		appendResultItem := func(messageId string, a ...any) {
			result = append(result, p.NewChange(
				messageId,
				a,
				"",
			).WithSources(baseSource, revisionSource))
		}

		if defaultValueDiff.From == nil {
			appendResultItem(RequestParameterDefaultValueAddedId, p.Location, p.ParamName, defaultValueDiff.To)
		} else if defaultValueDiff.To == nil {
			appendResultItem(RequestParameterDefaultValueRemovedId, p.Location, p.ParamName, defaultValueDiff.From)
		} else {
			appendResultItem(RequestParameterDefaultValueChangedId, p.Location, p.ParamName, defaultValueDiff.From, defaultValueDiff.To)
		}
	})
	return result
}
