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

// moving a sunset date earlier is breaking even when the new date still
// respects the deprecation policy: clients scheduled against the old one
func TestSunsetChanged_Earlier(t *testing.T) {
	s1, err := open(deprecationFile("deprecated-future.yaml"))
	require.NoError(t, err)

	s2, err := open(deprecationFile("deprecated-future.yaml"))
	require.NoError(t, err)
	earlier := civil.DateOf(time.Now()).AddDays(100).String()
	s2.Spec.Paths.Value("/api/test").Get.Extensions[diff.SunsetExtension] = toJson(t, earlier)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibility(singleCheckConfig(checker.APISunsetChangedCheck, checker.WithDeprecation(0, 10)), d, osm)
	change := requireSingleChange(t, errs, checker.APISunsetDateChangedEarlierId)
	require.Equal(t, checker.ERR, change.GetLevel())
	require.Equal(t, fmt.Sprintf("API sunset date changed to an earlier date, from `9999-08-10` to `%s`", earlier), change.GetUncolorizedText(checker.NewDefaultLocalizer()))
}

// moving a sunset date later is not reported
func TestSunsetChanged_Later(t *testing.T) {
	s1, err := open(deprecationFile("deprecated-future.yaml"))
	require.NoError(t, err)

	s2, err := open(deprecationFile("deprecated-future.yaml"))
	require.NoError(t, err)
	s2.Spec.Paths.Value("/api/test").Get.Extensions[diff.SunsetExtension] = toJson(t, "9999-12-31")

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	require.Empty(t, checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.APISunsetChangedCheck), d, osm, checker.INFO))
}

// the earlier-date finding carries the reason, since a provider with no
// deprecation policy would not expect it
func TestSunsetChanged_EarlierCarriesTheReason(t *testing.T) {
	s1, err := open(deprecationFile("deprecated-future.yaml"))
	require.NoError(t, err)

	s2, err := open(deprecationFile("deprecated-future.yaml"))
	require.NoError(t, err)
	s2.Spec.Paths.Value("/api/test").Get.Extensions[diff.SunsetExtension] = toJson(t, civil.DateOf(time.Now()).AddDays(100).String())

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibility(singleCheckConfig(checker.APISunsetChangedCheck, checker.WithDeprecation(0, 10)), d, osm)
	change := requireSingleChange(t, errs, checker.APISunsetDateChangedEarlierId)
	require.Contains(t, change.GetComment(checker.NewDefaultLocalizer()), "treats a published x-sunset date as a commitment")
}
