package checker_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// no changes when paths diff is nil
func TestRequestPropertyTypeChangedNoPathsDiff(t *testing.T) {
	config := &checker.Config{}
	d := &diff.Diff{}
	osm := diff.OperationsSourcesMap{}

	errs := checker.RequestPropertyTypeChangedCheck(d, osm, config)
	require.Len(t, errs, 0)
}

// no changes when operations diff is nil
func TestRequestPropertyTypeChangedNoOperationsDiff(t *testing.T) {
	config := &checker.Config{}
	d := &diff.Diff{
		PathsDiff: &diff.PathsDiff{
			Modified: diff.ModifiedPaths{
				"/test": &diff.PathDiff{},
			},
		},
	}
	osm := diff.OperationsSourcesMap{}

	errs := checker.RequestPropertyTypeChangedCheck(d, osm, config)
	require.Len(t, errs, 0)
}

// no changes when request body diff is nil
func TestRequestPropertyTypeChangedNoRequestBodyDiff(t *testing.T) {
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

	errs := checker.RequestPropertyTypeChangedCheck(d, osm, config)
	require.Len(t, errs, 0)
}

// no changes when schema diff is nil
func TestRequestPropertyTypeChangedNoSchemaDiff(t *testing.T) {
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

	errs := checker.RequestPropertyTypeChangedCheck(d, osm, config)
	require.Len(t, errs, 0)
}
