package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyMediaTypeNameChangedId     = "request-body-media-type-name-changed"
	RequestBodyMediaTypeNameGeneralizedId = "request-body-media-type-name-generalized"
	RequestBodyMediaTypeNameSpecializedId = "request-body-media-type-name-specialized"

	RequestBodyMediaTypeParameterAddedId   = "request-body-media-type-parameter-added"
	RequestBodyMediaTypeParameterRemovedId = "request-body-media-type-parameter-removed"
	RequestBodyMediaTypeParameterChangedId = "request-body-media-type-parameter-changed"

	RequestBodyMediaTypeNameChangedCommentId = "request-body-media-type-name-changed-warning-comment"
)

// RequestBodyMediaTypeNameUpdatedCheck is the request side of
// ResponseMediaTypeNameUpdatedCheck, where narrowing is what breaks clients.
func RequestBodyMediaTypeNameUpdatedCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedOperations(diffReport, config, func(opInfo diffwalk.OpInfo, methodDiff *diff.MethodDiff) {
		if methodDiff.RequestBodyDiff == nil ||
			methodDiff.RequestBodyDiff.ContentDiff == nil {
			return
		}

		for _, mediaType := range methodDiff.RequestBodyDiff.ContentDiff.MediaTypeModified {
			nameDiff := mediaType.NameDiff
			if nameDiff == nil {
				continue
			}

			fromMediaType, _ := nameDiff.NameDiff.From.(string)
			toMediaType, _ := nameDiff.NameDiff.To.(string)
			baseSource := location.RequestBodyMediaTypeSource(methodDiff.Base, fromMediaType)
			revisionSource := location.RequestBodyMediaTypeSource(methodDiff.Revision, toMediaType)
			report := func(id string, args []any, comment string) {
				result = append(result, opInfo.NewChange(id, args, comment).WithSources(baseSource, revisionSource))
			}

			pd := requestMediaTypeParametersDiff(nameDiff)
			switch {
			case !pd.Empty() && (pd.Mixed() || nameDiff.BareNameChanged()):
				report(RequestBodyMediaTypeNameChangedId, []any{fromMediaType, toMediaType}, RequestBodyMediaTypeNameChangedCommentId)
			case !pd.Empty():
				bareName := nameDiff.BaseBareName()
				for _, param := range pd.Added {
					report(RequestBodyMediaTypeParameterAddedId, []any{param, bareName}, "")
				}
				for _, param := range pd.Deleted {
					report(RequestBodyMediaTypeParameterRemovedId, []any{param, bareName}, "")
				}
				for param, valueDiff := range pd.Modified {
					report(RequestBodyMediaTypeParameterChangedId, []any{param, bareName, valueDiff.From, valueDiff.To}, "")
				}
			case !nameDiff.BareNameChanged():
				// the same media type, written differently
			case nameDiff.IsContained():
				report(RequestBodyMediaTypeNameSpecializedId, []any{fromMediaType, toMediaType}, "")
			default:
				report(RequestBodyMediaTypeNameGeneralizedId, []any{fromMediaType, toMediaType}, "")
			}
		}
	})
	return result
}

// requestMediaTypeParametersDiff returns the parameters diff without a charset
// that differs only in case: the names of charsets are case-insensitive.
func requestMediaTypeParametersDiff(nameDiff *diff.MediaTypeNameDiff) *diff.StringMapDiff {
	pd := nameDiff.ParametersDiff
	if pd.Empty() {
		return nil
	}

	modified := diff.ModifiedKeys{}
	for param, valueDiff := range pd.Modified {
		if param == "charset" && sameIgnoringCase(valueDiff.From, valueDiff.To) {
			continue
		}
		modified[param] = valueDiff
	}
	return &diff.StringMapDiff{Added: pd.Added, Deleted: pd.Deleted, Modified: modified}
}
