package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/deprecation"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/internal/stability"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	EndpointReactivatedId          = "endpoint-reactivated"
	APIDeprecatedSunsetParseId     = "api-deprecated-sunset-parse"
	APIDeprecatedSunsetMissingId   = "api-deprecated-sunset-missing"
	APISunsetDateTooSmallId        = "api-sunset-date-too-small"
	EndpointDeprecatedId           = "endpoint-deprecated"
	EndpointDeprecatedWithSunsetId = "endpoint-deprecated-with-sunset"
)

func withDeprecationDetails(change ApiChange, extensions map[string]any, sunset string) ApiChange {
	level, _ := stability.Level(extensions)
	switch {
	case sunset != "" && level != "":
		return model.PrependDetail(change, "deprecation-detail-sunset-stability", sunset, level)
	case sunset != "":
		return model.PrependDetail(change, "deprecation-detail-sunset", sunset)
	case level != "":
		return model.PrependDetail(change, "deprecation-detail-stability", level)
	}
	return change
}

var apiDeprecationIds = deprecation.Ids{
	Reactivated:    EndpointReactivatedId,
	Deprecated:     EndpointDeprecatedId,
	WithSunset:     EndpointDeprecatedWithSunsetId,
	SunsetMissing:  APIDeprecatedSunsetMissingId,
	SunsetParse:    APIDeprecatedSunsetParseId,
	SunsetTooSmall: APISunsetDateTooSmallId,
}

func APIDeprecationCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedOperations(diffReport, config, func(opInfo diffwalk.OpInfo, methodDiff *diff.MethodDiff) {
		if methodDiff.DeprecatedDiff == nil {
			return
		}

		op := methodDiff.Revision

		days, ok := stability.DeprecationDays(config, op.Extensions)
		if !ok && deprecation.NowDeprecated(methodDiff.DeprecatedDiff) {
			// handled in CheckBackwardCompatibility
			return
		}

		stage := deprecation.Announce(methodDiff.DeprecatedDiff, op.Extensions, days, apiDeprecationIds)

		field := "deprecated"
		if stage.AtSunset {
			// A finding about the sunset date points at x-sunset, not at deprecated.
			field = diff.SunsetExtension
		}
		baseSource, revisionSource := location.OperationFieldSources(methodDiff, field)

		change := opInfo.NewChange(stage.Id, stage.Args, "").WithSources(baseSource, revisionSource)
		// The details describe the deprecation, so they are left off a
		// finding about the sunset date.
		switch stage.Id {
		case EndpointReactivatedId, EndpointDeprecatedId, EndpointDeprecatedWithSunsetId:
			change = withDeprecationDetails(change, op.Extensions, "")
		}

		result = append(result, change)
	})

	return result
}
