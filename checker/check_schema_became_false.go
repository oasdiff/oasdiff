package checker

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodySchemaBecameFalseId        = "request-body-schema-became-false"
	RequestBodySchemaBecameNotFalseId     = "request-body-schema-became-not-false"
	RequestPropertySchemaBecameFalseId    = "request-property-schema-became-false"
	RequestPropertySchemaBecameNotFalseId = "request-property-schema-became-not-false"

	ResponseBodySchemaBecameFalseId        = "response-body-schema-became-false"
	ResponseBodySchemaBecameNotFalseId     = "response-body-schema-became-not-false"
	ResponsePropertySchemaBecameFalseId    = "response-property-schema-became-false"
	ResponsePropertySchemaBecameNotFalseId = "response-property-schema-became-not-false"

	RequestParameterSchemaBecameFalseId            = "request-parameter-schema-became-false"
	RequestParameterSchemaBecameNotFalseId         = "request-parameter-schema-became-not-false"
	RequestParameterPropertySchemaBecameFalseId    = "request-parameter-property-schema-became-false"
	RequestParameterPropertySchemaBecameNotFalseId = "request-parameter-property-schema-became-not-false"

	ResponseHeaderSchemaBecameFalseId    = "response-header-schema-became-false"
	ResponseHeaderSchemaBecameNotFalseId = "response-header-schema-became-not-false"

	// A property schema narrowing to nothing is reported at the level the
	// law derives for a response narrowing, with this comment naming what
	// the reader likely wants to know instead.
	ResponsePropertySchemaBecameFalseCommentId = "response-property-schema-became-false-comment"
)

// falseSchemaChangeId returns the id for a schema that became or stopped
// being the boolean schema `false`, or "" when neither happened. `true` is
// not a transition worth an id of its own: it accepts the same instances as
// the empty schema, so a change to or from it is fully described by the
// keyword-level findings.
func falseSchemaChangeId(d *diff.SchemaDiff, falseId, notFalseId string) string {
	if d == nil || d.AlwaysDiff == nil {
		return ""
	}
	if d.AlwaysDiff.To == false {
		return falseId
	}
	if d.AlwaysDiff.From == false {
		return notFalseId
	}
	return ""
}

// falseItemsChangeId is falseSchemaChangeId for an items schema that appears
// as or disappears from `false` (closing or reopening a tuple). A one-sided
// diff carries only the added or deleted flag and the property walk skips
// one-sided nodes, so the transition is detected at the parent, whose
// document sides hold the schema. Other one-sided sub-schema slots stay
// unclassified, so a `false` or empty-equivalent schema appearing or
// disappearing there is reported by the shape of the edit alone.
func falseItemsChangeId(d *diff.SchemaDiff, falseId, notFalseId string) string {
	if d == nil || d.ItemsDiff == nil {
		return ""
	}
	if d.ItemsDiff.SchemaAdded && d.Revision != nil && isFalseSchemaRef(d.Revision.Items) {
		return falseId
	}
	if d.ItemsDiff.SchemaDeleted && d.Base != nil && isFalseSchemaRef(d.Base.Items) {
		return notFalseId
	}
	return ""
}

func isFalseSchemaRef(ref *openapi3.SchemaRef) bool {
	return ref != nil && ref.Value != nil && ref.Value.Always != nil && !*ref.Value.Always
}

func falseSchemaComment(id string) string {
	if id == ResponsePropertySchemaBecameFalseId {
		return ResponsePropertySchemaBecameFalseCommentId
	}
	return ""
}

func RequestPropertySchemaBecameFalseCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if id := falseSchemaChangeId(info.SchemaDiff, RequestBodySchemaBecameFalseId, RequestBodySchemaBecameNotFalseId); id != "" {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "type")
			result = append(result, info.NewChange(id, nil, "").
				WithSources(baseSource, revisionSource))
		}

		if id := falseItemsChangeId(info.SchemaDiff, RequestPropertySchemaBecameFalseId, RequestPropertySchemaBecameNotFalseId); id != "" {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "items")
			result = append(result, info.NewChange(id, []any{"items"}, "").
				WithSources(baseSource, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if id := falseSchemaChangeId(p.PropertyDiff, RequestPropertySchemaBecameFalseId, RequestPropertySchemaBecameNotFalseId); id != "" {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "type")
				result = append(result, p.NewChange(
					id,
					[]any{p.FullName()},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}
			if id := falseItemsChangeId(p.PropertyDiff, RequestPropertySchemaBecameFalseId, RequestPropertySchemaBecameNotFalseId); id != "" {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "items")
				result = append(result, p.NewChange(
					id,
					[]any{p.ChildName("items")},
					"",
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}

func ResponsePropertySchemaBecameFalseCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if id := falseSchemaChangeId(info.SchemaDiff, ResponseBodySchemaBecameFalseId, ResponseBodySchemaBecameNotFalseId); id != "" {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "type")
			result = append(result, info.NewChange(id, nil, falseSchemaComment(id)).
				WithSources(baseSource, revisionSource))
		}

		if id := falseItemsChangeId(info.SchemaDiff, ResponsePropertySchemaBecameFalseId, ResponsePropertySchemaBecameNotFalseId); id != "" {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "items")
			result = append(result, info.NewChange(id, []any{"items", info.ResponseStatus}, falseSchemaComment(id)).
				WithSources(baseSource, revisionSource))
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if id := falseSchemaChangeId(p.PropertyDiff, ResponsePropertySchemaBecameFalseId, ResponsePropertySchemaBecameNotFalseId); id != "" {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "type")
				result = append(result, p.NewChange(
					id,
					[]any{p.FullName(), info.ResponseStatus},
					falseSchemaComment(id),
				).WithSources(propBaseSource, propRevisionSource))
			}
			if id := falseItemsChangeId(p.PropertyDiff, ResponsePropertySchemaBecameFalseId, ResponsePropertySchemaBecameNotFalseId); id != "" {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "items")
				result = append(result, p.NewChange(
					id,
					[]any{p.ChildName("items"), info.ResponseStatus},
					falseSchemaComment(id),
				).WithSources(propBaseSource, propRevisionSource))
			}
		})
	})

	return result
}

func RequestParameterSchemaBecameFalseCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.SchemaDiff == nil {
			return
		}

		if id := falseSchemaChangeId(p.ParamDiff.SchemaDiff, RequestParameterSchemaBecameFalseId, RequestParameterSchemaBecameNotFalseId); id != "" {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, p.OpInfo.Operations, p.ParamDiff.SchemaDiff, "type")
			result = append(result, p.NewChange(
				id,
				[]any{p.Location, p.ParamName},
				"",
			).WithSources(baseSource, revisionSource))
		}

		p.WalkProperties(func(prop diffwalk.ParamPropertyInfo) {
			if id := falseSchemaChangeId(prop.PropertyDiff, RequestParameterPropertySchemaBecameFalseId, RequestParameterPropertySchemaBecameNotFalseId); id != "" {
				baseSource, revisionSource := location.SchemaFieldSources(operationsSources, p.OpInfo.Operations, prop.PropertyDiff, "type")
				result = append(result, prop.NewChange(
					id,
					[]any{prop.FullName(), p.Location, p.ParamName},
					"",
				).WithSources(baseSource, revisionSource))
			}
		})
	})

	return result
}

func ResponseHeaderSchemaBecameFalseCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseHeaders(diffReport, operationsSources, config, func(h diffwalk.HeaderInfo) {
		if h.HeaderDiff.SchemaDiff == nil {
			return
		}
		if id := falseSchemaChangeId(h.HeaderDiff.SchemaDiff, ResponseHeaderSchemaBecameFalseId, ResponseHeaderSchemaBecameNotFalseId); id != "" {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, h.OpInfo.Operations, h.HeaderDiff.SchemaDiff, "type")
			result = append(result, h.NewChange(
				id,
				[]any{h.HeaderName, h.ResponseStatus},
				"",
			).WithSources(baseSource, revisionSource))
		}
	})

	return result
}
