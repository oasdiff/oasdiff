package checker

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	// Regular schema
	RequestBodyMediaTypeSchemaAddedId    = "request-body-media-type-schema-added"
	RequestBodyMediaTypeSchemaRemovedId  = "request-body-media-type-schema-removed"
	ResponseBodyMediaTypeSchemaAddedId   = "response-body-media-type-schema-added"
	ResponseBodyMediaTypeSchemaRemovedId = "response-body-media-type-schema-removed"

	// OpenAPI 3.2 itemSchema
	RequestBodyMediaTypeItemSchemaBecameFalseId     = "request-body-media-type-item-schema-became-false"
	RequestBodyMediaTypeItemSchemaAddedId           = "request-body-media-type-item-schema-added"
	RequestBodyMediaTypeItemSchemaRemovedId         = "request-body-media-type-item-schema-removed"
	ResponseBodyMediaTypeItemSchemaBecameFalseId    = "response-body-media-type-item-schema-became-false"
	ResponseBodyMediaTypeItemSchemaAddedId          = "response-body-media-type-item-schema-added"
	ResponseBodyMediaTypeItemSchemaRemovedId        = "response-body-media-type-item-schema-removed"
	ResponseBodyMediaTypeItemSchemaRemovedUntypedId = "response-body-media-type-item-schema-removed-untyped"
)

// MediaTypeSchemaExistenceCheck classifies a schema added to, or removed from, a
// media type that exists on both sides. The per-schema-change checks skip these
// one-sided schema diffs (see modifiedSchemaPresentBothSides), so this
// check is what reports them, by request/response contravariance:
//
//	request body, schema added   -> breaking (ERR): a body that accepted anything
//	                                now requires a specific shape (narrowing)
//	request body, schema removed -> info: the body got more permissive
//	response, schema added       -> info: the response got more specific
//	response, schema removed     -> breaking (ERR): a typed response is no longer
//	                                guaranteed (the output contract loosened)
//
// The OpenAPI 3.2 itemSchema, which types one item of a streamed body, is
// classified the same way and for the same reasons: it constrains what may be
// sent or returned, so adding one narrows and removing one loosens.
//
// Two degenerate schemas escape that classification. One equivalent to the
// empty schema (`{}`, `true`, or annotations only) accepts everything, so its
// arrival or departure leaves the contract unchanged and is not reported. The
// boolean `false` accepts nothing, so its arrival rules out every body or
// every streamed item for that media type.
func MediaTypeSchemaExistenceCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedOperations(diffReport, config, func(opInfo diffwalk.OpInfo, methodDiff *diff.MethodDiff) {
		if methodDiff.RequestBodyDiff != nil && methodDiff.RequestBodyDiff.ContentDiff != nil {
			for mediaType, d := range methodDiff.RequestBodyDiff.ContentDiff.MediaTypeModified {
				baseName := baseMediaTypeName(mediaType, d)
				base := requestMediaType(methodDiff.Base, baseName)
				revision := requestMediaType(methodDiff.Revision, mediaType)
				for _, schema := range []schemaKind{
					{d.SchemaDiff, base.Schema, revision.Schema, RequestBodyMediaTypeSchemaAddedId, RequestBodyMediaTypeSchemaRemovedId, RequestBodySchemaBecameFalseId},
					{d.ItemSchemaDiff, base.ItemSchema, revision.ItemSchema, RequestBodyMediaTypeItemSchemaAddedId, RequestBodyMediaTypeItemSchemaRemovedId, RequestBodyMediaTypeItemSchemaBecameFalseId},
				} {
					id := schema.changeId()
					if id == "" {
						continue
					}
					change := opInfo.NewChange(id, mediaTypeSchemaArgs(id, mediaType, ""), "")
					if schema.diff.SchemaAdded {
						change = change.WithSources(nil, location.RequestBodyMediaTypeSource(methodDiff.Revision, mediaType))
					} else {
						change = change.WithSources(location.RequestBodyMediaTypeSource(methodDiff.Base, baseName), nil)
					}
					result = append(result, change)
				}
			}
		}

		if methodDiff.ResponsesDiff == nil {
			return
		}
		for responseStatus, responseDiff := range methodDiff.ResponsesDiff.Modified {
			if responseDiff.ContentDiff == nil {
				continue
			}
			for mediaType, d := range responseDiff.ContentDiff.MediaTypeModified {
				baseName := baseMediaTypeName(mediaType, d)
				base := responseMediaType(responseDiff.Base, baseName)
				revision := responseMediaType(responseDiff.Revision, mediaType)
				// A whole-body schema says nothing about one streamed item.
				// Keep separate removal ids so either case can be downgraded.
				itemRemovedId := ResponseBodyMediaTypeItemSchemaRemovedId
				if revision.Schema == nil {
					itemRemovedId = ResponseBodyMediaTypeItemSchemaRemovedUntypedId
				}
				for _, schema := range []schemaKind{
					{d.SchemaDiff, base.Schema, revision.Schema, ResponseBodyMediaTypeSchemaAddedId, ResponseBodyMediaTypeSchemaRemovedId, ResponseBodySchemaBecameFalseId},
					{d.ItemSchemaDiff, base.ItemSchema, revision.ItemSchema, ResponseBodyMediaTypeItemSchemaAddedId, itemRemovedId, ResponseBodyMediaTypeItemSchemaBecameFalseId},
				} {
					id := schema.changeId()
					if id == "" {
						continue
					}
					change := opInfo.NewChange(id, mediaTypeSchemaArgs(id, mediaType, responseStatus), "")
					if schema.diff.SchemaAdded {
						change = change.WithSources(nil, location.MediaTypeSource(methodDiff.Revision, responseDiff.Revision, mediaType))
					} else {
						change = change.WithSources(location.MediaTypeSource(methodDiff.Base, responseDiff.Base, baseName), nil)
					}
					result = append(result, change)
				}
			}
		}
	})

	return result
}

// A one-sided SchemaDiff has only the added or deleted flag. Read the
// schema from the corresponding side of the document.
type schemaKind struct {
	diff                        *diff.SchemaDiff
	base, revision              *openapi3.SchemaRef
	addedId, removedId, falseId string
}

func (s schemaKind) changeId() string {
	if s.diff == nil {
		return ""
	}
	if s.diff.SchemaAdded {
		switch classifyOneSidedSchema(s.revision) {
		case oneSidedSchemaNoContract:
			return ""
		case oneSidedSchemaFalse:
			return s.falseId
		}
		return s.addedId
	}
	if s.diff.SchemaDeleted && classifyOneSidedSchema(s.base) != oneSidedSchemaNoContract {
		return s.removedId
	}
	return ""
}

// Modified media types are keyed by their revision name.
func baseMediaTypeName(name string, d *diff.MediaTypeDiff) string {
	if d.NameDiff == nil {
		return name
	}
	return d.NameDiff.NameDiff.From.(string)
}

func requestMediaType(op *openapi3.Operation, name string) *openapi3.MediaType {
	if op != nil && op.RequestBody != nil && op.RequestBody.Value != nil {
		if mt := op.RequestBody.Value.Content[name]; mt != nil {
			return mt
		}
	}
	return &openapi3.MediaType{}
}

func responseMediaType(response *openapi3.Response, name string) *openapi3.MediaType {
	if response != nil {
		if mt := response.Content[name]; mt != nil {
			return mt
		}
	}
	return &openapi3.MediaType{}
}

// oneSidedSchemaKind classifies the schema on the side that appeared or
// disappeared: `false` accepts nothing, so its arrival withdraws the media
// type's payload rather than constraining it; a schema equivalent to the
// empty schema (`{}`, `true`, or annotations only) accepts everything, so
// its arrival or departure leaves the contract unchanged.
type oneSidedSchemaKind int

const (
	oneSidedSchemaRegular oneSidedSchemaKind = iota
	oneSidedSchemaFalse
	oneSidedSchemaNoContract
)

func classifyOneSidedSchema(ref *openapi3.SchemaRef) oneSidedSchemaKind {
	if ref == nil || ref.Value == nil {
		return oneSidedSchemaRegular
	}
	if isFalseSchemaRef(ref) {
		return oneSidedSchemaFalse
	}
	if diff.SchemaRefsValidationEquivalent(diff.NewConfig(),
		&openapi3.SchemaRef{Value: &openapi3.Schema{}},
		&openapi3.SchemaRef{Value: ref.Value}) {
		return oneSidedSchemaNoContract
	}
	return oneSidedSchemaRegular
}

// mediaTypeSchemaArgs builds the message arguments for the id that won the
// classification. Only the whole-body schema-became-false ids take none.
func mediaTypeSchemaArgs(id, mediaType, responseStatus string) []any {
	switch id {
	case RequestBodySchemaBecameFalseId, ResponseBodySchemaBecameFalseId:
		return nil
	}
	if responseStatus == "" {
		return []any{mediaType}
	}
	return []any{mediaType, responseStatus}
}
