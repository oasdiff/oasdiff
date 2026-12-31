package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/typeformat"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterPropertyTypeChangedId        = "request-parameter-property-type-changed"
	RequestParameterPropertyTypeGeneralizedId    = "request-parameter-property-type-generalized"
	RequestParameterPropertyTypeSpecializedId    = "request-parameter-property-type-specialized"
	RequestParameterPropertyTypeChangedCommentId = "request-parameter-property-type-changed-warn-comment"
)

func RequestParameterPropertyTypeChangedCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, config, func(p diffwalk.ParamInfo) {
		if p.SchemaDiff == nil {
			return
		}

		p.WalkProperties(func(prop diffwalk.ParamPropertyInfo) {
			schemaDiff := prop.PropertyDiff
			typeDiff := schemaDiff.TypeDiff
			formatDiff := schemaDiff.FormatDiff
			if typeDiff.Empty() && formatDiff.Empty() {
				return
			}

			id, comment := checkRequestParameterPropertyTypeChanged(typeDiff, formatDiff, schemaDiff, p.MediaType)
			baseSource, revisionSource := location.SchemaFieldSources(p.OpInfo, schemaDiff, "type")

			result = append(result, prop.NewChange(
				id,
				[]any{p.Location, p.ParamName, typeformat.Dimension(schemaDiff), prop.FullName(), typeformat.Base(schemaDiff), typeformat.Revision(schemaDiff)},
				comment,
			).WithSources(baseSource, revisionSource))
		})
	})
	return result
}

/*
checkRequestParameterPropertyTypeChanged checks the level of the change in the request parameter property type
Explanation:
Objects can be passed in the request parameters, for example, the following calls are equivalent:
PHP style: GET http://localhost:8080/api/tickets?params[id]=123&params[color]=green
JSON: GET http://localhost:8080/api/tickets?params={"id":"123","color":"green"}

The "params" object has two properties: "id" and "color", both with type "string", but note that the "id" values are actually numbers.
Imagine that the OpenAPI type of property "id" was changed from "number" to "string".
In the first example, the change is non-breaking, because the PHP format for numbers and strings is the same: we refer to this as non-strongly-typed.
But in the second example, the change is breaking, because the JSON format requires quotes for strings: we refer to this as strongly-typed.

This is the only request type location that forks three ways
(generalized / specialized / changed-as-a-warning). The other request type
locations resolve strong-vs-non-strong definitively (the body and body
properties from a known media type; a scalar parameter is always a string on
the wire), so a binary generalized/changed verdict is correct there. Only an
object parameter's serialization is unknown here, so when the two verdicts
disagree we can't be sure it's breaking and report a warning. A parameter that
uses content is serialized as a body of its media type is, so it gets the
verdict of one.
*/
func checkRequestParameterPropertyTypeChanged(typeDiff *diff.StringsDiff, formatDiff *diff.ValueDiff, schemaDiff *diff.SchemaDiff, mediaType string) (string, string) {

	if mediaType != "" {
		if typeformat.RequestBreaking(typeDiff, formatDiff, typeformat.StronglyTyped(mediaType), schemaDiff) {
			return RequestParameterPropertyTypeSpecializedId, ""
		}
		return RequestParameterPropertyTypeGeneralizedId, ""
	}

	// since we don't know if the object is strogly-typed or not, we check both
	stronglyTyped := typeformat.Breaking(typeDiff, formatDiff, true, schemaDiff.Revision.Type)
	nonStronglyTyped := typeformat.Breaking(typeDiff, formatDiff, false, schemaDiff.Revision.Type)

	// if strongly-typed and non-strongly-typed don't agree, it's a warning since we can't be sure that it's breaking
	if stronglyTyped != nonStronglyTyped {
		return RequestParameterPropertyTypeChangedId, RequestParameterPropertyTypeChangedCommentId
	}

	// if both are breaking it's an error
	if stronglyTyped {
		return RequestParameterPropertyTypeSpecializedId, ""
	}

	// if neither are breaking it's an informational change
	return RequestParameterPropertyTypeGeneralizedId, ""
}
