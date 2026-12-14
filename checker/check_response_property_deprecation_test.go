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

// deprecating a response property with a deprecation policy but without specifying sunset date is breaking
func TestResponsePropertyDeprecation_WithoutSunsetWithPolicy(t *testing.T) {
	s1, err := open(deprecationFile("property_base_stable.yaml"))
	require.NoError(t, err)

	s2, err := open(deprecationFile("property_deprecated_no_sunset.yaml"))
	require.NoError(t, err)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	c := singleCheckConfig(checker.ResponsePropertyDeprecationCheck, checker.WithDeprecation(30, 100))
	errs := checker.CheckBackwardCompatibility(c, d, osm)
	requireSingleChange(t, errs, checker.ResponsePropertyDeprecatedSunsetMissingId)
	require.Equal(t, "response property `legacyField` deprecated without sunset date", errs[0].GetUncolorizedText(checker.NewDefaultLocalizer()))
}

// deprecating a response property with a deprecation policy and sunset date before required deprecation period is breaking
func TestResponsePropertyDeprecation_WithEarlySunset(t *testing.T) {
	s1, err := open(deprecationFile("property_base_stable.yaml"))
	require.NoError(t, err)

	s2, err := open(deprecationFile("property_deprecated_future.yaml"))
	require.NoError(t, err)

	sunsetDate := civil.DateOf(time.Now()).AddDays(9).String()
	s2.Spec.Components.Schemas["TestResponse"].Value.Properties["legacyField"].Value.Extensions[diff.SunsetExtension] = toJson(t, sunsetDate)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	c := singleCheckConfig(checker.ResponsePropertyDeprecationCheck, checker.WithDeprecation(0, 10))
	errs := checker.CheckBackwardCompatibility(c, d, osm)
	requireSingleChange(t, errs, checker.ResponsePropertySunsetDateTooSmallId)
	require.Equal(t, fmt.Sprintf("response property `legacyField` sunset date `%s` is too small, must be at least `10` days from now", sunsetDate), errs[0].GetUncolorizedText(checker.NewDefaultLocalizer()))
}

// deprecating a response property with a deprecation policy and sunset date after required deprecation period is not breaking
func TestResponsePropertyDeprecation_WithProperSunset(t *testing.T) {
	s1, err := open(deprecationFile("property_base_stable.yaml"))
	require.NoError(t, err)

	s2, err := open(deprecationFile("property_deprecated_future.yaml"))
	require.NoError(t, err)

	sunsetDate := civil.DateOf(time.Now()).AddDays(10).String()
	s2.Spec.Components.Schemas["TestResponse"].Value.Properties["legacyField"].Value.Extensions[diff.SunsetExtension] = toJson(t, sunsetDate)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	c := singleCheckConfig(checker.ResponsePropertyDeprecationCheck, checker.WithDeprecation(0, 10))
	errs := checker.CheckBackwardCompatibilityUntilLevel(c, d, osm, checker.INFO)
	requireSingleChange(t, errs, checker.ResponsePropertyDeprecatedWithSunsetId)
	require.Equal(t, checker.INFO, errs[0].GetLevel())
	require.Contains(t, errs[0].GetUncolorizedText(checker.NewDefaultLocalizer()), "response property `legacyField` deprecated")
}

// deprecating a response property with an invalid sunset date format is breaking
func TestResponsePropertyDeprecation_WithInvalidSunset(t *testing.T) {
	s1, err := open(deprecationFile("property_base_stable.yaml"))
	require.NoError(t, err)

	s2, err := open(deprecationFile("property_deprecated_invalid_sunset.yaml"))
	require.NoError(t, err)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	c := singleCheckConfig(checker.ResponsePropertyDeprecationCheck, checker.WithDeprecation(0, 10))
	errs := checker.CheckBackwardCompatibility(c, d, osm)
	requireSingleChange(t, errs, checker.ResponsePropertyDeprecatedInvalidId)
}

// deprecating a response property with invalid stability level is skipped (handled in CheckBackwardCompatibility)
func TestResponsePropertyDeprecation_WithInvalidStability(t *testing.T) {
	s1, err := open(deprecationFile("property_base_stable.yaml"))
	require.NoError(t, err)

	s2, err := open(deprecationFile("property_deprecated_future.yaml"))
	require.NoError(t, err)

	// Set invalid stability level on the operation
	s2.Spec.Paths.Value("/test").Post.Extensions[diff.XStabilityLevelExtension] = toJson(t, "invalid-stability")

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)

	changes := checker.ResponsePropertyDeprecationCheck(d, osm, checker.NewConfig(nil))
	require.Empty(t, changes)
}

// message includes sunset date when response property deprecated with valid sunset
func TestResponsePropertyDeprecation_MessageWithSunsetDate(t *testing.T) {
	s1, err := open(deprecationFile("property_base_stable.yaml"))
	require.NoError(t, err)

	s2, err := open(deprecationFile("property_deprecated_future.yaml"))
	require.NoError(t, err)

	sunsetDate := civil.DateOf(time.Now()).AddDays(30).String()
	s2.Spec.Components.Schemas["TestResponse"].Value.Properties["legacyField"].Value.Extensions[diff.SunsetExtension] = toJson(t, sunsetDate)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)

	c := singleCheckConfig(checker.ResponsePropertyDeprecationCheck, checker.WithDeprecation(0, 10))
	errs := checker.CheckBackwardCompatibilityUntilLevel(c, d, osm, checker.INFO)
	requireSingleChange(t, errs, checker.ResponsePropertyDeprecatedWithSunsetId)
	require.Equal(t, fmt.Sprintf("response property `legacyField` deprecated with sunset date `%s` (stability: stable)", sunsetDate), errs[0].GetUncolorizedText(checker.NewDefaultLocalizer()))
}
