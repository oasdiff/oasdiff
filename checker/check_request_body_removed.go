package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyRemovedId = "request-body-removed"
)

func RequestBodyRemovedCheck(diffReport *diff.Comparison, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedOperations(diffReport, config, func(opInfo diffwalk.OpInfo, methodDiff *diff.MethodDiff) {
		if methodDiff.RequestBodyDiff == nil {
			return
		}

		if methodDiff.RequestBodyDiff.Deleted {
			baseSource := location.RequestBodySource(methodDiff.Base)
			result = append(result, opInfo.NewChange(
				RequestBodyRemovedId,
				nil,
				"",
			).WithSources(baseSource, nil))
		}
	})
	return result
}
