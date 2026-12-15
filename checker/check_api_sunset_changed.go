package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/deprecation"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/stability"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	APISunsetDeletedId             = "sunset-deleted"
	APISunsetDateChangedEarlierId  = "api-sunset-date-changed-earlier"
	APISunsetDateChangedTooSmallId = "api-sunset-date-changed-too-small"
)

// SunsetDateChangedEarlierCommentId explains a verdict a provider with no
// deprecation policy would not expect: the date itself is the commitment.
const SunsetDateChangedEarlierCommentId = "sunset-date-changed-earlier-comment"

var apiSunsetChangeIds = deprecation.SunsetChangeIds{
	Deleted:               APISunsetDeletedId,
	SunsetParse:           APIPathSunsetParseId,
	ChangedEarlier:        APISunsetDateChangedEarlierId,
	ChangedEarlierComment: SunsetDateChangedEarlierCommentId,
	ChangedTooSmall:       APISunsetDateChangedTooSmallId,
}

func APISunsetChangedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedOperations(diffReport, operationsSources, config, func(opInfo diffwalk.OpInfo, methodDiff *diff.MethodDiff) {
		opRevision := methodDiff.Revision
		if !opRevision.Deprecated {
			return
		}

		// an unparseable stability level is reported in CheckBackwardCompatibility,
		// and only the grace period depends on it
		days, daysKnown := stability.DeprecationDays(config, opRevision.Extensions)

		id, args, comment, ok := deprecation.SunsetChange(methodDiff.ExtensionsDiff, methodDiff.Base.Extensions, opRevision.Extensions, days, daysKnown, apiSunsetChangeIds)
		if !ok {
			return
		}

		baseSource, revisionSource := location.OperationFieldSources(operationsSources, methodDiff, diff.SunsetExtension)
		if id == APIPathSunsetParseId {
			// the revision's value is the one that failed to parse, so the base
			// is not part of this finding
			baseSource = nil
		}
		result = append(result, opInfo.NewApiChange(
			id,
			args,
			comment,
		).WithSources(baseSource, revisionSource))
	})

	return result
}
