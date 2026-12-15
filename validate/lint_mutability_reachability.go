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
	requestReachable := schemaReachability{}
	responseReachable := schemaReachability{}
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
			if p.ReadOnly && requestReachable[p] != 0 && responseReachable[p] == 0 {
				findings = append(findings, newMutabilityReachabilityFinding(
					ReadOnlyOnlyInRequestsID,
					fmt.Sprintf("readOnly property %q is only reachable from the request side, where a readOnly property never appears; either the flag or the schema's usage is wrong", name),
					jsonPointer+"/properties/"+name, name, p, "readOnly", source))
				continue
			}
			if p.WriteOnly && responseReachable[p] != 0 && requestReachable[p] == 0 {
				findings = append(findings, newMutabilityReachabilityFinding(
					WriteOnlyOnlyInResponsesID,
					fmt.Sprintf("writeOnly property %q is only reachable from the response side, where a writeOnly property never appears; either the flag or the schema's usage is wrong", name),
					jsonPointer+"/properties/"+name, name, p, "writeOnly", source))
				continue
			}
			readOnlyInRequest := p.ReadOnly && requestReachable[parent] == schemaApplied
			writeOnlyInResponse := p.WriteOnly && responseReachable[parent] == schemaApplied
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
func markPathItem(pathItem *openapi3.PathItem, marked map[*openapi3.PathItem]bool, request, response schemaReachability) {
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

func markOperation(op *openapi3.Operation, marked map[*openapi3.PathItem]bool, request, response schemaReachability) {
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

func markParameter(param *openapi3.ParameterRef, request schemaReachability) {
	if param == nil || param.Value == nil {
		return
	}
	markSchema(param.Value.Schema, request)
	markContent(param.Value.Content, request)
}

func markContent(content openapi3.Content, set schemaReachability) {
	for _, mediaType := range content {
		if mediaType == nil {
			continue
		}
		markSchema(mediaType.Schema, set)
	}
}

// A schema under not or if is reachable for the one-sided warnings, but
// testing it does not impose its required properties on the instance.
type schemaUsage uint8

const (
	schemaPredicate schemaUsage = iota + 1
	schemaApplied
)

type schemaReachability map[*openapi3.Schema]schemaUsage

func markSchema(ref *openapi3.SchemaRef, set schemaReachability) {
	set.mark(ref, schemaApplied)
}

func (set schemaReachability) mark(ref *openapi3.SchemaRef, usage schemaUsage) {
	// Revisit a predicate if another path applies the schema directly.
	if ref == nil || ref.Value == nil || set[ref.Value] >= usage {
		return
	}
	s := ref.Value
	set[s] = usage
	mark := func(child *openapi3.SchemaRef) { set.mark(child, usage) }

	for _, prop := range s.Properties {
		mark(prop)
	}
	for _, sub := range s.AllOf {
		mark(sub)
	}
	for _, sub := range s.AnyOf {
		mark(sub)
	}
	for _, sub := range s.OneOf {
		mark(sub)
	}
	for _, sub := range s.PrefixItems {
		mark(sub)
	}
	for _, sub := range s.PatternProperties {
		mark(sub)
	}
	for _, sub := range s.DependentSchemas {
		mark(sub)
	}
	mark(s.Items)
	set.mark(s.Not, schemaPredicate)
	mark(s.Contains)
	mark(s.PropertyNames)
	set.mark(s.If, schemaPredicate)
	mark(s.Then)
	mark(s.Else)
	mark(s.ContentSchema)
	mark(s.AdditionalProperties.Schema)
	mark(s.UnevaluatedItems.Schema)
	mark(s.UnevaluatedProperties.Schema)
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
