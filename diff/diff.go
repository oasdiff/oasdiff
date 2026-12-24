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
	// Set only on a non-empty diff and excluded from output.
	BaseInfo     *openapi3.Info `json:"-" yaml:"-"`
	RevisionInfo *openapi3.Info `json:"-" yaml:"-"`

	// BaseOpenAPI and RevisionOpenAPI are each spec's openapi version, for
	// checkers whose verdict depends on it. Set and excluded like BaseInfo.
	BaseOpenAPI     string `json:"-" yaml:"-"`
	RevisionOpenAPI string `json:"-" yaml:"-"`

	// SecurityContext is the security each operation is subject to, for
	// checkers. Excluded from output. A composed diff can hold it with no
	// change, when operations inherit a changed root list.
	SecurityContext *SecurityContext `json:"-" yaml:"-"`

	// ParametersContext is the parameters each operation takes, its own and
	// its path item's, for checkers. Set and excluded like SecurityContext.
	ParametersContext *ParametersContext `json:"-" yaml:"-"`
}

func newDiff() *Diff {
	return &Diff{}
}

// Empty reports whether no change was found. The context fields, which are
// excluded from output, are not changes.
func (diff *Diff) Empty() bool {
	return diff == nil || *diff == Diff{
		BaseInfo:          diff.BaseInfo,
		RevisionInfo:      diff.RevisionInfo,
		BaseOpenAPI:       diff.BaseOpenAPI,
		RevisionOpenAPI:   diff.RevisionOpenAPI,
		SecurityContext:   diff.SecurityContext,
		ParametersContext: diff.ParametersContext,
	}
}

/*
Get calculates the diff between a pair of OpenAPI objects.
It fails on a spec that declares an endpoint twice, in two paths that differ
only in the names of their path parameters.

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
func GetPathsDiff(config *Config, s1, s2 []*load.SpecInfo) (*Diff, error) {
	base, err := newComposedSpecs(s1, config.IncludePathParams)
	if err != nil {
		return nil, err
	}
	revision, err := newComposedSpecs(s2, config.IncludePathParams)
	if err != nil {
		return nil, err
	}

	state := newState()
	result := newDiff()

	if result.PathsDiff, err = getPathsDiff(config, state, base.paths, revision.paths); err != nil {
		return nil, err
	}

	if result.WebhooksDiff, err = getWebhooksDiff(config, state, base.webhooks, revision.webhooks); err != nil {
		return nil, err
	}

	if result.EndpointsDiff, err = getEndpointsDiff(config, state, base.paths, revision.paths); err != nil {
		return nil, err
	}

	pathItemPairs := matchPaths(config, base.paths, revision.paths).pairs
	webhookPairs := getWebhookPairs(base.webhooks, revision.webhooks)
	specsOf := func(operation1, operation2 *openapi3.Operation) (*openapi3.T, *openapi3.T) {
		return base.specOf[operation1], revision.specOf[operation2]
	}
	pairs := append(getOperationPairs(pathItemPairs, false, specsOf), getOperationPairs(webhookPairs, true, specsOf)...)

	// The root security of a spec is not compared in a composed diff, so an
	// operation that inherits a changed root list is a change that the diff
	// does not show. The diff is then returned with the security context, for
	// the checks to report the operation.
	if result.Empty() && !slices.ContainsFunc(pairs, OperationPair.inheritedSecurityChanged) {
		return nil, nil
	}
	result.SecurityContext = &SecurityContext{Operations: pairs}
	if result.ParametersContext, err = getParametersContext(config, state, pathItemPairs, webhookPairs, specsOf); err != nil {
		return nil, err
	}

	return result, nil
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

func mergedPaths(specs []namedSpec, includePathParams bool) (*openapi3.Paths, specOf, error) {
	pathItems, specOf, err := mergePathItems(specs, false, func(path string) string { return pathKey(path, includePathParams) })
	if err != nil {
		return nil, nil, err
	}
	result := openapi3.NewPaths()
	for path, pathItem := range pathItems {
		result.Set(path, pathItem)
	}
	return result, specOf, nil
}

// mergedWebhooks merges the webhooks of the specs by name, as mergedPaths merges paths.
func mergedWebhooks(specs []namedSpec) (map[string]*openapi3.PathItem, specOf, error) {
	return mergePathItems(specs, true, func(name string) string { return name })
}

// mergePathItems merges the path items of the specs: those of their webhooks, or of their paths.
// Path items whose names have the same keyOf are merged into one, under the first name seen.
// An operation declared in more than one of them is taken from the one with the latest x-since-date.
// It also returns the spec that each operation of the merged path items is declared in.
func mergePathItems(specs []namedSpec, webhook bool, keyOf func(string) string) (map[string]*openapi3.PathItem, specOf, error) {
	result := map[string]*openapi3.PathItem{}
	// Matching each name against result by its key would scan every name
	// added so far, which is quadratic in the number of names.
	byKey := map[string]*openapi3.PathItem{}
	// the declaration that each merged path item is a copy of
	hosts := map[*openapi3.PathItem]declaration{}
	declaredIn := map[*openapi3.Operation]declaration{}
	for _, s := range specs {
		specItems := s.spec.Paths.Map()
		if webhook {
			specItems = s.spec.Webhooks
		}
		// sorted, so a duplicate is reported the same way on every run
		for _, path := range slices.Sorted(maps.Keys(specItems)) {
			pathItem := specItems[path]
			if pathItem == nil {
				return nil, nil, errPathItemNil
			}
			declared := declaration{spec: s, path: path, pathItem: pathItem}

			key := keyOf(path)
			p := byKey[key]
			if p == nil {
				p = copyPathItem(pathItem)
				result[path] = p
				byKey[key] = p
				hosts[p] = declared
				for _, opItem := range pathItem.Operations() {
					declaredIn[opItem] = declared
				}
				continue
			}

			operations := pathItem.Operations()
			for _, op := range slices.Sorted(maps.Keys(operations)) {
				opItem := operations[op]
				oldOperation := p.GetOperation(op)
				if oldOperation == nil {
					p.SetOperation(op, opItem)
					declaredIn[opItem] = declared
					continue
				}

				old := declaredIn[oldOperation]
				oldSince, err := sinceDateFrom(*old.pathItem, *oldOperation)
				if err != nil {
					return nil, nil, invalidSinceDateError(old.spec.name, op, getPathPrefix(webhook)+old.path, err)
				}
				newSince, err := sinceDateFrom(*pathItem, *opItem)
				if err != nil {
					return nil, nil, invalidSinceDateError(s.name, op, getPathPrefix(webhook)+path, err)
				}
				if newSince.After(oldSince) {
					p.SetOperation(op, opItem)
					declaredIn[opItem] = declared
				}

				if newSince == oldSince {
					return nil, nil, &DuplicateEndpointError{Method: op, Path1: old.path, Source1: old.spec.name, Path2: path, Source2: s.name, Webhook: webhook}
				}
			}
		}
	}

	specOf := specOf{}
	for _, merged := range result {
		for _, operation := range adopt(merged, hosts[merged], declaredIn) {
			specOf[operation] = declaredIn[operation].spec.spec
		}
	}
	return result, specOf, nil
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

	// The paths of a spec are matched by endpoint, so paths that are the same
	// endpoint are merged into one, as in a composed comparison.
	base, err := withMergedPaths(config, namedSpec{s1, "base spec"})
	if err != nil {
		return nil, err
	}
	revision, err := withMergedPaths(config, namedSpec{s2, "revision spec"})
	if err != nil {
		return nil, err
	}

	diff, err := getDiffInternal(config, state, base, revision)
	if err != nil {
		return nil, err
	}

	if diff.Empty() {
		return nil, nil
	}

	diff.BaseInfo, diff.RevisionInfo = s1.Info, s2.Info
	diff.BaseOpenAPI, diff.RevisionOpenAPI = s1.OpenAPI, s2.OpenAPI
	// getDiffInternal has filtered the merged paths in place, so the pairs
	// leave out the operations excluded by the path and extension filters.
	pathItemPairs := matchPaths(config, base.Paths, revision.Paths).pairs
	webhookPairs := getWebhookPairs(s1.Webhooks, s2.Webhooks)
	specsOf := func(_, _ *openapi3.Operation) (*openapi3.T, *openapi3.T) {
		return s1, s2
	}
	diff.SecurityContext = &SecurityContext{
		Operations: append(getOperationPairs(pathItemPairs, false, specsOf), getOperationPairs(webhookPairs, true, specsOf)...),
	}
	if diff.ParametersContext, err = getParametersContext(config, state, pathItemPairs, webhookPairs, specsOf); err != nil {
		return nil, err
	}

	return diff, nil
}

// withMergedPaths returns a copy of the spec with its paths merged. It
// fails on a spec that declares an endpoint twice with the same x-since-date.
func withMergedPaths(config *Config, spec namedSpec) (*openapi3.T, error) {
	paths, _, err := mergedPaths([]namedSpec{spec}, config.IncludePathParams)
	if err != nil {
		return nil, err
	}
	if spec.spec.Paths != nil {
		paths.Extensions = spec.spec.Paths.Extensions
		paths.Origin = spec.spec.Paths.Origin
	}
	result := *spec.spec
	result.Paths = paths
	return &result, nil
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
