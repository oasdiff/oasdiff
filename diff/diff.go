package diff

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"cloud.google.com/go/civil"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/load"
)

const SinceDateExtension = "x-since-date"

var (
	DefaultSinceDate = civil.Date{Year: 2000, Month: 1, Day: 1}
)

// Diff describes the changes between a pair of OpenAPI objects: https://swagger.io/specification/#schema
type Diff struct {
	ExtensionsDiff        *ExtensionsDiff           `json:"extensions,omitempty" yaml:"extensions,omitempty"`
	OpenAPIDiff           *ValueDiff                `json:"openAPI,omitempty" yaml:"openAPI,omitempty"`
	InfoDiff              *InfoDiff                 `json:"info,omitempty" yaml:"info,omitempty"`
	PathsDiff             *PathsDiff                `json:"paths,omitempty" yaml:"paths,omitempty"`
	WebhooksDiff          *WebhooksDiff             `json:"webhooks,omitempty" yaml:"webhooks,omitempty"`
	EndpointsDiff         *EndpointsDiff            `json:"endpoints,omitempty" yaml:"endpoints,omitempty"`
	SecurityDiff          *SecurityRequirementsDiff `json:"security,omitempty" yaml:"security,omitempty"`
	ServersDiff           *ServersDiff              `json:"servers,omitempty" yaml:"servers,omitempty"`
	TagsDiff              *TagsDiff                 `json:"tags,omitempty" yaml:"tags,omitempty"`
	ExternalDocsDiff      *ExternalDocsDiff         `json:"externalDocs,omitempty" yaml:"externalDocs,omitempty"`
	ComponentsDiff        *ComponentsDiff           `json:"components,omitempty" yaml:"components,omitempty"`
	JSONSchemaDialectDiff *ValueDiff                `json:"jsonSchemaDialect,omitempty" yaml:"jsonSchemaDialect,omitempty"`

	// BaseInfo and RevisionInfo are the info object from each spec, carried as
	// context for checkers that judge it against the changes (see the
	// versioning policy in checker). Same Base/Revision convention as
	// PathsDiff, SchemaDiff and the rest.
	//
	// They live here rather than on InfoDiff because InfoDiff is nil exactly
	// when info is unchanged, which is the case the versioning policy cares
	// about most, and making it non-nil would emit "info": {} into every diff
	// whose info did not change.
	//
	// Set only on a non-empty diff, which keeps Empty() (a struct comparison)
	// meaning what it says: a diff carrying nothing else carries no info
	// either. Excluded from output because they are context, not a change.
	BaseInfo     *openapi3.Info `json:"-" yaml:"-"`
	RevisionInfo *openapi3.Info `json:"-" yaml:"-"`

	// BaseOpenAPI and RevisionOpenAPI are each spec's openapi version, for
	// checkers whose verdict depends on it. Set and excluded like BaseInfo.
	BaseOpenAPI     string `json:"-" yaml:"-"`
	RevisionOpenAPI string `json:"-" yaml:"-"`

	// SecurityContext is the security each operation is subject to, for
	// checkers. Set and excluded like BaseInfo. It is nil for GetPathsDiff,
	// which compares paths without their documents' root security.
	SecurityContext *SecurityContext `json:"-" yaml:"-"`

	// ParametersContext is the parameters each operation takes, its own and
	// its path item's, for checkers. Set and excluded like BaseInfo.
	ParametersContext *ParametersContext `json:"-" yaml:"-"`
}

func newDiff() *Diff {
	return &Diff{}
}

// Empty indicates whether a change was found in this element
func (diff *Diff) Empty() bool {
	return diff == nil || *diff == Diff{}
}

/*
Get calculates the diff between a pair of OpenAPI objects.

Note that Get expects OpenAPI References (https://swagger.io/docs/specification/using-ref/) to be resolved.
References are normally resolved automatically when you load the spec.
In other cases you can resolve refs using https://pkg.go.dev/github.com/getkin/kin-openapi/openapi3#Loader.ResolveRefsIn.
*/
func Get(config *Config, s1, s2 *openapi3.T) (*Diff, error) {
	diff, err := getDiff(config, newState(), s1, s2)
	if err != nil {
		return nil, err
	}
	return diff, nil
}

/*
GetWithOperationsSourcesMap calculates the diff between a pair of OpenAPI objects.

Note that GetWithOperationsSourcesMap expects OpenAPI References (https://swagger.io/docs/specification/using-ref/) to be resolved.
References are normally resolved automatically when you load the spec.
In other cases you can resolve refs using https://pkg.go.dev/github.com/getkin/kin-openapi/openapi3#Loader.ResolveRefsIn.
*/
func GetWithOperationsSourcesMap(config *Config, s1, s2 *load.SpecInfo) (*Diff, OperationsSourcesMap, error) {
	diff, err := getDiff(config, newState(), s1.Spec, s2.Spec)
	if err != nil {
		return nil, nil, err
	}

	_, operationsSources1, err := mergedPaths([]*load.SpecInfo{s1}, config.IncludePathParams)
	if err != nil {
		return nil, nil, err
	}
	_, operationsSources2, err := mergedPaths([]*load.SpecInfo{s2}, config.IncludePathParams)
	if err != nil {
		return nil, nil, err
	}

	operationsSources := operationsSources1
	maps.Copy(operationsSources, operationsSources2)

	return diff, operationsSources, nil
}

/*
GetPathsDiff calculates the diff between a pair of slice of OpenAPI objects.
It is helpful when you want to find diff and check for breaking changes for API divided into multiple files.
If there are same paths in different OpenAPI objects, then function uses version of the path with the last x-since-date extension.
The x-since-date extension should be set on path or operations level. Extension set on the operations level overrides the value set on path level.
If such path doesn't have the x-since-date extension, its value is default "2000-01-01"
If there are same paths with the same x-since-date value, then function returns error.
The format of the x-since-date is the RFC3339 full-date format
Webhooks are merged by name in the same way, and compared as in Get.

Note that Get expects OpenAPI References (https://swagger.io/docs/specification/using-ref/) to be resolved.
References are normally resolved automatically when you load the spec.
In other cases you can resolve refs using https://pkg.go.dev/github.com/getkin/kin-openapi/openapi3#Loader.ResolveRefsIn.
*/
func GetPathsDiff(config *Config, s1, s2 []*load.SpecInfo) (*Diff, OperationsSourcesMap, error) {
	state := newState()
	result := newDiff()
	var err error
	paths1, operationsSources1, err := mergedPaths(s1, config.IncludePathParams)
	if err != nil {
		return nil, nil, err
	}
	paths2, operationsSources2, err := mergedPaths(s2, config.IncludePathParams)
	if err != nil {
		return nil, nil, err
	}

	webhooks1, webhooksSources1, err := mergedWebhooks(s1)
	if err != nil {
		return nil, nil, err
	}
	webhooks2, webhooksSources2, err := mergedWebhooks(s2)
	if err != nil {
		return nil, nil, err
	}

	if result.PathsDiff, err = getPathsDiff(config, state, paths1, paths2); err != nil {
		return nil, nil, err
	}

	if result.WebhooksDiff, err = getWebhooksDiff(config, state, webhooks1, webhooks2); err != nil {
		return nil, nil, err
	}

	if result.EndpointsDiff, err = getEndpointsDiff(config, state, paths1, paths2); err != nil {
		return nil, nil, err
	}

	if result.Empty() {
		return nil, nil, nil
	}

	if result.ParametersContext, err = getParametersContext(config, state, matchPaths(config, paths1, paths2).pairs, getWebhookPairs(webhooks1, webhooks2)); err != nil {
		return nil, nil, err
	}

	operationsSources := operationsSources1
	for _, sources := range []OperationsSourcesMap{operationsSources2, webhooksSources1, webhooksSources2} {
		maps.Copy(operationsSources, sources)
	}
	return result, operationsSources, nil
}

// pathKey returns the key under which mergedPaths matches path: the path
// itself, or, when path parameter names are ignored, the path without them.
func pathKey(path string, includePathParams bool) string {
	if includePathParams {
		return path
	}
	normalized, _, _ := normalizeTemplatedPath(path)
	return normalized
}

func mergedPaths(specs []*load.SpecInfo, includePathParams bool) (*openapi3.Paths, OperationsSourcesMap, error) {
	pathItems, operationsSources, err := mergePathItems(specs,
		func(spec *openapi3.T) map[string]*openapi3.PathItem { return spec.Paths.Map() },
		func(path string) string { return pathKey(path, includePathParams) })
	if err != nil {
		return nil, nil, err
	}
	result := openapi3.NewPaths()
	for path, pathItem := range pathItems {
		result.Set(path, pathItem)
	}
	return result, operationsSources, nil
}

// mergedWebhooks merges the webhooks of the specs by name, as mergedPaths merges paths.
func mergedWebhooks(specs []*load.SpecInfo) (map[string]*openapi3.PathItem, OperationsSourcesMap, error) {
	webhooks, operationsSources, err := mergePathItems(specs,
		func(spec *openapi3.T) map[string]*openapi3.PathItem { return spec.Webhooks },
		func(name string) string { return name })
	if duplicate, ok := errors.AsType[*DuplicateEndpointError](err); ok {
		duplicate.Webhook = true
	}
	return webhooks, operationsSources, err
}

// mergePathItems merges the path items that items returns for each spec.
// Path items whose names have the same keyOf are merged into one, under the first name seen.
// An operation declared in more than one of them is taken from the one with the latest x-since-date.
func mergePathItems(specs []*load.SpecInfo, items func(*openapi3.T) map[string]*openapi3.PathItem, keyOf func(string) string) (map[string]*openapi3.PathItem, OperationsSourcesMap, error) {
	result := map[string]*openapi3.PathItem{}
	// Matching each name against result by its key would scan every name
	// added so far, which is quadratic in the number of names.
	byKey := map[string]*openapi3.PathItem{}
	operationsSources := make(OperationsSourcesMap)
	// the path each operation was declared under, to name both sides of a duplicate
	operationPaths := map[*openapi3.Operation]string{}
	for _, s := range specs {
		specItems := items(s.Spec)
		// sorted, so a duplicate is reported the same way on every run
		for _, path := range slices.Sorted(maps.Keys(specItems)) {
			pathItem := specItems[path]

			key := keyOf(path)
			p := byKey[key]
			if p == nil {
				p = copyPathItem(pathItem)
				result[path] = p
				byKey[key] = p
				for _, opItem := range pathItem.Operations() {
					operationsSources[opItem] = s.Source
					operationPaths[opItem] = path
				}
				continue
			}

			operations := pathItem.Operations()
			for _, op := range slices.Sorted(maps.Keys(operations)) {
				opItem := operations[op]
				oldOperation := p.GetOperation(op)
				if oldOperation == nil {
					p.SetOperation(op, opItem)
					operationsSources[opItem] = s.Source
					operationPaths[opItem] = path
					continue
				}

				oldSince, err := sinceDateFrom(*p, *oldOperation)
				if err != nil {
					return nil, nil, invalidSinceDateError(operationsSources[oldOperation].DisplayPath(), op, operationPaths[oldOperation], err)
				}
				newSince, err := sinceDateFrom(*pathItem, *opItem)
				if err != nil {
					return nil, nil, invalidSinceDateError(s.Source.DisplayPath(), op, path, err)
				}
				if newSince.After(oldSince) {
					p.SetOperation(op, opItem)
					operationsSources[opItem] = s.Source
					operationPaths[opItem] = path
				}

				if newSince == oldSince {
					return nil, nil, &DuplicateEndpointError{Method: op, Path1: operationPaths[oldOperation], Source1: operationsSources[oldOperation].DisplayPath(), Path2: path, Source2: s.Source.DisplayPath()}
				}
			}
		}
	}
	return result, operationsSources, nil
}

// copyPathItem returns a shallow copy of the path item.
// It copies the struct rather than listing the fields, so a field kin adds is
// carried over without a change here.
func copyPathItem(pathItem *openapi3.PathItem) *openapi3.PathItem {
	copied := *pathItem
	return &copied
}

func sinceDateFrom(pathItem openapi3.PathItem, operation openapi3.Operation) (civil.Date, error) {
	since, _, err := getSinceDate(pathItem.Extensions)
	if err != nil {
		return DefaultSinceDate, err
	}
	opSince, ok, err := getSinceDate(operation.Extensions)
	if err != nil {
		return DefaultSinceDate, err
	}
	if ok {
		since = opSince
	}
	return since, nil
}

func getSinceDate(extensions map[string]any) (civil.Date, bool, error) {
	value, ok := extensions[SinceDateExtension]
	if !ok {
		return DefaultSinceDate, false, nil
	}
	if raw, ok := value.(json.RawMessage); ok {
		if err := json.Unmarshal(raw, &value); err != nil {
			return civil.Date{}, false, fmt.Errorf("%s is not valid JSON: %w", raw, err)
		}
	}

	since, ok := value.(string)
	if !ok {
		return civil.Date{}, false, fmt.Errorf("%v is not a date in YYYY-MM-DD format", value)
	}
	date, err := civil.ParseDate(since)
	if err != nil {
		return civil.Date{}, false, fmt.Errorf("%q is not a date in YYYY-MM-DD format", since)
	}

	return date, true, nil
}

func getDiff(config *Config, state *state, s1, s2 *openapi3.T) (*Diff, error) {

	if s1 == nil || s2 == nil {
		return nil, errors.New("spec is nil")
	}

	diff, err := getDiffInternal(config, state, s1, s2)
	if err != nil {
		return nil, err
	}

	if diff.Empty() {
		return nil, nil
	}

	diff.BaseInfo, diff.RevisionInfo = s1.Info, s2.Info
	diff.BaseOpenAPI, diff.RevisionOpenAPI = s1.OpenAPI, s2.OpenAPI
	// getDiffInternal has filtered s1.Paths and s2.Paths in place, so the
	// pairs leave out the operations excluded by the path and extension filters.
	pathItemPairs := matchPaths(config, s1.Paths, s2.Paths).pairs
	webhookPairs := getWebhookPairs(s1.Webhooks, s2.Webhooks)
	diff.SecurityContext = &SecurityContext{
		Base:       s1.Security,
		Revision:   s2.Security,
		Operations: append(getOperationPairs(pathItemPairs, false), getOperationPairs(webhookPairs, true)...),
	}
	if diff.ParametersContext, err = getParametersContext(config, state, pathItemPairs, webhookPairs); err != nil {
		return nil, err
	}

	return diff, nil
}

func getDiffInternal(config *Config, state *state, s1, s2 *openapi3.T) (*Diff, error) {

	state.baseComponents, state.revisionComponents = componentNames(s1), componentNames(s2)

	result := newDiff()
	var err error

	result.ExtensionsDiff, err = getExtensionsDiff(config, s1.Extensions, s2.Extensions)
	if err != nil {
		return nil, err
	}
	result.OpenAPIDiff = getValueDiff(s1.OpenAPI, s2.OpenAPI)
	result.InfoDiff, err = getInfoDiff(config, s1.Info, s2.Info)
	if err != nil {
		return nil, err
	}

	if result.PathsDiff, err = getPathsDiff(config, state, s1.Paths, s2.Paths); err != nil {
		return nil, err
	}

	if result.WebhooksDiff, err = getWebhooksDiff(config, state, s1.Webhooks, s2.Webhooks); err != nil {
		return nil, err
	}

	if result.EndpointsDiff, err = getEndpointsDiff(config, state, s1.Paths, s2.Paths); err != nil {
		return nil, err
	}

	result.SecurityDiff = getSecurityRequirementsDiff(&s1.Security, &s2.Security)
	if result.SecurityDiff != nil {
		// Carry the document-root origins so the checker can report the source
		// location of global security changes (the per-operation security diff in
		// method_diff.go leaves these nil and is sourced from its operation).
		result.SecurityDiff.BaseOrigin = s1.Origin
		result.SecurityDiff.RevisionOrigin = s2.Origin
	}
	result.ServersDiff = getServersDiff(config, &s1.Servers, &s2.Servers)
	if !config.IsExcludeTags() {
		result.TagsDiff = getTagsDiff(config, s1.Tags, s2.Tags)
	}
	result.ExternalDocsDiff, err = getExternalDocsDiff(config, s1.ExternalDocs, s2.ExternalDocs)
	if err != nil {
		return nil, err
	}

	result.ComponentsDiff, err = getComponentsDiff(config, state, s1.Components, s2.Components)
	if err != nil {
		return nil, err
	}

	result.JSONSchemaDialectDiff = getValueDiff(s1.JSONSchemaDialect, s2.JSONSchemaDialect)

	return result, nil
}

// GetSummary returns a summary of the changes in the diff
func (diff *Diff) GetSummary() *Summary {

	summary := newSummary()

	if diff.Empty() {
		return summary
	}

	summary.Diff = true

	// swagger
	summary.add(diff.PathsDiff, PathsDetail)
	summary.add(diff.WebhooksDiff, WebhooksDetail)
	summary.add(diff.SecurityDiff, SecurityDetail)
	summary.add(diff.ServersDiff, ServersDetail)
	summary.add(diff.TagsDiff, TagsDetail)

	// components
	if diff.ComponentsDiff != nil {
		summary.add(diff.ComponentsDiff.SchemasDiff, SchemasDetail)
		summary.add(diff.ComponentsDiff.ParametersDiff, ParametersDetail)
		summary.add(diff.ComponentsDiff.HeadersDiff, HeadersDetail)
		summary.add(diff.ComponentsDiff.RequestBodiesDiff, RequestBodiesDetail)
		summary.add(diff.ComponentsDiff.ResponsesDiff, ResponsesDetail)
		summary.add(diff.ComponentsDiff.SecuritySchemesDiff, SecuritySchemesDetail)
		summary.add(diff.ComponentsDiff.ExamplesDiff, ExamplesDetail)
		summary.add(diff.ComponentsDiff.LinksDiff, LinksDetail)
		summary.add(diff.ComponentsDiff.CallbacksDiff, CallbacksDetail)
	}

	// special
	summary.add(diff.EndpointsDiff, EndpointsDetail)
	return summary
}
