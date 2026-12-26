package diff_test

import (
	"fmt"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/load"
	"github.com/stretchr/testify/require"
)

func loadFrom(t *testing.T, prefix string, v int) *load.SpecInfo {
	t.Helper()

	path := fmt.Sprintf(prefix+"spec%d.yaml", v)
	loader := openapi3.NewLoader()
	oas, err := loader.LoadFromFile(path)
	require.NoError(t, err)
	return &load.SpecInfo{Spec: oas, Source: load.NewFileSource(path)}
}

func TestComposed_Empty(t *testing.T) {
	s1 := []*load.SpecInfo{
		loadFrom(t, "../data/composed/base/", 1),
	}

	s2 := []*load.SpecInfo{
		loadFrom(t, "../data/composed/base/", 1),
	}

	diffReport, err := diff.GetPathsDiff(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	require.Nil(t, diffReport)
}

func TestComposed_Duplicate(t *testing.T) {
	s1 := []*load.SpecInfo{
		loadFrom(t, "../data/composed/base/", 1),
		loadFrom(t, "../data/composed/base/", 1),
	}

	s2 := []*load.SpecInfo{}

	config := diff.NewConfig()
	_, err := diff.GetPathsDiff(config, s1, s2)
	require.Error(t, err)
}

func TestComposed_Issue500(t *testing.T) {
	s1 := []*load.SpecInfo{
		loadFrom(t, "../data/composed/issue500/", 1),
		loadFrom(t, "../data/composed/issue500/", 2),
	}

	config := diff.NewConfig()
	_, err := diff.GetPathsDiff(config, s1, s1)
	require.NoError(t, err)
}

func TestComposed_CompareMostRecent(t *testing.T) {
	s1 := []*load.SpecInfo{
		loadFrom(t, "../data/composed/base/", 1),
		loadFrom(t, "../data/composed/base/", 2),
	}

	s2 := []*load.SpecInfo{
		loadFrom(t, "../data/composed/revision/", 1),
		loadFrom(t, "../data/composed/revision/", 2),
	}

	diffReport, err := diff.GetPathsDiff(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	require.Nil(t, diffReport)
}

func TestComposed_WebhookModified(t *testing.T) {
	s1 := []*load.SpecInfo{
		loadFrom(t, "../data/composed/webhooks/", 1),
		loadFrom(t, "../data/composed/webhooks/", 2),
	}
	s2 := []*load.SpecInfo{
		loadFrom(t, "../data/composed/webhooks/", 1),
		loadFrom(t, "../data/composed/webhooks/", 3),
	}

	diffReport, err := diff.GetPathsDiff(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	require.Contains(t, diffReport.WebhooksDiff.Modified, "pet.updated")
	require.Empty(t, diffReport.WebhooksDiff.Added)
	require.Empty(t, diffReport.WebhooksDiff.Deleted)
}

func TestComposed_WebhookDeleted(t *testing.T) {
	s1 := []*load.SpecInfo{
		loadFrom(t, "../data/composed/webhooks/", 1),
		loadFrom(t, "../data/composed/webhooks/", 2),
	}
	s2 := []*load.SpecInfo{
		loadFrom(t, "../data/composed/webhooks/", 1),
	}

	diffReport, err := diff.GetPathsDiff(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	require.Equal(t, []string{"pet.updated"}, diffReport.WebhooksDiff.Deleted)
}

func TestComposed_DuplicateWebhook(t *testing.T) {
	s1 := []*load.SpecInfo{
		loadFrom(t, "../data/composed/webhooks/", 2),
		loadFrom(t, "../data/composed/webhooks/", 3),
	}

	_, err := diff.GetPathsDiff(diff.NewConfig(), s1, s1)
	require.EqualError(t, err, "duplicate endpoint: POST webhook:pet.updated in ../data/composed/webhooks/spec2.yaml and POST webhook:pet.updated in ../data/composed/webhooks/spec3.yaml. You may add the x-since-date extension to specify order")
}

// The merge of composed documents has no root security list, so each
// operation holds the list that it inherits, and a change to the root list of
// its spec is a change to the operation.
func TestComposed_InheritedSecurityIsDiffedInTheOperation(t *testing.T) {
	loadSpecs := func(names ...string) []*load.SpecInfo {
		specs := make([]*load.SpecInfo, len(names))
		for i, name := range names {
			path := "../data/cases/composed/inherited-security/" + name
			oas, err := openapi3.NewLoader().LoadFromFile(path)
			require.NoError(t, err)
			specs[i] = &load.SpecInfo{Spec: oas, Source: load.NewFileSource(path)}
		}
		return specs
	}

	diffReport, err := diff.GetPathsDiff(diff.NewConfig(),
		loadSpecs("base.yaml", "base-customers.yaml"),
		loadSpecs("revision.yaml", "revision-customers.yaml"))
	require.NoError(t, err)
	require.Nil(t, diffReport.SecurityDiff)

	securityDiff := diffReport.PathsDiff.Modified["/pets"].OperationsDiff.Modified["GET"].SecurityDiff
	require.Len(t, securityDiff.Added, 1)
	require.Contains(t, diffReport.WebhooksDiff.Modified, "pet.updated")
	require.NotContains(t, diffReport.PathsDiff.Modified, "/customers")
}

// An operation taken into a merged path item from another path item is
// copied, so the specs that were passed in keep their parameters.
func TestComposed_MergeKeepsTheSpecs(t *testing.T) {
	const dir = "../data/cases/composed/later-declaration-drops-path-item-parameter/"
	load1 := func(name string) *load.SpecInfo {
		specInfo, err := load.NewSpecInfo(openapi3.NewLoader(), load.NewSource(dir+name))
		require.NoError(t, err)
		return specInfo
	}
	base, revision, later := load1("base.yaml"), load1("revision.yaml"), load1("revision-later.yaml")

	d, err := diff.GetPathsDiff(diff.NewConfig(), []*load.SpecInfo{base}, []*load.SpecInfo{revision, later})
	require.NoError(t, err)
	require.NotNil(t, d)

	require.Len(t, revision.Spec.Paths.Value("/p").Parameters, 1)
	require.Empty(t, revision.Spec.Paths.Value("/p").Get.Parameters)
	require.Empty(t, later.Spec.Paths.Value("/p").Get.Parameters)
}

// An endpoint that moves to a spec with another root security list inherits
// that list, though no root list changed.
func TestComposed_EndpointMovedToSpecWithOtherRootSecurity(t *testing.T) {
	spec := func(scheme string, paths ...string) *load.SpecInfo {
		oas := &openapi3.T{
			OpenAPI:  "3.0.3",
			Info:     &openapi3.Info{Title: scheme, Version: "1"},
			Security: openapi3.SecurityRequirements{{scheme: {}}},
			Paths:    openapi3.NewPaths(),
		}
		for _, path := range paths {
			oas.Paths.Set(path, &openapi3.PathItem{Get: openapi3.NewOperation()})
		}
		return &load.SpecInfo{Spec: oas}
	}

	diffReport, err := diff.GetPathsDiff(diff.NewConfig(),
		[]*load.SpecInfo{spec("basic", "/pets", "/health"), spec("bearer", "/orders")},
		[]*load.SpecInfo{spec("basic", "/health"), spec("bearer", "/orders", "/pets")})
	require.NoError(t, err)

	require.Len(t, diffReport.PathsDiff.Modified, 1)
	securityDiff := diffReport.PathsDiff.Modified["/pets"].OperationsDiff.Modified["GET"].SecurityDiff
	require.Len(t, securityDiff.Added, 1)
	require.Len(t, securityDiff.Deleted, 1)
}
