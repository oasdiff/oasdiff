package checker

import (
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

// Core logic functions for ListOfTypes checking that can be reused by both full checkers and suppression functions

// checkPropertyListOfTypesChange checks if a property change involves list-of-types patterns and returns breaking changes
func checkPropertyListOfTypesChange(opInfo diffwalk.OpInfo, p diffwalk.MediaTypePropertyInfo, responseStatus string, isRequest bool) Changes {

	propertyDiff, mediaType := p.PropertyDiff, p.MediaType

	result := make(Changes, 0)

	if propertyDiff.ListOfTypesDiff.Empty() {
		return result
	}

	listDiff := propertyDiff.ListOfTypesDiff

	// Determine breaking changes based on variance rules
	var messageId string
	var args []any

	if isRequest {
		// Request properties are contravariant: adding types = non-breaking, removing types = breaking
		if len(listDiff.Deleted) > 0 {
			messageId = RequestPropertyListOfTypesNarrowedId
			args = []any{p.FullName(), joinTypes(listDiff.Deleted), mediaType}
		} else {
			messageId = RequestPropertyListOfTypesWidenedId
			args = []any{p.FullName(), joinTypes(listDiff.Added), mediaType}
		}
	} else {
		// Response properties are covariant: adding types = breaking, removing types = non-breaking
		if len(listDiff.Added) > 0 {
			messageId = ResponsePropertyListOfTypesWidenedId
			args = []any{p.FullName(), joinTypes(listDiff.Added), mediaType, responseStatus}
		} else {
			messageId = ResponsePropertyListOfTypesNarrowedId
			args = []any{p.FullName(), joinTypes(listDiff.Deleted), mediaType, responseStatus}
		}
	}

	baseSource, revisionSource := location.SchemaFieldSources(opInfo.OperationsSources, opInfo.Operations, propertyDiff, "type")
	result = append(result, opInfo.NewApiChange(
		messageId,
		args,
		"",
	).WithSchema(p.SchemaDiff, propertyDiff, p.FullName()).WithAdjustments(diffwalk.PropertyAdjustments(p.Property, nil)).WithSources(baseSource, revisionSource))

	return result
}

// checkBodyListOfTypesChange checks if a request/response body change involves list-of-types patterns and returns breaking changes
func checkBodyListOfTypesChange(opInfo diffwalk.OpInfo, schemaDiff *diff.SchemaDiff, mediaType string, responseStatus string,
	isRequest bool) Changes {

	result := make(Changes, 0)

	if schemaDiff.ListOfTypesDiff.Empty() {
		return result
	}

	listDiff := schemaDiff.ListOfTypesDiff

	// Determine breaking changes based on variance rules
	var messageId string
	var args []any

	if isRequest {
		// Request bodies are contravariant: adding types = non-breaking, removing types = breaking
		if len(listDiff.Deleted) > 0 {
			messageId = RequestBodyListOfTypesNarrowedId
			args = []any{joinTypes(listDiff.Deleted), mediaType}
		} else {
			messageId = RequestBodyListOfTypesWidenedId
			args = []any{joinTypes(listDiff.Added), mediaType}
		}
	} else {
		// Response bodies are covariant: adding types = breaking, removing types = non-breaking
		if len(listDiff.Added) > 0 {
			messageId = ResponseBodyListOfTypesWidenedId
			args = []any{joinTypes(listDiff.Added), mediaType, responseStatus}
		} else {
			messageId = ResponseBodyListOfTypesNarrowedId
			args = []any{joinTypes(listDiff.Deleted), mediaType, responseStatus}
		}
	}

	baseSource, revisionSource := location.SchemaFieldSources(opInfo.OperationsSources, opInfo.Operations, schemaDiff, "type")
	result = append(result, opInfo.NewApiChange(
		messageId,
		args,
		"",
	).WithSchema(schemaDiff, schemaDiff, "").WithSources(baseSource, revisionSource))

	return result
}

// checkParameterListOfTypesChange checks if a parameter change involves list-of-types patterns and returns breaking changes
func checkParameterListOfTypesChange(p diffwalk.ParamInfo, param *openapi3.Parameter) Changes {

	paramDiff := p.ParamDiff

	result := make(Changes, 0)

	if paramDiff == nil || paramDiff.SchemaDiff == nil || paramDiff.SchemaDiff.ListOfTypesDiff.Empty() {
		return result
	}

	listDiff := paramDiff.SchemaDiff.ListOfTypesDiff

	// Parameters are contravariant: adding types = non-breaking, removing types = breaking
	var messageId string
	var args []any

	if len(listDiff.Deleted) > 0 {
		messageId = RequestParameterListOfTypesNarrowedId
		args = []any{param.In, param.Name, joinTypes(listDiff.Deleted)}
	} else {
		messageId = RequestParameterListOfTypesWidenedId
		args = []any{param.In, param.Name, joinTypes(listDiff.Added)}
	}

	baseSource, revisionSource := location.SchemaFieldSources(p.OpInfo.OperationsSources, p.OpInfo.Operations, paramDiff.SchemaDiff, "type")
	result = append(result, p.NewChange(
		messageId,
		args,
		"",
	).WithSources(baseSource, revisionSource))

	return result
}

// checkParameterPropertyListOfTypesChange checks if a parameter property change involves list-of-types patterns and returns breaking changes
func checkParameterPropertyListOfTypesChange(prop diffwalk.ParamPropertyInfo, param *openapi3.Parameter) Changes {

	propertyDiff := prop.PropertyDiff

	result := make(Changes, 0)

	if propertyDiff.ListOfTypesDiff.Empty() {
		return result
	}

	listDiff := propertyDiff.ListOfTypesDiff

	// Parameter properties are contravariant: adding types = non-breaking, removing types = breaking
	var messageId string
	var args []any

	if len(listDiff.Deleted) > 0 {
		messageId = RequestParameterPropertyListOfTypesNarrowedId
		args = []any{prop.FullName(), param.In, param.Name, joinTypes(listDiff.Deleted)}
	} else {
		messageId = RequestParameterPropertyListOfTypesWidenedId
		args = []any{prop.FullName(), param.In, param.Name, joinTypes(listDiff.Added)}
	}

	baseSource, revisionSource := location.SchemaFieldSources(prop.OpInfo.OperationsSources, prop.OpInfo.Operations, propertyDiff, "type")
	result = append(result, prop.NewChange(
		messageId,
		args,
		"",
	).WithSources(baseSource, revisionSource))

	return result
}

// Helper function to join types for display in messages
func joinTypes(types []string) string {
	if len(types) == 0 {
		return ""
	}
	if len(types) == 1 {
		return types[0]
	}

	var result strings.Builder
	for i, t := range types {
		if i > 0 {
			if i == len(types)-1 {
				result.WriteString(" and ")
			} else {
				result.WriteString(", ")
			}
		}
		result.WriteString(t)
	}
	return result.String()
}
