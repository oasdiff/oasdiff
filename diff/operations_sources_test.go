package diff_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/load"
	"github.com/stretchr/testify/require"
)

// The operations of a webhook have a source, as those of a path have.
func TestOperationsSources_Webhook(t *testing.T) {
	spec := func(scheme string) *load.SpecInfo {
		s, err := load.NewSpecInfo(openapi3.NewLoader(), load.NewSource("../data/checker/parameter_positions.yaml"))
		require.NoError(t, err)
		// a difference, so that there is a diff
		s.Spec.Security = openapi3.SecurityRequirements{{scheme: {}}}
		return s
	}
	base, revision := spec("basic"), spec("bearer")
	_, operationsSources, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), base, revision)
	require.NoError(t, err)
	require.Equal(t, base.Source, operationsSources.Source(base.Spec.Webhooks["newPet"].Post))
	require.Equal(t, revision.Source, operationsSources.Source(revision.Spec.Webhooks["newPet"].Post))
}
