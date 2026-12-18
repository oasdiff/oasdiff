package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/deprecation"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/stability"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestParameterReactivatedId             = "request-parameter-reactivated"
	RequestParameterDeprecatedSunsetMissingId = "request-parameter-deprecated-sunset-missing"
	RequestParameterSunsetDateTooSmallId      = "request-parameter-sunset-date-too-small"
	RequestParameterDeprecatedId              = "request-parameter-deprecated"
)

// withSunset is empty: a parameter deprecated with a sunset date is reported as
// request-parameter-deprecated, with the date in the details.
var requestParameterDeprecationIds = deprecation.Ids{
	Reactivated:    RequestParameterReactivatedId,
	Deprecated:     RequestParameterDeprecatedId,
	SunsetMissing:  RequestParameterDeprecatedSunsetMissingId,
	SunsetParse:    RequestParameterSunsetParseId,
	SunsetTooSmall: RequestParameterSunsetDateTooSmallId,
}

func RequestParameterDeprecationCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, config, func(p diffwalk.ParamInfo) {
		if p.ParamDiff.DeprecatedDiff == nil {
			return
		}

		days, ok := stability.DeprecationDays(config, p.OpInfo.RevisionOperation().Extensions)
		if !ok && deprecation.NowDeprecated(p.ParamDiff.DeprecatedDiff) {
			// handled in CheckBackwardCompatibility
			return
		}

		stage := deprecation.Announce(p.ParamDiff.DeprecatedDiff, p.ParamDiff.Revision.Extensions, days, requestParameterDeprecationIds)

		// Every stage points at the deprecated field, the sunset ones included.
		// deprecated is a field of the Parameter Object, not of its schema.
		baseSource, revisionSource := location.ParameterFieldSources(p.OpInfo, p.ParamDiff, "deprecated")

		// The details describe the deprecation, so they are left off a finding
		// about the sunset date.
		change := p.OpInfo.NewChange(stage.Id, append([]any{p.Location, p.ParamName}, stage.Args...), "").
			WithSources(baseSource, revisionSource)
		if stage.Id == RequestParameterReactivatedId || stage.Id == RequestParameterDeprecatedId {
			sunset := ""
			if stage.Sunset.IsValid() {
				sunset = stage.Sunset.String()
			}
			change = withDeprecationDetails(change, p.OpInfo.RevisionOperation().Extensions, sunset)
		}

		result = append(result, change)
	})

	return result
}
