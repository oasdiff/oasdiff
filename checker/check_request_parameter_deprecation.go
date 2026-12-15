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

func RequestParameterDeprecationCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedParameters(diffReport, operationsSources, config, func(p diffwalk.ParamInfo) {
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
		baseSource, revisionSource := location.ParameterFieldSources(operationsSources, p.OpInfo.Operations, p.ParamDiff, "deprecated")

		// The details describe the deprecation, so they are left off a finding
		// about the sunset date.
		details := ""
		switch stage.Id {
		case RequestParameterReactivatedId:
			details = formatDeprecationDetails(p.OpInfo.RevisionOperation().Extensions)
		case RequestParameterDeprecatedId:
			if stage.Sunset.IsValid() {
				details = formatDeprecationDetailsWithSunset(stage.Sunset, p.OpInfo.RevisionOperation().Extensions)
			} else {
				details = formatDeprecationDetails(p.OpInfo.RevisionOperation().Extensions)
			}
		}

		result = append(result, p.OpInfo.NewApiChange(stage.Id, append([]any{p.Location, p.ParamName}, stage.Args...), "").
			WithSources(baseSource, revisionSource).WithDetails(details))
	})

	return result
}
