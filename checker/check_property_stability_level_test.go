package checker_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/stretchr/testify/require"
)

// Nil config returns empty
func TestRequestPropertyStability_NilConfig(t *testing.T) {
	errs := checker.RequestPropertyStabilityUpdatedCheck(nil, nil, nil)
	require.Empty(t, errs)
}

// Nil config returns empty
func TestResponsePropertyStability_NilConfig(t *testing.T) {
	errs := checker.ResponsePropertyStabilityUpdatedCheck(nil, nil, nil)
	require.Empty(t, errs)
}
