package checker_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// removing a value from a request body enum is breaking by default: it rejects
// input a client used to send, the same as its property and parameter siblings.
func TestBreaking_RequestBodyBecameNotEnum(t *testing.T) {
	s1, err := open("../data/enums/request-body-enum.yaml")
	require.NoError(t, err)

	s2, err := open("../data/enums/request-body-enum.yaml")
	require.NoError(t, err)

	s2.Spec.Paths.Value("/api/v2/changeOfRequestFieldValueTiedToEnumTest").Get.RequestBody.Value.Content["application/json"].Schema.Value.Enum = []any{}

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)

	errs := checker.CheckBackwardCompatibility(allChecksConfig(), d, osm)
	for _, err := range errs {
		require.Equal(t, checker.ERR, err.GetLevel())
	}

	require.Len(t, errs, 3)
	change := requireChange(t, errs, checker.RequestBodyEnumValueRemovedId)
	require.Equal(t, "request body enum value removed `VALUE_1`", change.GetUncolorizedText(checker.NewDefaultLocalizer()))
}

// removing a schema object from components is informational, reported in the changelog
func TestBreaking_SchemaRemoved(t *testing.T) {
	s1 := l(t, 1)
	s2 := l(t, 1)
	s1.Spec.Paths = openapi3.NewPaths()
	s2.Spec.Paths = openapi3.NewPaths()

	for k := range s2.Spec.Components.Schemas {
		delete(s2.Spec.Components.Schemas, k)
	}

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, osm, checker.INFO)
	for _, err := range errs {
		require.Equal(t, checker.INFO, err.GetLevel())
	}
	require.NotEmpty(t, errs)
	requireChange(t, errs, checker.APISchemasRemovedId)
	require.Equal(t, "removed the schema `network-policies`", errs[0].GetUncolorizedText(checker.NewDefaultLocalizer()))
	require.Equal(t, "removed the schema `rules`", errs[1].GetUncolorizedText(checker.NewDefaultLocalizer()))
}
