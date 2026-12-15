package validate

import (
	"fmt"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/formatters"
)

// ReadOnlyOnlyInRequestsID flags a readOnly property whose schema is
// reachable only from request bodies and parameters. A readOnly property
// never appears in a request, so in a schema no response uses it declares a
// property that can never appear anywhere: either the flag or the schema's
// usage is wrong. WriteOnlyOnlyInResponsesID is the mirror for writeOnly
// properties in schemas no request uses. Valid OpenAPI, oasdiff-native
// SHOULD-level lints; the flags also drive the changelog's read-only and
// write-only verdicts, so a wrong flag silently mutes breaking-change
// detection for the property.
const (
	ReadOnlyOnlyInRequestsID   = "read-only-property-only-in-requests"
	WriteOnlyOnlyInResponsesID = "write-only-property-only-in-responses"
)

// RequiredReadOnlyInRequestID and RequiredWriteOnlyInResponseID flag
// contradictory uses of required and a mutability annotation in OpenAPI 3.1
// and later, where required applies in both directions.
const (
	RequiredReadOnlyInRequestID   = "required-read-only-property-in-request"
	RequiredWriteOnlyInResponseID = "required-write-only-property-in-response"
)

// lintMutabilityReachability reports, at WARN, every readOnly property
// reachable only from the request side and every writeOnly property
// reachable only from the response side. For OpenAPI 3.1 and later it also
// reports when a parent schema requires a flagged property on the side where
// it would normally be absent. Reachability is computed from the operations
// (including webhooks and callbacks) by schema identity, which resolved $refs share.
func lintMutabilityReachability(spec *openapi3.T, source string) formatters.Findings {
	requestReachable := map[*openapi3.Schema]bool{}
	responseReachable := map[*openapi3.Schema]bool{}
	marked := map[*openapi3.PathItem]bool{}

	if spec.Paths != nil {
		for _, pathItem := range spec.Paths.Map() {
			markPathItem(pathItem, marked, requestReachable, responseReachable)
		}
	}
	for _, pathItem := range spec.Webhooks {
		markPathItem(pathItem, marked, requestReachable, responseReachable)
	}

	var findings formatters.Findings
	checkRequired := spec.IsOpenAPI31OrLater()
	_ = spec.WalkSchemas(func(jsonPointer string, ref *openapi3.SchemaRef) error {
		parent := ref.Value
		for name, prop := range parent.Properties {
			p := prop.Value
			if p == nil {
				continue
			}
			if p.ReadOnly && requestReachable[p] && !responseReachable[p] {
				findings = append(findings, newMutabilityReachabilityFinding(
					ReadOnlyOnlyInRequestsID,
					fmt.Sprintf("readOnly property %q is only reachable from the request side, where a readOnly property never appears; either the flag or the schema's usage is wrong", name),
					jsonPointer+"/properties/"+name, name, p, "readOnly", source))
				continue
			}
			if p.WriteOnly && responseReachable[p] && !requestReachable[p] {
				findings = append(findings, newMutabilityReachabilityFinding(
					WriteOnlyOnlyInResponsesID,
					fmt.Sprintf("writeOnly property %q is only reachable from the response side, where a writeOnly property never appears; either the flag or the schema's usage is wrong", name),
					jsonPointer+"/properties/"+name, name, p, "writeOnly", source))
				continue
			}
			readOnlyInRequest := p.ReadOnly && requestReachable[parent]
			writeOnlyInResponse := p.WriteOnly && responseReachable[parent]
			if !checkRequired || (!readOnlyInRequest && !writeOnlyInResponse) || !slices.Contains(parent.Required, name) {
				continue
			}
			if readOnlyInRequest {
				findings = append(findings, newMutabilityReachabilityFinding(
					RequiredReadOnlyInRequestID,
					fmt.Sprintf("readOnly property %q is required in a request. Use separate request and response schemas or remove the property from required", name),
					jsonPointer+"/properties/"+name, name, p, "readOnly", source))
			}
			if writeOnlyInResponse {
				findings = append(findings, newMutabilityReachabilityFinding(
					RequiredWriteOnlyInResponseID,
					fmt.Sprintf("writeOnly property %q is required in a response. Use separate request and response schemas or remove the property from required", name),
					jsonPointer+"/properties/"+name, name, p, "writeOnly", source))
			}
		}
		return nil
	})
	return findings
}

// markPathItem marks the schemas the path item reaches. marked records the
// path items already marked, since an operation's callback can hold the path
// item the callback was reached from.
func markPathItem(pathItem *openapi3.PathItem, marked map[*openapi3.PathItem]bool, request, response map[*openapi3.Schema]bool) {
	if pathItem == nil || marked[pathItem] {
		return
	}
	marked[pathItem] = true

	for _, param := range pathItem.Parameters {
		markParameter(param, request)
	}
	for _, op := range pathItem.Operations() {
		markOperation(op, marked, request, response)
	}
}

func markOperation(op *openapi3.Operation, marked map[*openapi3.PathItem]bool, request, response map[*openapi3.Schema]bool) {
	if op == nil {
		return
	}
	for _, param := range op.Parameters {
		markParameter(param, request)
	}
	if op.RequestBody != nil && op.RequestBody.Value != nil {
		markContent(op.RequestBody.Value.Content, request)
	}
	if op.Responses != nil {
		for _, resp := range op.Responses.Map() {
			if resp == nil || resp.Value == nil {
				continue
			}
			markContent(resp.Value.Content, response)
			for _, header := range resp.Value.Headers {
				if header == nil || header.Value == nil {
					continue
				}
				markSchema(header.Value.Schema, response)
				markContent(header.Value.Content, response)
			}
		}
	}
	for _, callback := range op.Callbacks {
		if callback == nil || callback.Value == nil {
			continue
		}
		for _, pathItem := range callback.Value.Map() {
			markPathItem(pathItem, marked, request, response)
		}
	}
}

func markParameter(param *openapi3.ParameterRef, request map[*openapi3.Schema]bool) {
	if param == nil || param.Value == nil {
		return
	}
	markSchema(param.Value.Schema, request)
	markContent(param.Value.Content, request)
}

func markContent(content openapi3.Content, set map[*openapi3.Schema]bool) {
	for _, mediaType := range content {
		if mediaType == nil {
			continue
		}
		markSchema(mediaType.Schema, set)
	}
}

// markSchema marks the schema and every sub-schema reachable from it. The
// set doubles as the cycle guard: a marked schema's subtree is already
// marked.
func markSchema(ref *openapi3.SchemaRef, set map[*openapi3.Schema]bool) {
	if ref == nil || ref.Value == nil || set[ref.Value] {
		return
	}
	s := ref.Value
	set[s] = true

	for _, prop := range s.Properties {
		markSchema(prop, set)
	}
	for _, sub := range s.AllOf {
		markSchema(sub, set)
	}
	for _, sub := range s.AnyOf {
		markSchema(sub, set)
	}
	for _, sub := range s.OneOf {
		markSchema(sub, set)
	}
	for _, sub := range s.PrefixItems {
		markSchema(sub, set)
	}
	for _, sub := range s.PatternProperties {
		markSchema(sub, set)
	}
	for _, sub := range s.DependentSchemas {
		markSchema(sub, set)
	}
	markSchema(s.Items, set)
	markSchema(s.Not, set)
	markSchema(s.Contains, set)
	markSchema(s.PropertyNames, set)
	markSchema(s.If, set)
	markSchema(s.Then, set)
	markSchema(s.Else, set)
	markSchema(s.ContentSchema, set)
	markSchema(s.AdditionalProperties.Schema, set)
	markSchema(s.UnevaluatedItems.Schema, set)
	markSchema(s.UnevaluatedProperties.Schema, set)
}

func newMutabilityReachabilityFinding(id, text, section, name string, prop *openapi3.Schema, field, source string) formatters.Finding {
	line, column := schemaFieldLocation(prop, field)
	f := formatters.Finding{
		Id:      id,
		Text:    text,
		Level:   RuleLevel(id),
		Section: section,
		Source: formatters.Source{
			File:   source,
			Line:   line,
			Column: column,
		},
	}
	f.Fingerprint = checker.ComputeFingerprint(f.Id, "", section, []any{name})
	return f
}
