package checker_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/load"
	"github.com/stretchr/testify/require"
)

// The five ways an operation changes.
const (
	addedWithItem   = "added with its path item"
	addedToItem     = "added to a path item"
	modified        = "modified"
	removedFromItem = "removed from a path item"
	removedWithItem = "removed with its path item"
)

// An operation changes in one of five ways, in a path or in a webhook, and
// has a stability level that is in scope, below the threshold or invalid.
// TestStabilityScope goes over every combination, under the default threshold
// and under the lowest one, and requires the same answer in each: what is
// reported for the operation depends on its level and the threshold alone,
// not on how it changed or where it is.
func TestStabilityScope(t *testing.T) {
	// the change that each way gives, in a path and in a webhook
	changes := []struct {
		how       string
		pathId    string
		webhookId string
	}{
		{addedWithItem, checker.EndpointAddedId, checker.WebhookAddedId},
		{addedToItem, checker.EndpointAddedId, checker.EndpointAddedId},
		{modified, checker.RequestParameterBecomeRequiredId, checker.RequestParameterBecomeRequiredId},
		{removedFromItem, checker.APIRemovedWithoutDeprecationId, checker.APIRemovedWithoutDeprecationId},
		{removedWithItem, checker.APIPathRemovedWithoutDeprecationId, checker.WebhookRemovedId},
	}

	levels := []struct {
		name    string
		level   any // the value of x-stability-level, or nil for none
		invalid bool
	}{
		{"no level", nil, false},
		{"stable", checker.StabilityStable, false},
		{"draft", checker.StabilityDraft, false},
		{"invalid", "experimental", true},
	}

	for _, webhook := range []bool{false, true} {
		for _, change := range changes {
			for _, level := range levels {
				for _, threshold := range []string{checker.StabilityBeta, checker.StabilityDraft} {
					where, id := "path", change.pathId
					if webhook {
						where, id = "webhook", change.webhookId
					}

					t.Run(where+"/"+change.how+"/"+level.name+"/threshold "+threshold, func(t *testing.T) {
						found := stabilityScopeChanges(t, change.how, webhook, level.level, threshold)

						want := map[string]int{}
						// An added operation is reported at any level: it is not
						// reported again when it reaches the threshold, so leaving
						// it out here would keep it out of every changelog.
						added := change.how == addedWithItem || change.how == addedToItem
						inScope := level.level != checker.StabilityDraft || threshold == checker.StabilityDraft
						if inScope || added {
							want[id] = 1
						}
						if level.invalid {
							want[checker.APIInvalidStabilityLevelId] = 1
							if change.how == modified {
								want[checker.APIInvalidStabilityLevelId] = 2 // the base and the revision
							}
						}
						require.Equal(t, want, found)
					})
				}
			}
		}
	}
}

// stabilityScopeChanges returns how many changes of each id are reported for
// an operation with the given stability level that changes in the given way,
// in a path or in a webhook, under the given threshold.
func stabilityScopeChanges(t *testing.T, how string, webhook bool, level any, threshold string) map[string]int {
	t.Helper()

	operation := func(required bool) *openapi3.Operation {
		result := &openapi3.Operation{
			Parameters: openapi3.Parameters{{Value: &openapi3.Parameter{Name: "id", In: "query", Required: required}}},
			Responses:  openapi3.NewResponses(),
		}
		if level != nil {
			result.Extensions = map[string]any{"x-stability-level": level}
		}
		return result
	}
	other := func() *openapi3.Operation { return &openapi3.Operation{Responses: openapi3.NewResponses()} }

	var base, revision *openapi3.PathItem
	switch how {
	case addedWithItem:
		revision = &openapi3.PathItem{Post: operation(false)}
	case addedToItem:
		base = &openapi3.PathItem{Get: other()}
		revision = &openapi3.PathItem{Get: other(), Post: operation(false)}
	case modified:
		base = &openapi3.PathItem{Post: operation(false)}
		revision = &openapi3.PathItem{Post: operation(true)}
	case removedFromItem:
		base = &openapi3.PathItem{Get: other(), Post: operation(false)}
		revision = &openapi3.PathItem{Get: other()}
	case removedWithItem:
		base = &openapi3.PathItem{Post: operation(false)}
	}

	diffReport, operationsSources, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(),
		stabilityScopeSpec(base, webhook), stabilityScopeSpec(revision, webhook))
	require.NoError(t, err)

	config := allChecksConfig(checker.WithStabilityLevel(threshold))
	result := map[string]int{}
	for _, change := range checker.CheckBackwardCompatibilityUntilLevel(config, diffReport, operationsSources, checker.INFO) {
		result[change.GetId()]++
	}
	return result
}

// stabilityScopeSpec returns a spec with one path item, as a path or as a
// webhook, or with none.
func stabilityScopeSpec(pathItem *openapi3.PathItem, webhook bool) *load.SpecInfo {
	spec := &openapi3.T{OpenAPI: "3.1.0", Info: &openapi3.Info{}, Paths: openapi3.NewPaths()}
	switch {
	case pathItem == nil:
	case webhook:
		spec.Webhooks = map[string]*openapi3.PathItem{"orderUpdated": pathItem}
	default:
		spec.Paths.Set("/orders", pathItem)
	}
	return &load.SpecInfo{Spec: spec}
}
