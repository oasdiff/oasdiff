package checker_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// no changes when paths diff is nil
func TestRequestPropertyAnyOfNoPathsDiff(t *testing.T) {
	config := &checker.Config{}
	d := &diff.Diff{}
	osm := diff.OperationsSourcesMap{}

	errs := checker.RequestPropertyAnyOfUpdatedCheck(d, osm, config)
	require.Len(t, errs, 0)
}

// no changes when operations diff is nil
func TestRequestPropertyAnyOfNoOperationsDiff(t *testing.T) {
	config := &checker.Config{}
	d := &diff.Diff{
		PathsDiff: &diff.PathsDiff{
			Modified: diff.ModifiedPaths{
				"/test": &diff.PathDiff{},
			},
		},
	}
	osm := diff.OperationsSourcesMap{}

	errs := checker.RequestPropertyAnyOfUpdatedCheck(d, osm, config)
	require.Len(t, errs, 0)
}

// no changes when request body diff is nil
func TestRequestPropertyAnyOfNoRequestBodyDiff(t *testing.T) {
	config := &checker.Config{}
	d := &diff.Diff{
		PathsDiff: &diff.PathsDiff{
			Modified: diff.ModifiedPaths{
				"/test": &diff.PathDiff{
					OperationsDiff: &diff.OperationsDiff{
						Modified: diff.ModifiedOperations{
							"POST": &diff.MethodDiff{},
						},
					},
				},
			},
		},
	}
	osm := diff.OperationsSourcesMap{}

	errs := checker.RequestPropertyAnyOfUpdatedCheck(d, osm, config)
	require.Len(t, errs, 0)
}

// no changes when schema diff is nil
func TestRequestPropertyAnyOfNoSchemaDiff(t *testing.T) {
	config := &checker.Config{}
	d := &diff.Diff{
		PathsDiff: &diff.PathsDiff{
			Modified: diff.ModifiedPaths{
				"/test": &diff.PathDiff{
					OperationsDiff: &diff.OperationsDiff{
						Modified: diff.ModifiedOperations{
							"POST": &diff.MethodDiff{
								RequestBodyDiff: &diff.RequestBodyDiff{
									ContentDiff: &diff.ContentDiff{
										MediaTypeModified: diff.ModifiedMediaTypes{
											"application/json": &diff.MediaTypeDiff{},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	osm := diff.OperationsSourcesMap{}

	errs := checker.RequestPropertyAnyOfUpdatedCheck(d, osm, config)
	require.Len(t, errs, 0)
}

// The same anyOf change in two media types is reported in the same order on
// every run.
func TestRequestBodyAnyOfMultiMediaTypeOrderIsStable(t *testing.T) {
	s1, err := open("../data/checker/request_body_any_of_media_type_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/request_body_any_of_media_type_revision.yaml")
	require.NoError(t, err)

	details := func() []string {
		d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
		require.NoError(t, err)
		var result []string
		for _, change := range checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.RequestPropertyAnyOfUpdatedCheck), d, osm, checker.INFO) {
			result = append(result, change.GetId()+" "+change.(checker.ApiChange).Details)
		}
		return result
	}

	first := details()
	for range 20 {
		require.Equal(t, first, details())
	}
}
