package diff_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/load"
	"github.com/stretchr/testify/require"
)

func TestSecurityContext(t *testing.T) {
	base := loadSpec(t, getSecurityFile("none"))
	revision := loadSpec(t, getSecurityFile("global_api_key"))

	d, err := diff.Get(diff.NewConfig(), base, revision)
	require.NoError(t, err)
	require.Equal(t, []diff.OperationPair{
		{Path: "/health", Method: "GET", Base: base.Paths.Find("/health").Get, Revision: revision.Paths.Find("/health").Get, BaseSpec: base, RevisionSpec: revision},
		{Path: "/pets", Method: "GET", Base: base.Paths.Find("/pets").Get, Revision: revision.Paths.Find("/pets").Get, BaseSpec: base, RevisionSpec: revision, BaseInheritsSecurity: true, RevisionInheritsSecurity: true},
	}, d.SecurityContext.Operations)
}

// The operations of the webhooks follow those of the paths, and say that they
// are of a webhook.
func TestSecurityContext_Webhook(t *testing.T) {
	spec := func(scheme string) *load.SpecInfo {
		s, err := load.NewSpecInfo(openapi3.NewLoader(), load.NewSource("../data/checker/parameter_positions.yaml"))
		require.NoError(t, err)
		s.Spec.Security = openapi3.SecurityRequirements{{scheme: {}}}
		return s
	}
	base, revision := spec("basic"), spec("bearer")
	d, err := diff.Get(diff.NewConfig(), base.Spec, revision.Spec)
	require.NoError(t, err)

	var webhooks []diff.OperationPair
	for _, operation := range d.SecurityContext.Operations {
		if operation.Webhook {
			webhooks = append(webhooks, operation)
		} else {
			require.Empty(t, webhooks, "the operations of paths come first")
		}
	}
	require.Equal(t, []diff.OperationPair{
		{Path: "newPet", Method: "POST", Webhook: true, Base: base.Spec.Webhooks["newPet"].Post, Revision: revision.Spec.Webhooks["newPet"].Post, BaseSpec: base.Spec, RevisionSpec: revision.Spec, BaseInheritsSecurity: true, RevisionInheritsSecurity: true},
	}, webhooks)
}
