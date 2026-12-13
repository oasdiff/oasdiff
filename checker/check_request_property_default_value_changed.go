package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyDefaultValueAddedId       = "request-body-default-value-added"
	RequestBodyDefaultValueRemovedId     = "request-body-default-value-removed"
	RequestBodyDefaultValueChangedId     = "request-body-default-value-changed"
	RequestPropertyDefaultValueAddedId   = "request-property-default-value-added"
	RequestPropertyDefaultValueRemovedId = "request-property-default-value-removed"
	RequestPropertyDefaultValueChangedId = "request-property-default-value-changed"
)

func RequestPropertyDefaultValueChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if info.SchemaDiff.DefaultDiff != nil {
			defaultValueDiff := info.SchemaDiff.DefaultDiff
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "default")
			append1 := func(messageId string, a ...any) {
				result = append(result, info.NewChange(messageId, a, "").WithSources(baseSource, revisionSource))
			}
			if defaultValueDiff.From == nil {
				append1(RequestBodyDefaultValueAddedId, info.MediaType, defaultValueDiff.To)
			} else if defaultValueDiff.To == nil {
				append1(RequestBodyDefaultValueRemovedId, info.MediaType, defaultValueDiff.From)
			} else {
				append1(RequestBodyDefaultValueChangedId, info.MediaType, defaultValueDiff.From, defaultValueDiff.To)
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if p.PropertyDiff == nil || p.PropertyDiff.DefaultDiff == nil {
				return
			}

			defaultValueDiff := p.PropertyDiff.DefaultDiff
			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "default")
			appendProp := func(messageId string, a ...any) {
				result = append(result, p.NewChange(messageId, a, "").WithSources(propBaseSource, propRevisionSource))
			}

			if defaultValueDiff.From == nil {
				appendProp(RequestPropertyDefaultValueAddedId, p.Name, defaultValueDiff.To)
			} else if defaultValueDiff.To == nil {
				appendProp(RequestPropertyDefaultValueRemovedId, p.Name, defaultValueDiff.From)
			} else {
				appendProp(RequestPropertyDefaultValueChangedId, p.Name, defaultValueDiff.From, defaultValueDiff.To)
			}
		})
	})

	return result
}
