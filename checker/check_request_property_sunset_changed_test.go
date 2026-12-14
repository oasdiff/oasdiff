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

// changing the sunset date of a deprecated request property to an earlier date than the deprecation policy allows is breaking
func TestRequestPropertySunsetChanged_TooSmall(t *testing.T) {
	s1, err := open(deprecationFile("property_deprecated_future.yaml"))
	require.NoError(t, err)

	s2, err := open(deprecationFile("property_deprecated_future.yaml"))
	require.NoError(t, err)
	sunsetDate := civil.DateOf(time.Now()).AddDays(9).String()
	s2.Spec.Components.Schemas["TestRequest"].Value.Properties["oldField"].Value.Extensions[diff.SunsetExtension] = toJson(t, sunsetDate)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibility(singleCheckConfig(checker.RequestPropertySunsetChangedCheck, checker.WithDeprecation(0, 10)), d, osm)
	change := requireSingleChange(t, errs, checker.RequestPropertySunsetDateChangedTooSmallId)
	require.Equal(t, checker.ERR, change.GetLevel())
	require.Equal(t, fmt.Sprintf("request property `oldField` sunset date changed to an earlier date, from `2099-12-31` to `%s`, new sunset date must be not earlier than `2099-12-31` and at least `10` days from now", sunsetDate), change.GetUncolorizedText(checker.NewDefaultLocalizer()))
}

// changing an invalid sunset date of a deprecated request property to a valid
// one is not reported, even to one sooner than the deprecation policy allows
func TestRequestPropertySunsetChanged_FromInvalid(t *testing.T) {
	s1, err := open(deprecationFile("property_deprecated_invalid_sunset.yaml"))
	require.NoError(t, err)

	s2, err := open(deprecationFile("property_deprecated_invalid_sunset.yaml"))
	require.NoError(t, err)
	s2.Spec.Components.Schemas["TestRequest"].Value.Properties["oldField"].Value.Extensions[diff.SunsetExtension] = toJson(t, civil.DateOf(time.Now()).AddDays(9).String())

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	require.Empty(t, checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.RequestPropertySunsetChangedCheck, checker.WithDeprecation(0, 10)), d, osm, checker.INFO))
}

// deleting the sunset date of a deprecated property is reported even when the
// stability level does not parse, which only the grace period needs
func TestRequestPropertySunsetChanged_WithInvalidStability(t *testing.T) {
	s1, err := open(deprecationFile("property_deprecated_future.yaml"))
	require.NoError(t, err)

	s2, err := open(deprecationFile("property_deprecated_no_sunset.yaml"))
	require.NoError(t, err)
	s2.Spec.Paths.Value("/test").Post.Extensions[diff.XStabilityLevelExtension] = toJson(t, "invalid-stability")

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.RequestPropertySunsetChangedCheck(d, osm, checker.NewConfig(nil))
	requireSingleChange(t, errs, checker.RequestPropertySunsetDeletedId)
}

// moving a request property's sunset date earlier is breaking even when the new
// date still respects the deprecation policy
func TestRequestPropertySunsetChanged_Earlier(t *testing.T) {
	s1, err := open(deprecationFile("property_deprecated_future.yaml"))
	require.NoError(t, err)

	s2, err := open(deprecationFile("property_deprecated_future.yaml"))
	require.NoError(t, err)
	earlier := civil.DateOf(time.Now()).AddDays(100).String()
	s2.Spec.Components.Schemas["TestRequest"].Value.Properties["oldField"].Value.Extensions[diff.SunsetExtension] = toJson(t, earlier)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibility(singleCheckConfig(checker.RequestPropertySunsetChangedCheck, checker.WithDeprecation(0, 10)), d, osm)
	change := requireSingleChange(t, errs, checker.RequestPropertySunsetDateChangedEarlierId)
	require.Equal(t, checker.ERR, change.GetLevel())
	require.Equal(t, fmt.Sprintf("request property `oldField` sunset date changed to an earlier date, from `2099-12-31` to `%s`", earlier), change.GetUncolorizedText(checker.NewDefaultLocalizer()))
}
