package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/deprecation"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/stability"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestPropertySunsetDeletedId             = "request-property-sunset-deleted"
	RequestPropertySunsetDateChangedEarlierId  = "request-property-sunset-date-changed-earlier"
	RequestPropertySunsetDateChangedTooSmallId = "request-property-sunset-date-changed-too-small"

	ResponsePropertySunsetDeletedId             = "response-property-sunset-deleted"
	ResponsePropertySunsetDateChangedEarlierId  = "response-property-sunset-date-changed-earlier"
	ResponsePropertySunsetDateChangedTooSmallId = "response-property-sunset-date-changed-too-small"
)

var requestPropertySunsetChangeIds = deprecation.SunsetChangeIds{
	Deleted:               RequestPropertySunsetDeletedId,
	SunsetParse:           RequestPropertyDeprecatedInvalidId,
	ChangedEarlier:        RequestPropertySunsetDateChangedEarlierId,
	ChangedEarlierComment: SunsetDateChangedEarlierCommentId,
	ChangedTooSmall:       RequestPropertySunsetDateChangedTooSmallId,
}

var responsePropertySunsetChangeIds = deprecation.SunsetChangeIds{
	Deleted:               ResponsePropertySunsetDeletedId,
	SunsetParse:           ResponsePropertyDeprecatedInvalidId,
	ChangedEarlier:        ResponsePropertySunsetDateChangedEarlierId,
	ChangedEarlierComment: SunsetDateChangedEarlierCommentId,
	ChangedTooSmall:       ResponsePropertySunsetDateChangedTooSmallId,
}

// RequestPropertySunsetChangedCheck detects changed sunset dates of deprecated properties in request bodies
func RequestPropertySunsetChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	return propertySunsetChangedCheck(diffwalk.WalkModifiedRequestBodySchemas, diffReport, operationsSources, config, requestPropertySunsetChangeIds)
}

// ResponsePropertySunsetChangedCheck detects changed sunset dates of deprecated properties in response bodies
func ResponsePropertySunsetChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	return propertySunsetChangedCheck(diffwalk.WalkModifiedResponseSchemas, diffReport, operationsSources, config, responsePropertySunsetChangeIds)
}

// propertySunsetChangedCheck reports a changed sunset date on each property
// the walker reaches that stays deprecated. The ids decide which side it
// reports, request or response, so the two checks differ only in their walker
// and ids.
func propertySunsetChangedCheck(
	walk func(*diff.Diff, diff.OperationsSourcesMap, *Config, func(diffwalk.MediaTypeInfo)),
	diffReport *diff.Diff,
	operationsSources diff.OperationsSourcesMap,
	config *Config,
	ids deprecation.SunsetChangeIds,
) Changes {
	result := make(Changes, 0)

	walk(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		// an unparseable stability level is reported in CheckBackwardCompatibility,
		// and only the grace period depends on it
		days, daysKnown := stability.DeprecationDays(config, info.OpInfo.RevisionOperation().Extensions)

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			// a property deprecated or reactivated in this change is reported by
			// propertyDeprecationCheck
			stillDeprecated := p.PropertyDiff.Revision.Deprecated && p.PropertyDiff.DeprecatedDiff == nil
			if !stillDeprecated {
				return
			}

			id, extra, comment, ok := deprecation.SunsetChange(p.PropertyDiff.ExtensionsDiff, p.PropertyDiff.Base.Extensions, p.PropertyDiff.Revision.Extensions, days, daysKnown, ids)
			if !ok {
				return
			}
			args := append([]any{p.FullName()}, extra...)

			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, diff.SunsetExtension)
			if id == ids.SunsetParse {
				// the revision's value is the one that failed to parse, so the base
				// is not part of this finding
				baseSource = nil
			}
			result = append(result, p.NewChange(id, args, comment).WithSources(baseSource, revisionSource))
		})
	})

	return result
}
