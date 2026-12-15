package diffwalk_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/model"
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

	config := model.NewConfig(nil, nil)
	for name, diffReport := range diffs {
		t.Run(name, func(t *testing.T) {
			called := func() { require.Fail(t, "the walker found something to report") }

			diffwalk.WalkModifiedRequestBodySchemas(diffReport, nil, config, func(diffwalk.MediaTypeInfo) { called() })
			diffwalk.WalkModifiedResponseSchemas(diffReport, nil, config, func(diffwalk.MediaTypeInfo) { called() })
			diffwalk.WalkModifiedResponseHeaders(diffReport, nil, config, func(diffwalk.HeaderInfo) { called() })
			diffwalk.WalkModifiedParameters(diffReport, nil, config, func(diffwalk.ParamInfo) { called() })
			diffwalk.WalkOperationsParameters(diffReport, nil, config, func(diffwalk.OperationParams) { called() })
		})
	}
}
