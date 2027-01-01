package checker_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/load"
	"github.com/stretchr/testify/require"
)

func TestResponsePropertyOneOfDescriptionOnlyChange(t *testing.T) {
	s1, err := load.NewSpecInfo(openapi3.NewLoader(), load.NewSource("../data/x-of/inline-description-change-base.yaml"), load.WithFlattenAllOf())
	require.NoError(t, err)
	s2, err := load.NewSpecInfo(openapi3.NewLoader(), load.NewSource("../data/x-of/inline-description-change-revision.yaml"), load.WithFlattenAllOf())
	require.NoError(t, err)

	d, err := diff.Get(diff.NewConfig(), s1.Spec, s2.Spec)
	require.NoError(t, err)
	changes := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.ResponsePropertyOneOfUpdated), d, checker.INFO)

	require.Empty(t, changes)
}
