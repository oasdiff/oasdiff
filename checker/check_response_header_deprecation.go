package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/deprecation"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/stability"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseHeaderDeprecatedId              = "response-header-deprecated"
	ResponseHeaderDeprecatedWithSunsetId    = "response-header-deprecated-with-sunset"
	ResponseHeaderDeprecatedSunsetMissingId = "response-header-deprecated-sunset-missing"
	ResponseHeaderDeprecatedInvalidId       = "response-header-deprecated-sunset-invalid"
	ResponseHeaderReactivatedId             = "response-header-reactivated"
	ResponseHeaderSunsetDateTooSmallId      = "response-header-sunset-date-too-small"
)

var responseHeaderDeprecationIds = deprecation.Ids{
	Reactivated:    ResponseHeaderReactivatedId,
	Deprecated:     ResponseHeaderDeprecatedId,
	WithSunset:     ResponseHeaderDeprecatedWithSunsetId,
	SunsetMissing:  ResponseHeaderDeprecatedSunsetMissingId,
	SunsetParse:    ResponseHeaderDeprecatedInvalidId,
	SunsetTooSmall: ResponseHeaderSunsetDateTooSmallId,
}

// ResponseHeaderDeprecationCheck reports where each response header with a
// changed deprecated flag stands in the deprecation process.
func ResponseHeaderDeprecationCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedResponseHeaders(diffReport, operationsSources, config, func(h diffwalk.HeaderInfo) {
		deprecatedDiff := h.HeaderDiff.DeprecatedDiff
		if deprecatedDiff == nil {
			return
		}

		op := h.OpInfo.RevisionOperation()
		days, ok := stability.DeprecationDays(config, op.Extensions)
		if !ok && deprecation.NowDeprecated(deprecatedDiff) {
			// handled in CheckBackwardCompatibility
			return
		}

		stage := deprecation.Announce(deprecatedDiff, h.HeaderDiff.Revision.Extensions, days, responseHeaderDeprecationIds)

		field := "deprecated"
		if stage.AtSunset {
			// A finding about the sunset date points at x-sunset, not at deprecated.
			field = diff.SunsetExtension
		}
		baseSource, revisionSource := location.HeaderFieldSources(operationsSources, h.OpInfo, h.ResponseDiff, h.HeaderDiff, field)

		// The stability level describes the deprecation, so it is left off a
		// finding about the sunset date, and off a reactivation.
		details := ""
		if stage.Id == ResponseHeaderDeprecatedId || stage.Id == ResponseHeaderDeprecatedWithSunsetId {
			details = formatDeprecationDetails(op.Extensions)
		}

		result = append(result, h.OpInfo.NewApiChange(
			stage.Id,
			append([]any{h.HeaderName, h.ResponseStatus}, stage.Args...),
			"",
		).WithSources(baseSource, revisionSource).WithDetails(details))
	})
	return result
}
