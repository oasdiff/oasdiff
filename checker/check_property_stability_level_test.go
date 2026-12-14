package checker_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// -------------------------------------------------------
// RequestPropertyStabilityUpdatedCheck tests
// -------------------------------------------------------

// Nil config returns empty
func TestRequestPropertyStability_NilConfig(t *testing.T) {
	errs := checker.RequestPropertyStabilityUpdatedCheck(nil, nil, nil)
	require.Empty(t, errs)
}

// Nil diffReport.PathsDiff returns empty
func TestRequestPropertyStability_NilPathsDiff(t *testing.T) {
	config := checker.NewConfig(checker.GetAllChecks())
	config.StabilityLevel = checker.StabilityLevelDraft
	errs := checker.RequestPropertyStabilityUpdatedCheck(&diff.Diff{}, nil, config)
	require.Empty(t, errs)
}

// -------------------------------------------------------
// ResponsePropertyStabilityUpdatedCheck tests
// -------------------------------------------------------

// Nil config returns empty
func TestResponsePropertyStability_NilConfig(t *testing.T) {
	errs := checker.ResponsePropertyStabilityUpdatedCheck(nil, nil, nil)
	require.Empty(t, errs)
}

// Nil diffReport.PathsDiff returns empty
func TestResponsePropertyStability_NilPathsDiff(t *testing.T) {
	config := checker.NewConfig(checker.GetAllChecks())
	config.StabilityLevel = checker.StabilityLevelDraft
	errs := checker.ResponsePropertyStabilityUpdatedCheck(&diff.Diff{}, nil, config)
	require.Empty(t, errs)
}
