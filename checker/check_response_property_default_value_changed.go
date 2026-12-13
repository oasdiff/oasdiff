package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyDefaultValueAddedId       = "response-body-default-value-added"
	ResponseBodyDefaultValueRemovedId     = "response-body-default-value-removed"
	ResponseBodyDefaultValueChangedId     = "response-body-default-value-changed"
	ResponsePropertyDefaultValueAddedId   = "response-property-default-value-added"
	ResponsePropertyDefaultValueRemovedId = "response-property-default-value-removed"
	ResponsePropertyDefaultValueChangedId = "response-property-default-value-changed"
)

func ResponsePropertyDefaultValueChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if info.SchemaDiff.DefaultDiff != nil {
			defaultValueDiff := info.SchemaDiff.DefaultDiff
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "default")
			append1 := func(messageId string, a ...any) {
				result = append(result, info.NewChange(messageId, a, "").WithSources(baseSource, revisionSource))
			}
			if defaultValueDiff.From == nil {
				append1(ResponseBodyDefaultValueAddedId, info.MediaType, defaultValueDiff.To, info.ResponseStatus)
			} else if defaultValueDiff.To == nil {
				append1(ResponseBodyDefaultValueRemovedId, info.MediaType, defaultValueDiff.From, info.ResponseStatus)
			} else {
				append1(ResponseBodyDefaultValueChangedId, info.MediaType, defaultValueDiff.From, defaultValueDiff.To, info.ResponseStatus)
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.PropertyDiff == nil || p.PropertyDiff.Revision == nil || p.PropertyDiff.DefaultDiff == nil {
				return
			}

			defaultValueDiff := p.PropertyDiff.DefaultDiff
			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "default")
			appendProp := func(messageId string, a ...any) {
				result = append(result, p.NewChange(messageId, a, "").WithSources(propBaseSource, propRevisionSource))
			}
			if defaultValueDiff.From == nil {
				appendProp(ResponsePropertyDefaultValueAddedId, p.Name, defaultValueDiff.To, info.ResponseStatus)
			} else if defaultValueDiff.To == nil {
				appendProp(ResponsePropertyDefaultValueRemovedId, p.Name, defaultValueDiff.From, info.ResponseStatus)
			} else {
				appendProp(ResponsePropertyDefaultValueChangedId, p.Name, defaultValueDiff.From, defaultValueDiff.To, info.ResponseStatus)
			}
		})
	})

	return result
}
