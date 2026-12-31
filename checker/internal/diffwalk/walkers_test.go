package diffwalk_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// A diff can stop at any level: a modified path with no modified operation,
// an operation whose body or responses did not change, a media type whose
// schema did not change. Every walker passes over what is not there, so no
// check has to.
func TestWalkersPassOverWhatDidNotChange(t *testing.T) {
	operation := func(methodDiff *diff.MethodDiff) *diff.Diff {
		return &diff.Diff{PathsDiff: &diff.PathsDiff{Modified: diff.ModifiedPaths{
			"/test": &diff.PathDiff{OperationsDiff: &diff.OperationsDiff{Modified: diff.ModifiedOperations{"POST": methodDiff}}},
		}}}
	}
	mediaTypes := &diff.ContentDiff{MediaTypeModified: diff.ModifiedMediaTypes{"application/json": &diff.MediaTypeDiff{}}}

	diffs := map[string]*diff.Diff{
		"no paths diff":                         {},
		"no operations diff":                    {PathsDiff: &diff.PathsDiff{Modified: diff.ModifiedPaths{"/test": &diff.PathDiff{}}}},
		"no body, responses or parameters diff": operation(&diff.MethodDiff{}),
		"no content diff": operation(&diff.MethodDiff{
			RequestBodyDiff: &diff.RequestBodyDiff{},
			ResponsesDiff:   &diff.ResponsesDiff{Modified: diff.ModifiedResponses{"200": &diff.ResponseDiff{}}},
		}),
		"no schema diff": operation(&diff.MethodDiff{
			RequestBodyDiff: &diff.RequestBodyDiff{ContentDiff: mediaTypes},
			ResponsesDiff:   &diff.ResponsesDiff{Modified: diff.ModifiedResponses{"200": &diff.ResponseDiff{ContentDiff: mediaTypes}}},
		}),
	}

	// the diffs that reach a modified operation
	wantOperations := map[string]int{
		"no body, responses or parameters diff": 1,
		"no content diff":                       1,
		"no schema diff":                        1,
	}

	config := model.NewConfig(nil, nil)
	diffs["no diff"] = nil
	for name, diffReport := range diffs {
		t.Run(name, func(t *testing.T) {
			called := func() { require.Fail(t, "the walker found something to report") }

			operations := 0
			diffwalk.WalkModifiedOperations(diffReport, config, func(diffwalk.OpInfo, *diff.MethodDiff) { operations++ })
			require.Equal(t, wantOperations[name], operations)

			diffwalk.WalkRemovedOperations(diffReport, config, func(diffwalk.OpInfo, bool) { called() })
			diffwalk.WalkAddedOperations(diffReport, config, func(diffwalk.OpInfo, bool) { called() })
			diffwalk.WalkModifiedRequestBodySchemas(diffReport, config, func(diffwalk.MediaTypeInfo) { called() })
			diffwalk.WalkModifiedResponseSchemas(diffReport, config, func(diffwalk.MediaTypeInfo) { called() })
			diffwalk.WalkModifiedResponseHeaders(diffReport, config, func(diffwalk.HeaderInfo) { called() })
			diffwalk.WalkModifiedParameters(diffReport, config, func(diffwalk.ParamInfo) { called() })
			diffwalk.WalkOperationsParameters(diffReport, config, func(diffwalk.OperationParams) { called() })
		})
	}
}

// An operation is removed or added with its path, or on a path that both
// specs have. The walkers reach both, with the one side the operation has.
func TestWalkRemovedAndAddedOperations(t *testing.T) {
	operation := func(id string) *openapi3.Operation { return &openapi3.Operation{OperationID: id} }

	base := openapi3.NewPaths(
		openapi3.WithPath("/removed", &openapi3.PathItem{Get: operation("removedWithPath")}),
		openapi3.WithPath("/kept", &openapi3.PathItem{Get: operation("kept"), Delete: operation("removedFromPath")}),
	)
	revision := openapi3.NewPaths(
		openapi3.WithPath("/added", &openapi3.PathItem{Get: operation("addedWithPath")}),
		openapi3.WithPath("/kept", &openapi3.PathItem{Get: operation("kept"), Post: operation("addedToPath")}),
	)
	diffReport := &diff.Diff{PathsDiff: &diff.PathsDiff{
		Added:    []string{"/added"},
		Deleted:  []string{"/removed"},
		Base:     base,
		Revision: revision,
		Modified: diff.ModifiedPaths{"/kept": &diff.PathDiff{
			Base:           base.Value("/kept"),
			Revision:       revision.Value("/kept"),
			OperationsDiff: &diff.OperationsDiff{Added: []string{"POST"}, Deleted: []string{"DELETE"}},
		}},
	}}
	config := model.NewConfig(nil, nil)

	removed := map[string]bool{}
	diffwalk.WalkRemovedOperations(diffReport, config, func(o diffwalk.OpInfo, withPathItem bool) {
		removed[o.Method+" "+o.Path+" "+o.BaseOperation().OperationID] = withPathItem
	})
	require.Equal(t, map[string]bool{
		"GET /removed removedWithPath": true,
		"DELETE /kept removedFromPath": false,
	}, removed)

	added := map[string]bool{}
	diffwalk.WalkAddedOperations(diffReport, config, func(o diffwalk.OpInfo, withPathItem bool) {
		added[o.Method+" "+o.Path+" "+o.RevisionOperation().OperationID] = withPathItem
	})
	require.Equal(t, map[string]bool{
		"GET /added addedWithPath": true,
		"POST /kept addedToPath":   false,
	}, added)
}

// The walkers go over the webhooks as they do over the paths. The OpInfo of a
// webhook's operation says that it is one and has the name of the webhook,
// and a change built from it is printed with the name after "webhook:".
func TestWalkersReachWebhooks(t *testing.T) {
	operation := func(id string) *openapi3.Operation { return &openapi3.Operation{OperationID: id} }
	webhook := &openapi3.PathItem{Post: operation("kept"), Put: operation("added")}
	baseWebhook := &openapi3.PathItem{Post: operation("kept"), Delete: operation("removed")}

	diffReport := &diff.Diff{WebhooksDiff: &diff.WebhooksDiff{Modified: diff.ModifiedWebhooks{
		"orderUpdated": &diff.PathDiff{
			Base:     baseWebhook,
			Revision: webhook,
			OperationsDiff: &diff.OperationsDiff{
				Added:    []string{"PUT"},
				Deleted:  []string{"DELETE"},
				Modified: diff.ModifiedOperations{"POST": &diff.MethodDiff{Base: baseWebhook.Post, Revision: webhook.Post}},
			},
		},
	}}}
	rule := &rules.Rule{Id: "a-rule", Level: rules.INFO}
	config := model.NewConfig(nil, map[string]*rules.Rule{rule.Id: rule})

	var found []string
	visit := func(o diffwalk.OpInfo) {
		require.True(t, o.Webhook)
		require.Equal(t, "orderUpdated", o.Path)
		require.Equal(t, "webhook:orderUpdated", o.NewChange(rule.Id, nil, "").GetPath())
		found = append(found, o.Method)
	}
	diffwalk.WalkModifiedOperations(diffReport, config, func(o diffwalk.OpInfo, _ *diff.MethodDiff) { visit(o) })
	diffwalk.WalkAddedOperations(diffReport, config, func(o diffwalk.OpInfo, withPathItem bool) {
		require.False(t, withPathItem)
		visit(o)
	})
	diffwalk.WalkRemovedOperations(diffReport, config, func(o diffwalk.OpInfo, withPathItem bool) {
		require.False(t, withPathItem)
		visit(o)
	})
	require.Equal(t, []string{"POST", "PUT", "DELETE"}, found)
}

// The content of a parameter must have one entry. A spec that breaks this
// rule still gets the same schema in every check and in every run.
func TestWalkModifiedParametersContentWithTwoEntries(t *testing.T) {
	schemaDiff := &diff.SchemaDiff{}
	diffReport := &diff.Diff{PathsDiff: &diff.PathsDiff{Modified: diff.ModifiedPaths{
		"/test": &diff.PathDiff{OperationsDiff: &diff.OperationsDiff{Modified: diff.ModifiedOperations{"GET": &diff.MethodDiff{
			ParametersDiff: &diff.ParametersDiffByLocation{Modified: diff.ParamDiffByLocation{"query": diff.ParamDiffs{"q": &diff.ParameterDiff{
				ContentDiff: &diff.ContentDiff{MediaTypeModified: diff.ModifiedMediaTypes{
					"text/plain":       &diff.MediaTypeDiff{SchemaDiff: &diff.SchemaDiff{}},
					"application/json": &diff.MediaTypeDiff{SchemaDiff: schemaDiff},
				}},
			}}}},
		}}}},
	}}}

	for range 20 {
		diffwalk.WalkModifiedParameters(diffReport, model.NewConfig(nil, nil), func(p diffwalk.ParamInfo) {
			require.Equal(t, "application/json", p.MediaType)
			require.Same(t, schemaDiff, p.SchemaDiff)
		})
	}
}
