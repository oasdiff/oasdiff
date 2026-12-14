package checker_test

import (
	"fmt"
	"testing"
	"time"

	"cloud.google.com/go/civil"
	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// deprecating a property with a deprecation policy but without specifying sunset date is breaking
func TestRequestPropertyDeprecation_WithoutSunsetWithPolicy(t *testing.T) {
	s1, err := open(deprecationFile("property_base_stable.yaml"))
	require.NoError(t, err)

	s2, err := open(deprecationFile("property_deprecated_no_sunset.yaml"))
	require.NoError(t, err)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	c := singleCheckConfig(checker.RequestPropertyDeprecationCheck, checker.WithDeprecation(30, 100))
	errs := checker.CheckBackwardCompatibility(c, d, osm)
	requireSingleChange(t, errs, checker.RequestPropertyDeprecatedSunsetMissingId)
	require.Equal(t, "request property `oldField` deprecated without sunset date", errs[0].GetUncolorizedText(checker.NewDefaultLocalizer()))
}

// deprecating a property with a deprecation policy and sunset date before required deprecation period is breaking
func TestRequestPropertyDeprecation_WithEarlySunset(t *testing.T) {
	s1, err := open(deprecationFile("property_base_stable.yaml"))
	require.NoError(t, err)

	s2, err := open(deprecationFile("property_deprecated_future.yaml"))
	require.NoError(t, err)

	sunsetDate := civil.DateOf(time.Now()).AddDays(9).String()
	s2.Spec.Components.Schemas["TestRequest"].Value.Properties["oldField"].Value.Extensions[diff.SunsetExtension] = toJson(t, sunsetDate)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	c := singleCheckConfig(checker.RequestPropertyDeprecationCheck, checker.WithDeprecation(0, 10))
	errs := checker.CheckBackwardCompatibility(c, d, osm)
	requireSingleChange(t, errs, checker.RequestPropertySunsetDateTooSmallId)
	require.Equal(t, fmt.Sprintf("request property `oldField` sunset date `%s` is too small, must be at least `10` days from now", sunsetDate), errs[0].GetUncolorizedText(checker.NewDefaultLocalizer()))

}

// deprecating a property with a deprecation policy and sunset date after required deprecation period is not breaking
func TestRequestPropertyDeprecation_WithProperSunset(t *testing.T) {
	s1, err := open(deprecationFile("property_base_stable.yaml"))
	require.NoError(t, err)

	s2, err := open(deprecationFile("property_deprecated_future.yaml"))
	require.NoError(t, err)

	sunsetDate := civil.DateOf(time.Now()).AddDays(10).String()
	s2.Spec.Components.Schemas["TestRequest"].Value.Properties["oldField"].Value.Extensions[diff.SunsetExtension] = toJson(t, sunsetDate)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	c := singleCheckConfig(checker.RequestPropertyDeprecationCheck, checker.WithDeprecation(0, 10))
	errs := checker.CheckBackwardCompatibilityUntilLevel(c, d, osm, checker.INFO)
	requireSingleChange(t, errs, checker.RequestPropertyDeprecatedWithSunsetId)
	require.Equal(t, checker.INFO, errs[0].GetLevel())
	require.Contains(t, errs[0].GetUncolorizedText(checker.NewDefaultLocalizer()), "request property `oldField` deprecated")
}

// a body with several media types names the one each change was found in, on
// the stages that report nothing about the stability level too
func TestRequestPropertyDeprecation_EveryStageNamesTheMediaType(t *testing.T) {
	for _, test := range []struct {
		name     string
		base     string
		revision string
		id       string
	}{
		{name: "deprecated with a sunset date", base: "request_property_deprecation_allof_base.yaml", revision: "request_property_deprecation_allof_spec.yaml", id: checker.RequestPropertyDeprecatedWithSunsetId},
		{name: "reactivated", base: "request_property_deprecation_allof_spec.yaml", revision: "request_property_deprecation_allof_base.yaml", id: checker.RequestPropertyReactivatedId},
	} {
		t.Run(test.name, func(t *testing.T) {
			s1, err := open(deprecationFile(test.base))
			require.NoError(t, err)

			s2, err := open(deprecationFile(test.revision))
			require.NoError(t, err)

			d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
			require.NoError(t, err)

			errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.RequestPropertyDeprecationCheck), d, osm, checker.INFO)
			require.NotEmpty(t, errs)
			for _, e := range errs {
				require.Equal(t, test.id, e.GetId())
				require.Contains(t, e.(checker.ApiChange).Details, "media type: ")
			}
		})
	}
}

// deprecating a request property with invalid stability level is skipped (handled in CheckBackwardCompatibility)
func TestRequestPropertyDeprecation_WithInvalidStability(t *testing.T) {
	s1, err := open(deprecationFile("property_base_stable.yaml"))
	require.NoError(t, err)

	s2, err := open(deprecationFile("property_deprecated_future.yaml"))
	require.NoError(t, err)

	// Set invalid stability level on the operation
	s2.Spec.Paths.Value("/test").Post.Extensions[diff.XStabilityLevelExtension] = toJson(t, "invalid-stability")

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)

	changes := checker.RequestPropertyDeprecationCheck(d, osm, checker.NewConfig(nil))
	require.Empty(t, changes)
}

// message includes sunset date when request property deprecated with valid sunset
func TestRequestPropertyDeprecation_MessageWithSunsetDate(t *testing.T) {
	s1, err := open(deprecationFile("property_base_stable.yaml"))
	require.NoError(t, err)

	s2, err := open(deprecationFile("property_deprecated_future.yaml"))
	require.NoError(t, err)

	sunsetDate := civil.DateOf(time.Now()).AddDays(30).String()
	s2.Spec.Components.Schemas["TestRequest"].Value.Properties["oldField"].Value.Extensions[diff.SunsetExtension] = toJson(t, sunsetDate)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)

	c := singleCheckConfig(checker.RequestPropertyDeprecationCheck, checker.WithDeprecation(0, 10))
	errs := checker.CheckBackwardCompatibilityUntilLevel(c, d, osm, checker.INFO)
	requireSingleChange(t, errs, checker.RequestPropertyDeprecatedWithSunsetId)
	require.Equal(t, fmt.Sprintf("request property `oldField` deprecated with sunset date `%s` (stability: stable)", sunsetDate), errs[0].GetUncolorizedText(checker.NewDefaultLocalizer()))
}
